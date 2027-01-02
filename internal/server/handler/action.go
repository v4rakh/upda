package handler

import (
	"net/http"

	"git.myservermanager.com/varakh/upda/api"
	"git.myservermanager.com/varakh/upda/internal/server/constant"
	"git.myservermanager.com/varakh/upda/internal/server/dto"
	"git.myservermanager.com/varakh/upda/internal/server/model"
	"git.myservermanager.com/varakh/upda/internal/server/service"
	"github.com/gin-gonic/gin"
)

type ActionHandler struct {
	service service.ActionService
}

func NewActionHandler(s *service.ActionService) *ActionHandler {
	return &ActionHandler{service: *s}
}

func (h *ActionHandler) Paginate(c *gin.Context) {
	var queryParams api.PaginateActionRequest
	var err error
	if err = c.ShouldBindQuery(&queryParams); err != nil {
		AbortWithValidatorPayload(c, err)
		return
	}

	var actions []*model.Action
	if actions, err = h.service.Paginate(c.Request.Context(), queryParams.Page, queryParams.PageSize, queryParams.OrderBy, queryParams.Order); err != nil {
		_ = c.AbortWithError(ToHttpStatus(err), err)
		return
	}

	var data []*api.ActionResponse
	data = make([]*api.ActionResponse, 0, len(actions))

	for _, e := range actions {
		data = append(data, toActionResponse(e))
	}

	var totalElements int64
	if totalElements, err = h.service.Count(c.Request.Context()); err != nil {
		_ = c.AbortWithError(ToHttpStatus(err), err)
		return
	}

	totalPages := (totalElements + int64(queryParams.PageSize) - 1) / int64(queryParams.PageSize)
	c.JSON(http.StatusOK, api.NewDataResponseWithPayload(api.NewActionPageResponse(data, queryParams.Page, queryParams.PageSize, queryParams.OrderBy, queryParams.Order, totalElements, totalPages)))
}

func (h *ActionHandler) Get(c *gin.Context) {
	var err error
	var pathParams api.IDUriRequest

	if err = c.ShouldBindUri(&pathParams); err != nil {
		AbortWithValidatorPayload(c, err)
		return
	}

	var e *model.Action
	if e, err = h.service.Get(c.Request.Context(), pathParams.ID); err != nil {
		_ = c.AbortWithError(ToHttpStatus(err), err)
		return
	}

	c.JSON(http.StatusOK, api.NewActionSingleResponse(toActionResponse(e)))
}

func (h *ActionHandler) Create(c *gin.Context) {
	var e *model.Action
	var err error

	var req api.CreateActionRequest

	if err = c.ShouldBindJSON(&req); err != nil {
		AbortWithValidatorPayload(c, err)
		return
	}

	if e, err = h.service.Create(c.Request.Context(), req.Label, constant.ActionType(req.Type), dto.ActionMatchers{
		Event:       req.MatchEvent,
		Host:        req.MatchHost,
		Application: req.MatchApplication,
		Provider:    req.MatchProvider,
	}, req.Payload, req.Enabled); err != nil {
		_ = c.AbortWithError(ToHttpStatus(err), err)
		return
	}

	c.JSON(http.StatusOK, api.NewActionSingleResponse(toActionResponse(e)))
}

func (h *ActionHandler) UpdateLabel(c *gin.Context) {
	var e *model.Action
	var err error

	var req api.ModifyActionLabelRequest

	if err = c.ShouldBindJSON(&req); err != nil {
		AbortWithValidatorPayload(c, err)
		return
	}

	var pathParams api.IDUriRequest

	if err = c.ShouldBindUri(&pathParams); err != nil {
		AbortWithValidatorPayload(c, err)
		return
	}

	if e, err = h.service.UpdateLabel(c.Request.Context(), pathParams.ID, req.Label); err != nil {
		_ = c.AbortWithError(ToHttpStatus(err), err)
		return
	}

	c.JSON(http.StatusOK, api.NewActionSingleResponse(toActionResponse(e)))
}

