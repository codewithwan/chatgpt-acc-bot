package utils

import (
	"log"

	"go.uber.org/zap"
)

var Logger *zap.Logger
var Sugared *zap.SugaredLogger

func InitLogger() {
	var err error
	Logger, err = zap.NewProduction() // or zap.NewDevelopment() for readable console logs
	if err != nil {
		log.Fatalf("Failed to initialize zap logger: %v", err)
	}

	Sugared = Logger.Sugar()
}

func SyncLogger() {
	if Logger != nil {
		_ = Logger.Sync()
	}
}
