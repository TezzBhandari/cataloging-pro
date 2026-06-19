package middleware

import (
	stdErrors "errors"
	"fmt"
	"strconv"

	appErrors "github.com/TejendraSinghBhandari/loksewa/internal/errors"
	"github.com/TejendraSinghBhandari/loksewa/internal/framework"
	"github.com/gin-gonic/gin"
)

func ExtractParamsIDInt64(key, entityName string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		paramIdStr := ctx.Param(key)

		paramID, err := strconv.ParseInt(paramIdStr, 10, 64)
		if err != nil {
			invalidIDErr := appErrors.InvalidIDError("middleware.ExtractParamsIDInt64", fmt.Sprintf("invalid %s id", entityName), stdErrors.New("The provided ID is not a valid integer"))
			framework.WriteErrResponse(ctx, invalidIDErr)
			ctx.Abort()
			return
		}
		ctx.Set(key, paramID)
		ctx.Next()
	}
}
