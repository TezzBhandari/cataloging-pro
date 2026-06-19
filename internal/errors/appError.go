package errors

import (
	"errors"
	"runtime"
	"strings"
)

type ErrorCode string
type InvalidInputErr map[string][]string

const (
	ErrNotFound            ErrorCode = "NotFound"
	ErrInvalidID           ErrorCode = "invalidID"
	ErrResourceConflict    ErrorCode = "ResourceConflict"
	ErrBadRequest          ErrorCode = "BadRequest"
	ErrInternalError       ErrorCode = "InternalError"
	ErrUniqueConstraint    ErrorCode = "InternalError"
	ErrUnProcessableEntity ErrorCode = "UnProcessableEntity"
	ErrUnauthorized        ErrorCode = "Unauthorized"
)

var (
	ErrInvalidInput = errors.New("invalid input fields")
)

type AppError struct {
	StatusCode      int             `json:"status_code"`
	ErrorCode       ErrorCode       `json:"error_code"`
	Message         string          `json:"message"` // Message to be display to the end user without debugging information
	ValidationError InvalidInputErr `json:"validation_error"`
	DetailedError   string          `json:"detailed_error"` // Internal error string to help the developer
	FunctionName    string          `json:"function_name"`
	FileName        string          `json:"file_name"`
	Line            int             `json:"line"`
	Wrapped         error           `json:"wrapped"`
	Where           string          `json:"where"` // The function where it happened in the form of Struct.Func
}

func NewAppError(statusCode int, errorCode ErrorCode, message, detailedError, where string, validationErr InvalidInputErr, err error) *AppError {
	fnName, fileName, line := captureCallerInfo()
	return &AppError{
		StatusCode:      statusCode,
		ErrorCode:       errorCode,
		Message:         message,
		ValidationError: validationErr,
		DetailedError:   detailedError,
		Where:           where,
		FunctionName:    fnName,
		FileName:        fileName,
		Line:            line,
		Wrapped:         err,
	}
}

func (aErr *AppError) GetStackTrace() []string {
	var stackTrace = make([]string, 0)
	lastErr := aErr.Wrapped
	for lastErr != nil {
		if appErr, ok := lastErr.(*AppError); ok {
			stackTrace = append(stackTrace, appErr.Message)
			lastErr = appErr.Unwrap()
		} else {
			stackTrace = append(stackTrace, lastErr.Error())
			break
		}

	}
	return stackTrace
}

func (er *AppError) Error() string {
	var sb strings.Builder
	sb.WriteString(er.Message)
	if er.DetailedError != "" {
		sb.WriteString(er.DetailedError)
	}
	return sb.String()
}

func (er *AppError) Wrap(err error) *AppError {
	er.Wrapped = err
	return er
}

func (er *AppError) Unwrap() error {
	return er.Wrapped
}

func captureCallerInfo() (string, string, int) {
	functionName, fileName, line, ok := runtime.Caller(3)
	if !ok {
		return "unknown", "unknown", 0
	}
	fn := runtime.FuncForPC(functionName)
	fnName := "unknown"
	if fn != nil {
		fnName = fn.Name()
	}
	return fnName, fileName, line
}
