package router

import (
	"CardReaderBackend/handlers"
	"CardReaderBackend/services"

	"github.com/gin-gonic/gin"
)

func InitRoutes(r *gin.Engine, uh *handlers.UserHandler, rh *handlers.ReadingHandler, ns *services.NotificationService) {
	apiRouter := r.Group("/api")
	userRouter(apiRouter, uh)
	readingRouter(apiRouter, rh)
	notifRouter(apiRouter, ns)
}
