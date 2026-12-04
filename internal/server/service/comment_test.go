package service

import (
	"errors"
	"testing"

	"git.myservermanager.com/varakh/upda/internal/server/model"
	"git.myservermanager.com/varakh/upda/internal/server/repository"
	"git.myservermanager.com/varakh/upda/internal/server/service_error"
	"github.com/google/uuid"
)

type fakeCommentRepo struct {
	repository.CommentRepository
	comments map[string]*model.Comment
}

func (r *fakeCommentRepo) FindById(id string) (*model.Comment, error) {
	if e, ok := r.comments[id]; ok {
		return e, nil
	}
	return nil, service_error.ErrResourceNotFound
}

func (r *fakeCommentRepo) UpdateContent(id string, content string) (*model.Comment, error) {
	e, ok := r.comments[id]
	if !ok {
		return nil, service_error.ErrResourceNotFound
	}
	e.Content = content
	return e, nil
}

func (r *fakeCommentRepo) Delete(id string) (int64, error) {
	if _, ok := r.comments[id]; !ok {
		return 0, service_error.ErrResourceNotFound
	}
	delete(r.comments, id)
	return 1, nil
}

// newCommentService returns the service plus the id of one comment authored by "alice".
func newCommentService() (*CommentService, string, *fakeCommentRepo) {
	comment := &model.Comment{ID: uuid.New(), Author: "alice", Content: "original", UpdateID: uuid.New().String()}
	repo := &fakeCommentRepo{comments: map[string]*model.Comment{comment.ID.String(): comment}}

	return NewCommentService(repo, nil), comment.ID.String(), repo
}

// TestCommentOwnership covers the author check. Comment.Author is the only identity-bearing column in the
// schema, and the service used to modify and delete by id alone, so any session user could edit anyone's comment.
func TestCommentOwnership(t *testing.T) {
	t.Run("another user cannot edit", func(t *testing.T) {
		s, id, repo := newCommentService()

		_, err := s.UpdateContent(id, "bob", "rewritten")

		if !errors.Is(err, service_error.ErrResourceAccessDenied) {
			t.Errorf("err = %v, want %v", err, service_error.ErrResourceAccessDenied)
		}
		if repo.comments[id].Content != "original" {
			t.Errorf("content = %q, want it unchanged", repo.comments[id].Content)
		}
	})

	t.Run("another user cannot delete", func(t *testing.T) {
		s, id, repo := newCommentService()

		err := s.Delete(id, "bob")

		if !errors.Is(err, service_error.ErrResourceAccessDenied) {
			t.Errorf("err = %v, want %v", err, service_error.ErrResourceAccessDenied)
		}
		if len(repo.comments) != 1 {
			t.Error("comment was deleted, want it kept")
		}
	})

	t.Run("the author can edit", func(t *testing.T) {
		s, id, _ := newCommentService()

		e, err := s.UpdateContent(id, "alice", "rewritten")

		if err != nil {
			t.Fatalf("UpdateContent() error = %v, want nil", err)
		}
		if e.Content != "rewritten" {
			t.Errorf("content = %q, want %q", e.Content, "rewritten")
		}
	})

	t.Run("the author can delete", func(t *testing.T) {
		s, id, repo := newCommentService()

		if err := s.Delete(id, "alice"); err != nil {
			t.Fatalf("Delete() error = %v, want nil", err)
		}
		if len(repo.comments) != 0 {
			t.Error("comment was kept, want it deleted")
		}
	})

	t.Run("a blank author is rejected", func(t *testing.T) {
		s, id, _ := newCommentService()

		if err := s.Delete(id, ""); !errors.Is(err, service_error.ErrValidationNotBlank) {
			t.Errorf("err = %v, want %v", err, service_error.ErrValidationNotBlank)
		}
		if _, err := s.UpdateContent(id, "", "rewritten"); !errors.Is(err, service_error.ErrValidationNotBlank) {
			t.Errorf("err = %v, want %v", err, service_error.ErrValidationNotBlank)
		}
	})
}
