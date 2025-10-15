package gmetrics

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/penglongli/gin-metrics/ginmetrics"
)

const defaultPort = ":2111"

func Expose(r gin.IRoutes, serviceName, port string) {
	metricRouter := gin.Default()

	m := ginmetrics.GetMonitor()
	// Prefix is service name without 'service' suffix.
	s := strings.TrimSuffix(serviceName, "service")
	s = strings.ReplaceAll(s, "-", "_")
	if !strings.HasSuffix(s, "_") {
		s += "_"
	}
	m.SetMetricPrefix(s)

	// use metric middleware with metric path
	m.SetMetricPath(defaultMetricPath)
	// set metric path expose to metric router
	m.UseWithoutExposingEndpoint(r)

	// metrics with extensions.
	mExt := GetMonitorExt(m)
	mExt.SetMetricPath(defaultMetricPath)
	mExt.UseWithoutExposingEndpoint(r)

	m.Expose(metricRouter)

	go func() {
		if port == "" {
			port = defaultPort
		}
		_ = metricRouter.Run(port)
	}()

}
