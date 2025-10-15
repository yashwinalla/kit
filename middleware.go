package zaplog

import (
	"net/http/httputil"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// LogRequest is zap logging middleware for gin framework.
// Set dump parameter to output entire request.
func LogRequest(logger *zap.Logger, dump bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path

		// dump request.
		var httpRequest []byte
		if dump {
			httpRequest, _ = httputil.DumpRequest(c.Request, false)
		}

		c.Next()

		took := time.Since((start))
		status := c.Writer.Status()
		zapFields := []zap.Field{
			zap.Any("uuid", c.Value("uuid")),
			zap.Int("status", status),
			zap.String("path", path),
			zap.String("query", c.Request.URL.RawQuery),
			zap.String("remote", c.ClientIP()),
			zap.String("user-agent", c.Request.UserAgent()),
			zap.Duration("took", took),
		}

		if dump {
			zapFields = append(zapFields, zap.String("request", string(httpRequest)))
		}

		if len(c.Errors) > 0 {
			logger.Error(c.Errors.String(), zapFields...)
		} else {
			logger.Info("ok", zapFields...)
		}
	}
}
