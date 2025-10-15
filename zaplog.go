package zaplog

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/hivemindd/kit/env"
)

func Setup(serviceName string) *zap.Logger {

	if env.Is(env.Production) {
		// This might need to be adjusted depending on how logs will get aggregated by third party
		// log aggregation services.
		config := zap.NewProductionConfig()
		config.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
		logger, _ := config.Build()
		zap.ReplaceGlobals(logger)
		return logger
	}

	config := zap.NewDevelopmentConfig()
	config.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	logger, _ := config.Build()
	zap.ReplaceGlobals(logger)
	return logger
}
