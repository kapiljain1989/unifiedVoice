package handler

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/unifiedvoice/pkg/auth"
	"github.com/unifiedvoice/services/llm-gateway/internal/service"
)

type GatewayHandler struct {
	svc    *service.GatewayService
	logger *zap.Logger
}

func NewGatewayHandler(svc *service.GatewayService, logger *zap.Logger) *GatewayHandler {
	return &GatewayHandler{svc: svc, logger: logger}
}

func (h *GatewayHandler) RegisterRoutes(r *gin.Engine, validator auth.TokenValidator) {
	v1 := r.Group("/v1")
	v1.Use(auth.GinMiddleware(validator))
	{
		v1.POST("/chat/completions", h.ChatCompletions)
		v1.GET("/models", h.ListModels)
	}
}

type chatRequest struct {
	Model       string          `json:"model"`
	Messages    json.RawMessage `json:"messages"`
	Stream      bool            `json:"stream"`
	Temperature *float64        `json:"temperature,omitempty"`
	MaxTokens   *int            `json:"max_tokens,omitempty"`
	TopP        *float64        `json:"top_p,omitempty"`
	Stop        json.RawMessage `json:"stop,omitempty"`
	Tools       json.RawMessage `json:"tools,omitempty"`
}

func (h *GatewayHandler) ChatCompletions(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}

	var req chatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	purpose := c.GetHeader("X-LLM-Purpose")
	if purpose == "" {
		purpose = "direct-api"
	}

	endpoint, apiKey, model, err := h.svc.ResolveProvider(c.Request.Context(), uc.TenantID, purpose)
	if err != nil {
		h.logger.Error("failed to resolve LLM provider", zap.Error(err))
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "no LLM provider configured"})
		return
	}

	if req.Model == "" {
		req.Model = model
	}

	body, err := json.Marshal(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to marshal request"})
		return
	}

	url := strings.TrimSuffix(endpoint, "/") + "/v1/chat/completions"
	proxyReq, err := http.NewRequestWithContext(c.Request.Context(), "POST", url, strings.NewReader(string(body)))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create request"})
		return
	}
	proxyReq.Header.Set("Content-Type", "application/json")
	if apiKey != "" {
		proxyReq.Header.Set("Authorization", "Bearer "+apiKey)
	}

	client := &http.Client{Timeout: 120 * time.Second}
	resp, err := client.Do(proxyReq)
	if err != nil {
		h.logger.Error("LLM request failed", zap.Error(err))
		c.JSON(http.StatusBadGateway, gin.H{"error": "LLM provider request failed"})
		return
	}
	defer resp.Body.Close()

	if !req.Stream {
		c.DataFromReader(resp.StatusCode, resp.ContentLength, resp.Header.Get("Content-Type"), resp.Body, nil)
		return
	}

	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.WriteHeader(resp.StatusCode)

	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		line := scanner.Text()
		fmt.Fprintf(c.Writer, "%s\n", line)
		c.Writer.(http.Flusher).Flush()
	}
}

func (h *GatewayHandler) ListModels(c *gin.Context) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}

	models, err := h.svc.ListModels(c.Request.Context(), uc.TenantID)
	if err != nil {
		h.logger.Error("failed to list models", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list models"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"object": "list", "data": models})
}
