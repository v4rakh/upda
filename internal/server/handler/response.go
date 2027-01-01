package handler

import (
	"git.myservermanager.com/varakh/upda/api"
	"git.myservermanager.com/varakh/upda/internal/server/model"
)

// toUpdateResponse leaves out the metadata, which only a single update carries
func toUpdateResponse(e *model.Update) *api.UpdateResponse {
	return &api.UpdateResponse{
		ID:          e.ID.String(),
		Application: e.Application,
		Provider:    e.Provider,
		Host:        e.Host,
		Version:     e.Version,
		State:       e.State,
		CreatedAt:   e.CreatedAt,
		UpdatedAt:   e.UpdatedAt,
		ReportedAt:  e.ReportedAt,
	}
}

func toEventResponse(e *model.Event) *api.EventResponse {
	return &api.EventResponse{
		ID:        e.ID.String(),
		Name:      e.Name,
		CreatedAt: e.CreatedAt,
		UpdatedAt: e.UpdatedAt,
		Payload:   e.Payload,
	}
}

func toCommentResponse(e *model.Comment) *api.CommentResponse {
	return &api.CommentResponse{
		ID:        e.ID.String(),
		AuthorID:  e.AuthorID,
		Author:    e.Author,
		Content:   e.Content,
		UpdateID:  e.UpdateID,
		CreatedAt: e.CreatedAt,
		UpdatedAt: e.UpdatedAt,
	}
}

func toUpdateStateDefinitionResponse(e *model.UpdateStateDefinition) *api.UpdateStateDefinitionResponse {
	return &api.UpdateStateDefinitionResponse{
		ID:               e.ID.String(),
		Name:             e.Name,
		Label:            e.Label,
		Color:            e.Color,
		Icon:             e.Icon,
		Description:      e.Description,
		IsInitial:        e.IsInitial,
		SkipOnNewVersion: e.SkipOnNewVersion,
		SortOrder:        e.SortOrder,
		CreatedAt:        e.CreatedAt,
		UpdatedAt:        e.UpdatedAt,
	}
}

func toUpdateStateTransitionResponse(e *model.UpdateStateTransition) *api.UpdateStateTransitionResponse {
	return &api.UpdateStateTransitionResponse{
		ID:        e.ID.String(),
		FromState: *toUpdateStateDefinitionResponse(&e.FromState),
		ToState:   *toUpdateStateDefinitionResponse(&e.ToState),
		CreatedAt: e.CreatedAt,
		UpdatedAt: e.UpdatedAt,
	}
}

func toActionResponse(e *model.Action) *api.ActionResponse {
	return &api.ActionResponse{
		ID:               e.ID.String(),
		Label:            e.Label,
		Type:             e.Type,
		MatchEvent:       e.MatchEvent,
		MatchHost:        e.MatchHost,
		MatchApplication: e.MatchApplication,
		MatchProvider:    e.MatchProvider,
		Payload:          e.Payload,
		Enabled:          e.Enabled,
		CreatedAt:        e.CreatedAt,
		UpdatedAt:        e.UpdatedAt,
	}
}
