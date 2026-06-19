package errors

import "net/http"

func JSONParsingError(where, errMsg string, err error) *AppError {
	return NewAppError(http.StatusBadRequest, ErrUnProcessableEntity, errMsg, "", where, nil, err)
}

func NotFound(where, errMsg string, err error) *AppError {
	return NewAppError(http.StatusNotFound, ErrNotFound, errMsg, err.Error(), where, nil, err)
}

func InternalServerError(where string, err error) *AppError {
	return NewAppError(http.StatusInternalServerError, ErrInternalError, "internal server error", err.Error(), where, nil, err)
}

func BadRequestError(where, errMsg string, err error) *AppError {
	return NewAppError(http.StatusBadRequest, ErrInternalError, errMsg, err.Error(), where, nil, err)
}

func ResourceConflict(where, errMsg string, err error) *AppError {
	return NewAppError(http.StatusConflict, ErrResourceConflict, errMsg, err.Error(), where, nil, err)
}

func InvalidInputError(where, errMsg string, validationErr InvalidInputErr) *AppError {
	return NewAppError(http.StatusBadRequest, ErrBadRequest, errMsg, ErrInvalidInput.Error(), where, validationErr, ErrInvalidInput)
}

func UnauthorizedError(where, errMsg string, err error) *AppError {
	return NewAppError(http.StatusUnauthorized, ErrUnauthorized, errMsg, err.Error(), where, nil, err)
}

func InvalidIDError(where, msg string, err error) *AppError {
	return NewAppError(http.StatusNotFound, ErrInvalidID, msg, err.Error(), where, nil, err)
}
