package router

import (
	"CardReaderBackend/handlers"

	"github.com/gin-gonic/gin"
)

func userRouter(router *gin.RouterGroup, handler *handlers.UserHandler) {
	users := router.Group("/users")
	{
		users.POST("/create", handler.CreateUser)
		users.GET("/all", handler.GetUsers)
		users.DELETE("/delete/:keycode", handler.DeleteUser)
		users.PATCH("/deactivate:keycode", handler.DeactivateUser)
		users.PATCH("/activate:keycode", handler.ActivateUser)
	}
}
