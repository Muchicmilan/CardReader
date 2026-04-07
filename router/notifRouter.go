package router

import (
	"CardReaderBackend/services"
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
