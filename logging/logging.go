package logging

import (
	"log/slog"
	"os"
)

var LoggerConsole *slog.Logger
var LoggerFile *slog.Logger

func init() {
	file, err := os.OpenFile("haruweb.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		panic(err)
	}
	handlerFile := slog.NewJSONHandler(file, nil)
	LoggerFile = slog.New(handlerFile)
	handlerConsole := slog.NewJSONHandler(os.Stdout, nil)
	LoggerConsole = slog.New(handlerConsole)
}

func Info(msg string, args ...any) {
	LoggerFile.Info(msg, args...)
	LoggerConsole.Info(msg, args...)
}

func Debug(msg string, args ...any) {
	LoggerFile.Debug(msg, args...)
	LoggerConsole.Debug(msg, args...)
}

func Warn(msg string, args ...any) {
	LoggerFile.Warn(msg, args...)
	LoggerConsole.Warn(msg, args...)
}

func Error(msg string, args ...any) {
	LoggerFile.Error(msg, args...)
	LoggerConsole.Error(msg, args...)
}
