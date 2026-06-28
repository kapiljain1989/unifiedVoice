package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/unifiedvoice/pkg/auth"
	apperrors "github.com/unifiedvoice/pkg/errors"
	"github.com/unifiedvoice/pkg/httputil"
	"github.com/unifiedvoice/services/tts/internal/service"
)

type HTTPHandler struct {
	ttsSvc service.TTSService
}

func NewHTTPHandler(ttsSvc service.TTSService) *HTTPHandler {
	return &HTTPHandler{ttsSvc: ttsSvc}
}

func (h *HTTPHandler) RegisterRoutes(r *gin.Engine, validator auth.TokenValidator) {
	v1 := r.Group("/v1/tts")
	v1.Use(auth.GinMiddleware(validator))
	{
		v1.POST("/synthesize", h.Synthesize)
		v1.GET("/voices", h.ListVoices)
		v1.GET("/requests", h.ListRequests)
		v1.GET("/requests/:id", h.GetRequest)
		v1.GET("/requests/:id/audio", h.GetAudio)
	}
}

type SynthesizeRequest struct {
	Text     string `json:"text" binding:"required"`
	VoiceID  string `json:"voice_id"`
	Language string `json:"language"`
	Format   string `json:"format"`
	Provider string `json:"provider"`
}

func (h *HTTPHandler) Synthesize(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	req, err := httputil.BindAndValidate[SynthesizeRequest](c)
	if err != nil {
		httputil.Error(c, err)
		return
	}

	if req.VoiceID == "" {
		req.VoiceID = "alloy"
	}
	if req.Language == "" {
		req.Language = "en"
	}
	if req.Format == "" {
		req.Format = "mp3"
	}

	result, err := h.ttsSvc.Synthesize(c.Request.Context(), service.SynthesizeInput{
		TenantID: uc.TenantID,
		UserID:   uc.UserID,
		Text:     req.Text,
		VoiceID:  req.VoiceID,
		Language: req.Language,
		Format:   req.Format,
		Provider: req.Provider,
	})
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "failed to synthesize"))
		return
	}

	httputil.OK(c, result)
}

func (h *HTTPHandler) ListVoices(c *gin.Context) {
	_, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	provider := c.Query("provider")
	language := c.Query("language")
	gender := c.Query("gender")

	voices, err := h.ttsSvc.ListVoices(c.Request.Context(), provider, language, gender)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "failed to list voices"))
		return
	}

	httputil.OK(c, voices)
}

func (h *HTTPHandler) ListRequests(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	if limit > 100 {
		limit = 100
	}

	requests, total, err := h.ttsSvc.ListRequests(c.Request.Context(), uc.TenantID, uc.UserID, limit, offset)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "failed to list requests"))
		return
	}

	totalPages := (total + limit - 1) / limit
	page := offset/limit + 1
	httputil.SuccessWithPagination(c, requests, httputil.PaginationMeta{
		Total:      int64(total),
		Page:       page,
		PageSize:   limit,
		TotalPages: totalPages,
	})
}

func (h *HTTPHandler) GetAudio(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	id := c.Param("id")
	data, contentType, err := h.ttsSvc.GetAudio(c.Request.Context(), uc.TenantID, id)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "failed to get audio"))
		return
	}

	c.Data(200, contentType, data)
}

func (h *HTTPHandler) GetRequest(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		httputil.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	id := c.Param("id")
	req, err := h.ttsSvc.GetRequest(c.Request.Context(), uc.TenantID, id)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "failed to get request"))
		return
	}
	if req == nil {
		httputil.Error(c, apperrors.NotFound("tts_request", id))
		return
	}

	httputil.OK(c, req)
}
