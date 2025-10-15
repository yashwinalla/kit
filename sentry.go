package sentry

import (
	"context"
	"fmt"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/TheZeroSlave/zapsentry"
	"github.com/getsentry/sentry-go"

	"github.com/hivemindd/kit/env"
)

// AttachLogger to zap logger.
func AttachLogger(log *zap.Logger, DSN, serviceName string) *zap.Logger {
	if env.IsTest() {
		// do not attach logger in test environment
		return log
	}

	cfg := zapsentry.Configuration{
		Level:             zapcore.ErrorLevel, // when to send message to sentry
		EnableBreadcrumbs: true,               // enable sending breadcrumbs to Sentry
		BreadcrumbLevel:   zapcore.InfoLevel,  // at what level should we sent breadcrumbs to sentry
		Tags: map[string]string{
			"service_name": serviceName,
		},
	}
	core, err := zapsentry.NewCore(cfg, zapsentry.NewSentryClientFromDSN(DSN))
	// In case of err it will return noop core. so we can safely attach it.
	if err != nil {
		log.Warn("Failed to init zap", zap.Error(err))
	}

	log = zapsentry.AttachCoreToLogger(core, log)
	return log.With(zapsentry.NewScope())
}

// Tracef traces transaction execution in service. Use defer fn() on returned function.
func Tracef(serviceName, format string, v ...interface{}) func() {
	if env.IsTest() {
		// do not attach logger in dev environment
		return func() {}
	}

	span := sentry.StartSpan(context.Background(), serviceName,
		sentry.WithTransactionName(fmt.Sprintf(format, v...)))

	return func() {
		span.Finish()
	}
}

// Breadcrumbf log events as breadcrumbs.
func Breadcrumbf(category string, format string, v ...interface{}) {
	if env.IsTest() {
		// do not attach logger in dev environment
		return
	}

	sentry.AddBreadcrumb(&sentry.Breadcrumb{
		Category: category,
		Message:  fmt.Sprintf(format, v...),
		Level:    sentry.LevelInfo,
	})
}