func (h *ActionHandler) UpdateMatchEvent(c *gin.Context) {
	var e *model.Action
	var err error

	var req api.ModifyActionMatchEventRequest

	if err = c.ShouldBindJSON(&req); err != nil {
		AbortWithValidatorPayload(c, err)
		return
	}

	var pathParams api.IDUriRequest

	if err = c.ShouldBindUri(&pathParams); err != nil {
		AbortWithValidatorPayload(c, err)
		return
	}

	if e, err = h.service.UpdateMatchEvent(c.Request.Context(), pathParams.ID, req.MatchEvent); err != nil {
		_ = c.AbortWithError(ToHttpStatus(err), err)
		return
	}

	c.JSON(http.StatusOK, api.NewActionSingleResponse(toActionResponse(e)))
}

func (h *ActionHandler) UpdateMatchHost(c *gin.Context) {
	var req api.ModifyActionMatchHostRequest
	updateMatch(c, &req, func(id string) (*model.Action, error) {
		return h.service.UpdateMatchHost(c.Request.Context(), id, req.MatchHost)
	})
}

func (h *ActionHandler) UpdateMatchApplication(c *gin.Context) {
	var req api.ModifyActionMatchApplicationRequest
	updateMatch(c, &req, func(id string) (*model.Action, error) {
		return h.service.UpdateMatchApplication(c.Request.Context(), id, req.MatchApplication)
	})
}

func (h *ActionHandler) UpdateMatchProvider(c *gin.Context) {
	var req api.ModifyActionMatchProviderRequest
	updateMatch(c, &req, func(id string) (*model.Action, error) {
		return h.service.UpdateMatchProvider(c.Request.Context(), id, req.MatchProvider)
	})
}

func (h *ActionHandler) UpdatePayload(c *gin.Context) {
	var e *model.Action
	var err error

	var req api.ModifyActionTypeAndPayloadRequest

	if err = c.ShouldBindJSON(&req); err != nil {
		AbortWithValidatorPayload(c, err)
		return
	}

	var pathParams api.IDUriRequest

	if err = c.ShouldBindUri(&pathParams); err != nil {
		AbortWithValidatorPayload(c, err)
		return
	}

	if e, err = h.service.UpdateTypeAndPayload(c.Request.Context(), pathParams.ID, constant.ActionType(req.Type), req.Payload); err != nil {
		_ = c.AbortWithError(ToHttpStatus(err), err)
		return
	}

	c.JSON(http.StatusOK, api.NewActionSingleResponse(toActionResponse(e)))
}

func (h *ActionHandler) UpdateEnabled(c *gin.Context) {
	var e *model.Action
	var err error

	var req api.ModifyActionEnabledRequest

	if err = c.ShouldBindJSON(&req); err != nil {
		AbortWithValidatorPayload(c, err)
		return
	}

	var pathParams api.IDUriRequest

	if err = c.ShouldBindUri(&pathParams); err != nil {
		AbortWithValidatorPayload(c, err)
		return
	}

	if e, err = h.service.UpdateEnabled(c.Request.Context(), pathParams.ID, req.Enabled); err != nil {
		_ = c.AbortWithError(ToHttpStatus(err), err)
		return
	}

	c.JSON(http.StatusOK, api.NewActionSingleResponse(toActionResponse(e)))
}

func (h *ActionHandler) Delete(c *gin.Context) {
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

func updateMatch(c *gin.Context, req any, update func(id string) (*model.Action, error)) {
	if err := c.ShouldBindJSON(req); err != nil {
		AbortWithValidatorPayload(c, err)
		return
	}

	var pathParams api.IDUriRequest
	if err := c.ShouldBindUri(&pathParams); err != nil {
		AbortWithValidatorPayload(c, err)
		return
	}

	e, err := update(pathParams.ID)
	if err != nil {
		_ = c.AbortWithError(ToHttpStatus(err), err)
		return
	}

	c.JSON(http.StatusOK, api.NewActionSingleResponse(toActionResponse(e)))
}
