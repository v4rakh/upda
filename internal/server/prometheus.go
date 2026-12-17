package server

import (
	"git.myservermanager.com/varakh/upda/internal/meta"
	"github.com/Depado/ginprom"
	"github.com/gin-gonic/gin"
)

// newPrometheus serves the Go runtime and request metrics under /metrics of e. Its Instrument middleware counts the
// requests of another engine.
func newPrometheus(e *gin.Engine) *ginprom.Prometheus {
	return ginprom.New(
		ginprom.Engine(e),
		// clients control the Host header, every distinct value would create metrics which are never removed
		ginprom.HostFunc(func(*gin.Context) string { return meta.Name }),
		ginprom.Namespace(""),
		ginprom.Subsystem(""),
	)
}
