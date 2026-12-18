package handler

import (
	"net/http"

	"git.myservermanager.com/varakh/upda/api"
	"git.myservermanager.com/varakh/upda/internal/server/model"
	"git.myservermanager.com/varakh/upda/internal/server/service"
	"github.com/gin-gonic/gin"
)

type UpdateStateTransitionHandler struct {
	service service.UpdateStateTransitionService
}

func NewUpdateStateTransitionHandler(s *service.UpdateStateTransitionService) *UpdateStateTransitionHandler {
	return &UpdateStateTransitionHandler{service: *s}
}

func (h *UpdateStateTransitionHandler) GetAll(c *gin.Context) {
	var transitions []*model.UpdateStateTransition
	var err error

	if transitions, err = h.service.GetAll(c.Request.Context()); err != nil {
		_ = c.AbortWithError(ToHttpStatus(err), err)
		return
	}

	var data []*api.UpdateStateTransitionResponse
	data = make([]*api.UpdateStateTransitionResponse, 0, len(transitions))

	for _, e := range transitions {
		data = append(data, toUpdateStateTransitionResponse(e))
	}

	c.JSON(http.StatusOK, api.NewDataResponseWithPayload(api.NewUpdateStateTransitionPageResponse(data)))
}

func (h *UpdateStateTransitionHandler) GetByFromStateId(c *gin.Context) {
	var err error
	var pathParams api.StateIdUriRequest

	if err = c.ShouldBindUri(&pathParams); err != nil {
		AbortWithValidatorPayload(c, err)
		return
	}

	var transitions []*model.UpdateStateTransition
	if transitions, err = h.service.GetByFromStateId(c.Request.Context(), pathParams.StateID); err != nil {
		_ = c.AbortWithError(ToHttpStatus(err), err)
		return
	}

	var data []*api.UpdateStateTransitionResponse
	data = make([]*api.UpdateStateTransitionResponse, 0, len(transitions))

	for _, e := range transitions {
		data = append(data, toUpdateStateTransitionResponse(e))
	}

	c.JSON(http.StatusOK, api.NewDataResponseWithPayload(api.NewUpdateStateTransitionPageResponse(data)))
}

func (h *UpdateStateTransitionHandler) Create(c *gin.Context) {
	var e *model.UpdateStateTransition
	var err error

	var req api.CreateUpdateStateTransitionRequest

	if err = c.ShouldBindJSON(&req); err != nil {
		AbortWithValidatorPayload(c, err)
		return
	}

	if e, err = h.service.Create(c.Request.Context(), req.FromStateId, req.ToStateId); err != nil {
		_ = c.AbortWithError(ToHttpStatus(err), err)
		return
	}

	r := toUpdateStateTransitionResponse(e)
	c.JSON(http.StatusOK, api.NewUpdateStateTransitionSingleResponse(r.ID, r.FromState, r.ToState, r.CreatedAt, r.UpdatedAt))
}

func (h *UpdateStateTransitionHandler) Delete(c *gin.Context) {
	var err error
	var pathParams api.IDUriRequest

	if err = c.ShouldBindUri(&pathParams); err != nil {
		AbortWithValidatorPayload(c, err)
		return
	}

	if err = h.service.Delete(c.Request.Context(), pathParams.ID); err != nil {
		_ = c.AbortWithError(ToHttpStatus(err), err)
		return
	}

	c.Header(api.HeaderContentType, api.HeaderContentTypeApplicationJson)
	c.Status(http.StatusNoContent)
}
