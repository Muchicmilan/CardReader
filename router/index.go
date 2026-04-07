package router

import (
	"CardReaderBackend/handlers"

	"github.com/gin-gonic/gin"
)

func InitRoutes(r *gin.Engine, uh *handlers.UserHandler, rh *handlers.ReadingHandler) {
	apiRouter := r.Group("/api")
	userRouter(apiRouter, uh)
	readingRouter(apiRouter, rh)
}
