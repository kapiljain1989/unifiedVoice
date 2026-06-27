package httputil

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	apperrors "github.com/unifiedvoice/pkg/errors"
)

type Meta struct {
	RequestID string `json:"request_id"`
	Timestamp string `json:"timestamp"`
}

type PaginationMeta struct {
	Total      int64 `json:"total"`
	Page       int   `json:"page"`
	PageSize   int   `json:"page_size"`
	TotalPages int   `json:"total_pages"`
}

type Response struct {
	Data       interface{}     `json:"data"`
	Meta       Meta            `json:"meta"`
	Pagination *PaginationMeta `json:"pagination,omitempty"`
}

type ErrorResponse struct {
	Error ErrorBody `json:"error"`
	Meta  Meta      `json:"meta"`
}

type ErrorBody struct {
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Details interface{} `json:"details,omitempty"`
}

func newMeta(c *gin.Context) Meta {
	requestID := c.GetHeader("X-Request-Id")
	if requestID == "" {
		requestID = "req_" + uuid.New().String()[:12]
	}
	return Meta{
		RequestID: requestID,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}
}

func Success(c *gin.Context, status int, data interface{}) {
	c.JSON(status, Response{
		Data: data,
		Meta: newMeta(c),
	})
}

func SuccessWithPagination(c *gin.Context, data interface{}, pagination PaginationMeta) {
	c.JSON(http.StatusOK, Response{
		Data:       data,
		Meta:       newMeta(c),
		Pagination: &pagination,
	})
}

func Error(c *gin.Context, err error) {
	appErr, ok := err.(*apperrors.AppError)
	if !ok {
		appErr = apperrors.Internal("internal server error", err)
	}

	c.JSON(appErr.HTTPStatus(), ErrorResponse{
		Error: ErrorBody{
			Code:    string(appErr.Code),
			Message: appErr.Message,
			Details: appErr.Details,
		},
		Meta: newMeta(c),
	})
}

func Created(c *gin.Context, data interface{}) {
	Success(c, http.StatusCreated, data)
}

func OK(c *gin.Context, data interface{}) {
	Success(c, http.StatusOK, data)
}

func Accepted(c *gin.Context, data interface{}) {
	Success(c, http.StatusAccepted, data)
}

func NoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}
