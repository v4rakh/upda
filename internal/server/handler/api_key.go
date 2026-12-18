package handler

import (
	"net/http"

	"git.myservermanager.com/varakh/upda/api"
	"git.myservermanager.com/varakh/upda/internal/server/auth"
	"git.myservermanager.com/varakh/upda/internal/server/constant"
	"git.myservermanager.com/varakh/upda/internal/server/model"
	"git.myservermanager.com/varakh/upda/internal/server/service"
	"github.com/gin-gonic/gin"
)

type ApiKeyHandler struct {
	service *service.ApiKeyService
}

func NewApiKeyHandler(s *service.ApiKeyService) *ApiKeyHandler {
	return &ApiKeyHandler{service: s}
}

// GetAll lists a user's own keys, and every key for an admin, who may revoke them
func (h *ApiKeyHandler) GetAll(c *gin.Context) {
	profile := c.MustGet(auth.RouteContext).(*auth.Profile)

	keys, err := h.service.GetAll(c.Request.Context(), profile.Subject, profile.HasRole(constant.RoleAdmin))
	if err != nil {
		_ = c.AbortWithError(ToHttpStatus(err), err)
		return
	}

	data := make([]*api.ApiKeyResponse, 0, len(keys))
	for _, e := range keys {
		data = append(data, toApiKeyResponse(e))
	}

	c.JSON(http.StatusOK, api.NewDataResponseWithPayload(&api.ApiKeyPageResponse{Content: data}))
}

func (h *ApiKeyHandler) Create(c *gin.Context) {
	var req api.CreateApiKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		AbortWithValidatorPayload(c, err)
		return
	}

	profile := c.MustGet(auth.RouteContext).(*auth.Profile)

	e, key, err := h.service.Create(c.Request.Context(), profile.Subject, profile.PreferredUsername, profile.Roles, req.Label, constant.Role(req.Role), req.ExpiresAt)
	if err != nil {
		_ = c.AbortWithError(ToHttpStatus(err), err)
		return
	}

	r := toApiKeyResponse(e)
	r.Key = key
	c.JSON(http.StatusOK, &api.ApiKeySingleResponse{Data: *r})
}

func (h *ApiKeyHandler) Delete(c *gin.Context) {
	var pathParams api.IDUriRequest
	if err := c.ShouldBindUri(&pathParams); err != nil {
		AbortWithValidatorPayload(c, err)
		return
	}

	profile := c.MustGet(auth.RouteContext).(*auth.Profile)

	if err := h.service.Delete(c.Request.Context(), pathParams.ID, profile.Subject, profile.HasRole(constant.RoleAdmin)); err != nil {
		_ = c.AbortWithError(ToHttpStatus(err), err)
		return
	}

	c.Header(api.HeaderContentType, api.HeaderContentTypeApplicationJson)
	c.Status(http.StatusNoContent)
}

func toApiKeyResponse(e *model.ApiKey) *api.ApiKeyResponse {
	return &api.ApiKeyResponse{
		ID:        e.ID.String(),
		Label:     e.Label,
		Role:      e.Role,
		OwnerID:   e.OwnerID,
		Owner:     e.Owner,
		ExpiresAt: e.ExpiresAt,
		CreatedAt: e.CreatedAt,
		UpdatedAt: e.UpdatedAt,
	}
}
