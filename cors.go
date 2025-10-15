package cors

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/hivemindd/kit/env"
)

type OriginGetter interface {
	Get(c *gin.Context) string
}

type DefaultAllowedOrigins struct{}

// Get allowed origin.
func (DefaultAllowedOrigins) Get(c *gin.Context) string {
	switch {
	case env.IsStg():
		return "https://stage.blah-blah.com" // TODO
	case env.IsProd():
		return "https://blah-blah.com" // TODO
	case env.IsQA():
		return "https://qa.blah-blah.com" // TODO
	default:
		return c.GetHeader("Origin")
	}
}

// CORS returns the location middleware with default configuration.
func CORS(allowed OriginGetter) gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := allowed.Get(c)
		c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Origin, Authorization, Content-Type, Content-Length")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE, PATCH")

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}
