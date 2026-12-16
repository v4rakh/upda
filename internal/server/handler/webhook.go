package handler

import (
	"net/http"

	"git.myservermanager.com/varakh/upda/api"
	"git.myservermanager.com/varakh/upda/internal/server/constant"
	"git.myservermanager.com/varakh/upda/internal/server/model"
	"git.myservermanager.com/varakh/upda/internal/server/service"
	"github.com/gin-gonic/gin"
)

type WebhookHandler struct {
	service service.WebhookService
}

func NewWebhookHandler(s *service.WebhookService) *WebhookHandler {
	return &WebhookHandler{service: *s}
}

func (h *WebhookHandler) Paginate(c *gin.Context) {
	var queryParams api.PaginateWebhookRequest
	var err error
	if err = c.ShouldBindQuery(&queryParams); err != nil {
		AbortWithValidatorPayload(c, err)
		return
	}

	var webhooks []*model.Webhook
	if webhooks, err = h.service.Paginate(c.Request.Context(), queryParams.Page, queryParams.PageSize, queryParams.OrderBy, queryParams.Order); err != nil {
		_ = c.AbortWithError(ToHttpStatus(err), err)
		return
	}

	var data []*api.WebhookResponse
	data = make([]*api.WebhookResponse, 0, len(webhooks))

	for _, e := range webhooks {
		data = append(data, &api.WebhookResponse{
			ID:                    e.ID.String(),
			Label:                 e.Label,
			Type:                  e.Type,
			IgnoreHost:            e.IgnoreHost,
			IgnoreHostReplacement: e.IgnoreHostReplacement,
			CreatedAt:             e.CreatedAt,
			UpdatedAt:             e.UpdatedAt,
		})
	}

	var totalElements int64
	if totalElements, err = h.service.Count(c.Request.Context()); err != nil {
		_ = c.AbortWithError(ToHttpStatus(err), err)
		return
	}

	totalPages := (totalElements + int64(queryParams.PageSize) - 1) / int64(queryParams.PageSize)
	c.JSON(http.StatusOK, api.NewDataResponseWithPayload(api.NewWebhookPageResponse(data, queryParams.Page, queryParams.PageSize, queryParams.OrderBy, queryParams.Order, totalElements, totalPages)))
}

func (h *WebhookHandler) Get(c *gin.Context) {
	var err error
	var pathParams api.IDUriRequest

	if err = c.ShouldBindUri(&pathParams); err != nil {
		AbortWithValidatorPayload(c, err)
		return
	}

	var e *model.Webhook
	if e, err = h.service.Get(c.Request.Context(), pathParams.ID); err != nil {
		_ = c.AbortWithError(ToHttpStatus(err), err)
		return
	}

	c.JSON(http.StatusOK, api.NewWebhookSingleResponse(e.ID.String(), e.Label, e.Type, e.IgnoreHost, e.IgnoreHostReplacement, "", e.CreatedAt, e.UpdatedAt))
}

func (h *WebhookHandler) Create(c *gin.Context) {
	var e *model.Webhook
	var err error

	var req api.CreateWebhookRequest

	if err = c.ShouldBindJSON(&req); err != nil {
		AbortWithValidatorPayload(c, err)
		return
	}

	if e, err = h.service.Create(c.Request.Context(), req.Label, constant.WebhookType(req.Type), req.IgnoreHost, req.IgnoreHostReplacement); err != nil {
		_ = c.AbortWithError(ToHttpStatus(err), err)
		return
	}

	c.JSON(http.StatusOK, api.NewWebhookSingleResponse(e.ID.String(), e.Label, e.Type, e.IgnoreHost, e.IgnoreHostReplacement, e.Token, e.CreatedAt, e.UpdatedAt))
}

func (h *WebhookHandler) UpdateLabel(c *gin.Context) {
	var e *model.Webhook
	var err error

	var req api.ModifyWebhookLabelRequest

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

	c.JSON(http.StatusOK, api.NewWebhookSingleResponse(e.ID.String(), e.Label, e.Type, e.IgnoreHost, e.IgnoreHostReplacement, "", e.CreatedAt, e.UpdatedAt))
}

func (h *WebhookHandler) UpdateIgnoreHost(c *gin.Context) {
	var e *model.Webhook
	var err error

	var req api.ModifyWebhookIgnoreHostRequest

	if err = c.ShouldBindJSON(&req); err != nil {
		AbortWithValidatorPayload(c, err)
		return
	}

	var pathParams api.IDUriRequest

	if err = c.ShouldBindUri(&pathParams); err != nil {
		AbortWithValidatorPayload(c, err)
		return
	}

	if e, err = h.service.UpdateIgnoreHost(c.Request.Context(), pathParams.ID, req.IgnoreHost); err != nil {
		_ = c.AbortWithError(ToHttpStatus(err), err)
		return
	}

	c.JSON(http.StatusOK, api.NewWebhookSingleResponse(e.ID.String(), e.Label, e.Type, e.IgnoreHost, e.IgnoreHostReplacement, "", e.CreatedAt, e.UpdatedAt))
}

func (h *WebhookHandler) UpdateIgnoreHostReplacement(c *gin.Context) {
	var e *model.Webhook
	var err error

	var req api.ModifyWebhookIgnoreHostReplacementRequest

	if err = c.ShouldBindJSON(&req); err != nil {
		AbortWithValidatorPayload(c, err)
		return
	}

	var pathParams api.IDUriRequest

	if err = c.ShouldBindUri(&pathParams); err != nil {
		AbortWithValidatorPayload(c, err)
		return
	}

	if e, err = h.service.UpdateIgnoreHostReplacement(c.Request.Context(), pathParams.ID, req.IgnoreHostReplacement); err != nil {
		_ = c.AbortWithError(ToHttpStatus(err), err)
		return
	}

	c.JSON(http.StatusOK, api.NewWebhookSingleResponse(e.ID.String(), e.Label, e.Type, e.IgnoreHost, e.IgnoreHostReplacement, "", e.CreatedAt, e.UpdatedAt))
}

func (h *WebhookHandler) Delete(c *gin.Context) {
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
