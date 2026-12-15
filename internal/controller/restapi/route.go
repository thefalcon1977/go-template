package restapi

import (
	"github.com/gin-gonic/gin"
	"github.com/thefalcon1977/go-template/internal/controller/restapi/account/auth/v1"
	"github.com/thefalcon1977/go-template/internal/controller/restapi/account/auth/v1/handlers"
)

func NewRouter(authHandler *handlers.UserHandler) *gin.Engine {
    r := gin.New()
    r.Use(gin.Recovery())

    api := r.Group("/api/v1")
    v1.RegisterRoutes(api, authHandler)

    return r
}