package framework

import (
	"context"
	"encoding/json"
	stdErrors "errors"
	"fmt"
	"net/http"

	"github.com/TejendraSinghBhandari/loksewa/internal/errors"
	logger "github.com/TejendraSinghBhandari/loksewa/pkg/logger"
	"github.com/gin-gonic/gin"
)

type ResponseStatus string

const (
	Failure ResponseStatus = "failure"
	Success ResponseStatus = "success"
)

type APIErrResponse struct {
	Status        ResponseStatus         `json:"status"`
	StatusCode    int                    `json:"-"`
	Message       string                 `json:"message"`
	ValidationErr errors.InvalidInputErr `json:"validationError,omitempty"`
	ErrorDetail   []string               `json:"errorDetail,omitempty"`
}

func WriteErrResponse(ctx *gin.Context, err error) {
	errResponse := BuildErrorResponse(err)
	ctx.JSON(errResponse.StatusCode, errResponse)
}

func BuildErrorResponse(err error) APIErrResponse {
	var appErr *errors.AppError
	if stdErrors.As(err, &appErr) {
		return APIErrResponse{
			Status:        Failure,
			StatusCode:    appErr.StatusCode,
			Message:       appErr.Message,
			ValidationErr: appErr.ValidationError,
			ErrorDetail:   appErr.GetStackTrace(),
		}
	} else {
		return APIErrResponse{
			Status:      Failure,
			StatusCode:  http.StatusInternalServerError,
			Message:     "An unexpected error occurred",
			ErrorDetail: []string{err.Error()},
		}
	}
}

type APISuccessResponse struct {
	Status ResponseStatus `json:"status"`
	// StatusCode int            `json:"statusCode"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

func WriteSuccessResponse(ctx *gin.Context, statusCode int, msg string, data any) {
	successResponse := BuildSuccessResponse(statusCode, msg, data)
	ctx.JSON(statusCode, successResponse)
}

func BuildSuccessResponse(statusCode int, msg string, data any) APISuccessResponse {
	return APISuccessResponse{
		Status: Success,
		// StatusCode: statusCode,
		Message: msg,
		Data:    data,
	}
}

func WriteJSONResponse(rw http.ResponseWriter, statusCode int, jsonResponse any) {
	var err error
	rw.Header().Add("Content-Type", "application/json")
	rw.WriteHeader(statusCode)
	err = json.NewEncoder(rw).Encode(jsonResponse)
	if err != nil {
		logger.Get().Error(context.TODO(), fmt.Sprintf("Failed to write api response. Error: %s", err.Error()))

	}
}
