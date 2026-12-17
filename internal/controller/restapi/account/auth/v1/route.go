package v1

import (
	"github.com/gin-gonic/gin"
	"github.com/thefalcon1977/go-template/internal/controller/restapi/account/auth/v1/handlers"
)

func RegisterRoutes(api *gin.RouterGroup, h *handlers.UserHandler) {
    users := api.Group("/users")
    {
        users.GET("/:id", h.GetUserByID)
        users.GET("/list", h.GetUserList)
    }
}