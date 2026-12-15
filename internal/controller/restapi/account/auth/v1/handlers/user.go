package handlers

import (
	"net/http"
	"strconv"

	"github.com/thefalcon1977/go-template/pkg/logger"
	"github.com/thefalcon1977/go-template/internal/controller/restapi/account/auth/v1/response"

	"github.com/gin-gonic/gin"
	"github.com/thefalcon1977/go-template/internal/repository/data_access_layer"
)

type UserHandler struct {
    users *dataaccesslayer.UserRepository
}

func NewUserHandler(users *dataaccesslayer.UserRepository) *UserHandler {
	return &UserHandler{users: users}
}

func (h *UserHandler) GetUserByID(c *gin.Context) {
	l, _ := logger.New("", "", "", "user.get_user_by_id")
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
    if err != nil || id <= 0 {
        l.Error(err)
        c.JSON(http.StatusBadRequest, gin.H{
            "success": false,
            "message": "Invalid user ID",
        })
        return
    }

	user, err := h.users.GetUserByID(c.Request.Context(), id)
	if err != nil {
		l.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to get user",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
        "success": true,
        "message": "User retrieved successfully",
        "data":    response.UserResponse{
			ID:        user.ID,
			Username:  user.Username,
			Email:     user.Email,
			IsActive:  user.IsActive,
			CreatedAt: user.CreatedAt,
			UpdatedAt: user.UpdatedAt,
		},
    })
}