package service

import (
	"context"

	"git.myservermanager.com/varakh/upda/internal/server/model"
	"git.myservermanager.com/varakh/upda/internal/server/repository"
	"git.myservermanager.com/varakh/upda/internal/server/service_error"
	"github.com/rs/zerolog/log"
)

type CommentService struct {
	repo         repository.CommentRepository
	eventService *EventService
}

func NewCommentService(r repository.CommentRepository, eventService *EventService) *CommentService {
	return &CommentService{
		repo:         r,
		eventService: eventService,
	}
}

func (s *CommentService) GetByUpdateId(ctx context.Context, updateId string, page int, pageSize int) ([]*model.Comment, error) {
	if updateId == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	return s.repo.FindAllByUpdateId(ctx, updateId, page, pageSize)
}

func (s *CommentService) CountByUpdateId(ctx context.Context, updateId string) (int64, error) {
	if updateId == "" {
		return 0, service_error.ErrValidationNotBlank
	}
	return s.repo.CountByUpdateId(ctx, updateId)
}

func (s *CommentService) GetById(ctx context.Context, id string) (*model.Comment, error) {
	if id == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	e, err := s.repo.FindById(ctx, id)

	if err != nil {
		return nil, err
	}

	return e, nil
}

func (s *CommentService) Delete(ctx context.Context, id string, authorId string, isAdmin bool) error {
	if id == "" || authorId == "" {
		return service_error.ErrValidationNotBlank
	}

	e, err := s.GetById(ctx, id)
	if err != nil {
		return err
	}

	if e.AuthorID != authorId && !isAdmin {
		return service_error.ErrResourceAccessDenied
	}

	if _, err = s.repo.Delete(ctx, e.ID.String()); err != nil {
		return err
	}

	log.Ctx(ctx).Info().Msgf("Deleted comment '%v'", id)

	return nil
}

func (s *CommentService) Create(ctx context.Context, authorId string, author string, content string, update *model.Update) (*model.Comment, error) {
	if authorId == "" || author == "" || content == "" {
		return nil, service_error.ErrValidationNotBlank
	}
	if update == nil {
		return nil, service_error.ErrValidationNotEmpty
	}

	var err error
	var e *model.Comment
	if e, err = s.repo.Create(ctx, authorId, author, content, update.ID.String()); err != nil {
		return nil, err
	}

	log.Ctx(ctx).Info().Msg("Created comment")
	s.eventService.CreateCommentCreated(ctx, e, update)

	return e, nil
}

func (s *CommentService) UpdateContent(ctx context.Context, id string, authorId string, content string) (*model.Comment, error) {
	if id == "" || authorId == "" || content == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var e *model.Comment
	var err error

	if e, err = s.GetById(ctx, id); err != nil {
		return nil, err
	}

	if e.AuthorID != authorId {
		return nil, service_error.ErrResourceAccessDenied
	}

	if e, err = s.repo.UpdateContent(ctx, id, content); err != nil {
		return nil, err
	}

	log.Ctx(ctx).Info().Msgf("Modified comment '%v'", id)
	return e, nil
}
