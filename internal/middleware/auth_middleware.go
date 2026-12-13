package middleware

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/WhiteMaks/go_academy_portal_service/internal/service"
	"github.com/WhiteMaks/go_academy_portal_service/util"
	"github.com/WhiteMaks/go_academy_portal_service/util/applog"
	"github.com/gin-gonic/gin"
)

const (
	AuthorizationPayload = "authorization_payload"
)

func AuthMiddleware(tokenMaker util.TokenMaker, userService service.UserService) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		authorizationHeader := ctx.GetHeader("authorization")
		if len(authorizationHeader) == 0 {
			err := errors.New("authorization header is required")
			applog.FromGin(ctx).Warn("missing authorization header")
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, service.PrepareErrorResponse(err))
			return
		}

		fields := strings.Fields(authorizationHeader)
		if len(fields) != 2 {
			err := errors.New("invalid authorization header format")
			applog.FromGin(ctx).Warn("invalid authorization header format")
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, service.PrepareErrorResponse(err))
			return
		}

		authorizationType := strings.ToLower(fields[0])
		if authorizationType != "bearer" {
			err := fmt.Errorf("invalid authorization header type %s", authorizationType)
			applog.FromGin(ctx).Warn("invalid authorization scheme", "scheme", authorizationType)
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, service.PrepareErrorResponse(err))
			return
		}

		token := fields[1]
		payload, err := tokenMaker.VerifyToken(token)
		if err != nil {
			applog.FromGin(ctx).Warn("token verification failed", "error", err.Error())
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, service.PrepareErrorResponse(err))
			return
		}

		_, err = userService.GetUserV1(ctx.Request.Context(), payload.Username)
		if errors.Is(err, service.ErrAuthenticatedUserNotFound) {
			applog.FromGin(ctx).Warn("authenticated user not found", "username", payload.Username)
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, service.PrepareErrorResponse(util.ErrTokenInvalid))
			return
		}
		if err != nil {
			applog.LogHTTPError(ctx, "auth", err, http.StatusInternalServerError)
			ctx.AbortWithStatusJSON(http.StatusInternalServerError, service.PrepareErrorResponse(errors.New("internal server error")))
			return
		}

		ctx.Set(AuthorizationPayload, payload)
		ctx.Next()
	}
}
