package logger

import (
	"fmt"

	"go.uber.org/zap"
)

type LgInterface interface {
	Debug(message string, args ...interface{})
	Info(message string, args ...interface{})
	Warn(message string, args ...interface{})
	Error(message string, args ...interface{})
	Fatal(message string, args ...interface{})
}

type Logger struct {
	l *zap.SugaredLogger
}

func New(level string) *Logger {
	var l *zap.Logger

	if level == "debug" {
		l, _ = zap.NewDevelopment()
	} else {
		l, _ = zap.NewProduction()
	}

	s := l.Sugar()

	return &Logger{s}
}

func (l *Logger) Sync() {
	l.l.Sync()
}

func (l *Logger) Debug(message string, args ...interface{}) {
	if len(args) > 0 {
		l.l.Debug(createMessage(message, args))
		return
	}

	l.l.Debug(message)
}

func (l *Logger) Info(message string, args ...interface{}) {
	if len(args) > 0 {
		l.l.Info(createMessage(message, args))
		return
	}

	l.l.Info(message)
}

func (l *Logger) Warn(message string, args ...interface{}) {
	if len(args) > 0 {
		l.l.Warn(createMessage(message, args))
		return
	}

	l.l.Warn(message)
}

func (l *Logger) Error(message string, args ...interface{}) {
	if len(args) > 0 {
		l.l.Error(createMessage(message, args))
		return
	}

	l.l.Error(message)
}

func (l *Logger) Fatal(message string, args ...interface{}) {
	if len(args) > 0 {
		l.l.Fatal(createMessage(message, args))
		return
	}

	l.l.Fatal(message)
}

func createMessage(message string, args interface{}) string {
	return fmt.Sprintf("%s %v", message, args)
}
