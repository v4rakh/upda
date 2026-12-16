package service

import (
	"context"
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

func (r *fakeCommentRepo) FindById(_ context.Context, id string) (*model.Comment, error) {
	if e, ok := r.comments[id]; ok {
		return e, nil
	}
	return nil, service_error.ErrResourceNotFound
}

func (r *fakeCommentRepo) UpdateContent(_ context.Context, id string, content string) (*model.Comment, error) {
	e, ok := r.comments[id]
	if !ok {
		return nil, service_error.ErrResourceNotFound
	}
	e.Content = content
	return e, nil
}

func (r *fakeCommentRepo) Delete(_ context.Context, id string) (int64, error) {
	if _, ok := r.comments[id]; !ok {
		return 0, service_error.ErrResourceNotFound
	}
	delete(r.comments, id)
	return 1, nil
}

func newCommentService() (*CommentService, string, *fakeCommentRepo) {
	comment := &model.Comment{ID: uuid.New(), AuthorID: "alice-sub", Author: "alice", Content: "original", UpdateID: uuid.New().String()}
	repo := &fakeCommentRepo{comments: map[string]*model.Comment{comment.ID.String(): comment}}

	return NewCommentService(repo, nil), comment.ID.String(), repo
}

// the service used to modify and delete by id alone, so any session user could edit anyone's comment
func TestCommentOwnership(t *testing.T) {
	t.Run("another user cannot delete", func(t *testing.T) {
		s, id, repo := newCommentService()

		err := s.Delete(t.Context(), id, "bob-sub", false)

		if !errors.Is(err, service_error.ErrResourceAccessDenied) {
			t.Errorf("err = %v, want %v", err, service_error.ErrResourceAccessDenied)
		}
		if len(repo.comments) != 1 {
			t.Error("comment was deleted, want it kept")
		}
	})

	t.Run("the author can delete", func(t *testing.T) {
		s, id, repo := newCommentService()

		if err := s.Delete(t.Context(), id, "alice-sub", false); err != nil {
			t.Fatalf("Delete() error = %v, want nil", err)
		}
		if len(repo.comments) != 0 {
			t.Error("comment was kept, want it deleted")
		}
	})

	// a display name can be taken over by another account at the identity provider
	t.Run("the same display name is not the author", func(t *testing.T) {
		s, id, _ := newCommentService()

		if _, err := s.UpdateContent(t.Context(), id, "alice", "rewritten"); !errors.Is(err, service_error.ErrResourceAccessDenied) {
			t.Errorf("err = %v, want %v", err, service_error.ErrResourceAccessDenied)
		}
	})

	t.Run("a blank author is rejected", func(t *testing.T) {
		s, id, _ := newCommentService()

		if err := s.Delete(t.Context(), id, "", true); !errors.Is(err, service_error.ErrValidationNotBlank) {
			t.Errorf("err = %v, want %v", err, service_error.ErrValidationNotBlank)
		}
		if _, err := s.UpdateContent(t.Context(), id, "", "rewritten"); !errors.Is(err, service_error.ErrValidationNotBlank) {
			t.Errorf("err = %v, want %v", err, service_error.ErrValidationNotBlank)
		}
	})
}
