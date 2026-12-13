package controller

import (
	"net/http"

	"github.com/WhiteMaks/go_academy_portal_service/util/applog"
	"github.com/gin-gonic/gin"
)

func logUnhandledServiceError(c *gin.Context, domain string, err error) {
	applog.LogHTTPError(c, domain, err, http.StatusInternalServerError)
}
