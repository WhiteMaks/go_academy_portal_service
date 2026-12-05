package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
	"github.com/WhiteMaks/go_academy_portal_service/internal/model"
	"github.com/WhiteMaks/go_academy_portal_service/internal/service"
	"github.com/WhiteMaks/go_academy_portal_service/util"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type authMiddlewareUserStub struct {
	getUserV1 func(ctx context.Context, username string) (model.GetUserV1Response, error)
}

func (s authMiddlewareUserStub) GetUserV1(ctx context.Context, username string) (model.GetUserV1Response, error) {
	if s.getUserV1 != nil {
		return s.getUserV1(ctx, username)
	}
	return model.GetUserV1Response{}, nil
}

func (s authMiddlewareUserStub) CreateUserV1(ctx context.Context, request model.PostUserV1Request) (model.PostUserV1Response, error) {
	return model.PostUserV1Response{}, nil
}

func (s authMiddlewareUserStub) CreateAdminV1(ctx context.Context, request model.PostUserV1Request) (model.PostUserV1Response, error) {
	return model.PostUserV1Response{}, nil
}

func (s authMiddlewareUserStub) GenerateUserTokenV1(ctx context.Context, request model.PostUserTokenV1Request) (model.PostUserTokenV1Response, error) {
	return model.PostUserTokenV1Response{}, nil
}

func (s authMiddlewareUserStub) HasAccess(ctx context.Context, payload *util.Payload, roles []database.RootUserRole) bool {
	return false
}

type authMiddlewareTokenStub struct {
	verifyToken func(token string) (*util.Payload, error)
}

func (s authMiddlewareTokenStub) CreateToken(username string, role string) (string, error) {
	return "", errors.New("not implemented")
}

func (s authMiddlewareTokenStub) VerifyToken(token string) (*util.Payload, error) {
	if s.verifyToken != nil {
		return s.verifyToken(token)
	}
	return nil, util.ErrTokenInvalid
}

func runAuthMiddleware(t *testing.T, tokenMaker util.TokenMaker, userService service.UserService, authorization string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)

	handlerCalled := false
	router := gin.New()
	router.GET("/protected", AuthMiddleware(tokenMaker, userService), func(c *gin.Context) {
		handlerCalled = true
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	if authorization != "" {
		req.Header.Set("authorization", authorization)
	}
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	require.False(t, handlerCalled, "handler must not run when auth fails")
	return w
}

func TestAuthMiddleware_MissingHeader(t *testing.T) {
	w := runAuthMiddleware(t, authMiddlewareTokenStub{}, authMiddlewareUserStub{}, "")
	require.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAuthMiddleware_InvalidHeaderFormat(t *testing.T) {
	w := runAuthMiddleware(t, authMiddlewareTokenStub{}, authMiddlewareUserStub{}, "BearerOnlyOneField")
	require.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAuthMiddleware_NonBearerType(t *testing.T) {
	w := runAuthMiddleware(t, authMiddlewareTokenStub{}, authMiddlewareUserStub{}, "Basic abc")
	require.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAuthMiddleware_InvalidToken(t *testing.T) {
	w := runAuthMiddleware(t, authMiddlewareTokenStub{
		verifyToken: func(token string) (*util.Payload, error) {
			return nil, util.ErrTokenInvalid
		},
	}, authMiddlewareUserStub{}, "Bearer bad-token")
	require.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAuthMiddleware_UserNotFound(t *testing.T) {
	tokenMaker := util.NewJWTTokenMaker("secret-key", time.Hour)
	token, err := tokenMaker.CreateToken("ghost", string(database.RootUserRoleAdmin))
	require.NoError(t, err)

	w := runAuthMiddleware(t, tokenMaker, authMiddlewareUserStub{
		getUserV1: func(ctx context.Context, username string) (model.GetUserV1Response, error) {
			require.Equal(t, "ghost", username)
			return model.GetUserV1Response{}, service.ErrAuthenticatedUserNotFound
		},
	}, "Bearer "+token)
	require.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAuthMiddleware_UserServiceError(t *testing.T) {
	tokenMaker := util.NewJWTTokenMaker("secret-key", time.Hour)
	token, err := tokenMaker.CreateToken("admin", string(database.RootUserRoleAdmin))
	require.NoError(t, err)

	w := runAuthMiddleware(t, tokenMaker, authMiddlewareUserStub{
		getUserV1: func(ctx context.Context, username string) (model.GetUserV1Response, error) {
			return model.GetUserV1Response{}, errors.New("db down")
		},
	}, "Bearer "+token)
	require.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestAuthMiddleware_SuccessSetsPayload(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tokenMaker := util.NewJWTTokenMaker("secret-key", time.Hour)
	token, err := tokenMaker.CreateToken("admin", string(database.RootUserRoleAdmin))
	require.NoError(t, err)

	var gotPayload *util.Payload
	router := gin.New()
	router.GET("/protected", AuthMiddleware(tokenMaker, authMiddlewareUserStub{
		getUserV1: func(ctx context.Context, username string) (model.GetUserV1Response, error) {
			return model.GetUserV1Response{Username: username}, nil
		},
	}), func(c *gin.Context) {
		raw, ok := c.Get(AuthorizationPayload)
		require.True(t, ok)
		gotPayload = raw.(*util.Payload)
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	require.NotNil(t, gotPayload)
	require.Equal(t, "admin", gotPayload.Username)
}
