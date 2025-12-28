package logger

import (
	"log"
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var Log *zap.Logger

func InitLogger() {
	config := zap.NewProductionEncoderConfig()
	config.EncodeTime = zapcore.ISO8601TimeEncoder
	consoleEncoder := zapcore.NewConsoleEncoder(config)
	core := zapcore.NewCore(consoleEncoder, zapcore.AddSync(os.Stdout), zap.InfoLevel)
	Log = zap.New(core, zap.AddCaller())
	log.Println("Logger initialized")
}

func Info(message string, fields ...zap.Field) {
	if Log != nil {
		Log.Info(message, fields...)
	} else {
		log.Println("INFO: " + message)
	}
}

func Error(message string, fields ...zap.Field) {
	if Log != nil {
		Log.Error(message, fields...)
	} else {
		log.Println("ERROR: " + message)
	}
}
