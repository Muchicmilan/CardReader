package router

import (
	"CardReaderBackend/internal/handlers"
	handlers2 "CardReaderBackend/internal/handlers"
	"CardReaderBackend/internal/services"
	"io"
	"time"

	"github.com/gin-gonic/gin"
)

func notifRouter(router *gin.RouterGroup, ns *services.NotificationService) {
	notifs := router.Group("/events")
	{
		notifs.GET("", func(c *gin.Context) {
			ch := ns.Register()
			defer ns.Unregister(ch)

			c.Header("Content-Type", "text/event-stream")
			c.Header("Cache-Control", "no-cache")
			c.Header("Connection", "keep-alive")
			c.Header("Transfer-Encoding", "chunked")
			c.Header("X-Accel-Buffering", "no")

			c.Stream(func(w io.Writer) bool {
				select {
				case <-ch:
					c.SSEvent("message", "refresh")
					return true
				case <-time.After(20 * time.Second):
					c.SSEvent("ping", "keep-alive")
					return true
				case <-c.Request.Context().Done():
					ns.Unregister(ch)
					return false
				}
			})
		})
	}
}

func readingRouter(router *gin.RouterGroup, handler *handlers.ReadingHandler) {
	readings := router.Group("/readings")
	{
		readings.GET("", handler.GetReadings)
	}
}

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

func InitRoutes(r *gin.Engine, uh *handlers2.UserHandler, rh *handlers2.ReadingHandler, ns *services.NotificationService) {
	apiRouter := r.Group("/api")
	userRouter(apiRouter, uh)
	readingRouter(apiRouter, rh)
	notifRouter(apiRouter, ns)
}
