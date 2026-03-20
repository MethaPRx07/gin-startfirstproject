package handlers

import (
	"net/http"

	"github.com/gin-api/internal/models"
	"github.com/gin-api/internal/usecase"
	"github.com/gin-gonic/gin"
)

// UserHandler handles HTTP requests for users
type UserHandler struct {
	UserUsecase usecase.UserUsecase
}

// NewUserHandler sets up the routing group for users
func NewUserHandler(r *gin.RouterGroup, us usecase.UserUsecase) {
	handler := &UserHandler{
		UserUsecase: us,
	}
	
	userGroup := r.Group("/users")
	{
		userGroup.GET("", handler.FetchUsers)
		userGroup.GET("/:id", handler.GetByID)
	}
}

// FetchUsers handles GET /users
func (u *UserHandler) FetchUsers(c *gin.Context) {
	users, err := u.UserUsecase.FetchUsers(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.Response{
			Status:  http.StatusInternalServerError,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.Response{
		Status:  http.StatusOK,
		Message: "Success",
		Data:    users,
	})
}

// GetByID handles GET /users/:id
func (u *UserHandler) GetByID(c *gin.Context) {
	id := c.Param("id")

	user, err := u.UserUsecase.GetUserByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, models.Response{
			Status:  http.StatusNotFound,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.Response{
		Status:  http.StatusOK,
		Message: "Success",
		Data:    user,
	})
}
