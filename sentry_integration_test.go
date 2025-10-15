//go:build integration
// +build integration

package sentry

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/getsentry/sentry-go"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/hivemindd/kit/zaplog"
)

// IMPORTANT:
// comment out these lines in sentry.go to make tests work!
// if env.IsTest() {
// 		return
// }

const serviceName = "sentry-testing-service"

func TestSentryLogging(t *testing.T) {
	dsn := os.Getenv("SENTRY_DSN")

	lg := zaplog.Setup(serviceName)

	logger := AttachLogger(lg, dsn, serviceName)
	defer logger.Sync()

	logger.Info("breadcrumb")
	logger.Info("breadcrumb second")
	logger.Info("breadcrumb third")

	err := errors.New("critical error")
	logger.Error("Error test with Sentry with breadcrumbs:", zap.Error(err))
}

func TestSentryTrace(t *testing.T) {
	dsn := os.Getenv("SENTRY_DSN")

	// Initialize Sentry before hand to use it in middleware.
	if err := sentry.Init(sentry.ClientOptions{
		Dsn: dsn,
		// Specify a fixed sample rate:
		TracesSampleRate: 1.0, // set this to 0.2 in production

	}); err != nil {
		t.Errorf("Sentry initialization failed: %v\n", err)
	}

	for i := 0; i < 10; i++ {

		go func() {
			span := Tracef(serviceName, "start tracing: %d", 1)
			time.Sleep(time.Second)
			defer span()
		}()
	}
}

func testMiddlewareRequest(t *testing.T, r *gin.Engine, expectedHTTPCode int) {
	req, _ := http.NewRequest("GET", "/", nil)

	testHTTPResponse(t, r, req, func(w *httptest.ResponseRecorder) bool {
		return w.Code == expectedHTTPCode
	})
}

// Helper function to process a request and test its response
func testHTTPResponse(t *testing.T, r *gin.Engine, req *http.Request, f func(w *httptest.ResponseRecorder) bool) {
	// Create a response recorder
	w := httptest.NewRecorder()

	// Create the service and process the above request.
	r.ServeHTTP(w, req)
	if !f(w) {
		t.Fail()
	}
}

func TestBreadcrumbMiddleware(t *testing.T) {
	dsn := os.Getenv("SENTRY_DSN")

	lg := zaplog.Setup(serviceName)
	logger := AttachLogger(lg, dsn, serviceName)
	defer logger.Sync()

	r := gin.Default()
	r.GET("/", BreadcrumbRequest(logger), func(c *gin.Context) {
		err := errors.New("critical error")
		logger.Error("Error inside middleware Sentry", zap.Error(err))
		c.Status(http.StatusOK)
	})

	testMiddlewareRequest(t, r, http.StatusOK)
}
