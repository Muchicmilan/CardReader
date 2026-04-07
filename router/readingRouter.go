package router

import (
	"CardReaderBackend/handlers"

	"github.com/gin-gonic/gin"
)

func readingRouter(router *gin.RouterGroup, handler *handlers.ReadingHandler) {
	readings := router.Group("/readings")
	{
		readings.GET("", handler.GetReadings)
	}
}
