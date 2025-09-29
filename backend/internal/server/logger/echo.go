package logger

import (
	"fmt"
	"io"
	"log/slog"
	"os"

	"github.com/labstack/gommon/log"
)

func (l Logger) Echo(id string) EchoLogger {
	return EchoLogger{
		Logger: l,
		id:     id,
	}
}

type EchoLogger struct {
	Logger
	id string
}

func (e EchoLogger) Output() io.Writer {
	return os.Stdout
}

func (e EchoLogger) Prefix() string {
	return "slog"
}

func (e EchoLogger) Level() log.Lvl {
	return log.DEBUG
}

func (e EchoLogger) Print(i ...interface{}) {
	e.Info(i...)
}

func (e EchoLogger) Debug(i ...interface{}) {
	if len(i) == 0 {
		return
	}

	attrs := []any{slog.String("id", e.id)}
	if len(i) > 1 {
		attrs = append(attrs, i[1:]...)
	}

	e.Logger.Debug(fmt.Sprint(i[0]), attrs...)
}

func (e EchoLogger) Info(i ...interface{}) {
	if len(i) == 0 {
		return
	}

	attrs := []any{slog.String("id", e.id)}
	if len(i) > 1 {
		attrs = append(attrs, i[1:]...)
	}

	e.Logger.Info(fmt.Sprint(i[0]), attrs...)
}

func (e EchoLogger) Warn(i ...interface{}) {
	if len(i) == 0 {
		return
	}

	attrs := []any{slog.String("id", e.id)}
	if len(i) > 1 {
		attrs = append(attrs, i[1:]...)
	}

	e.Logger.Warn(fmt.Sprint(i[0]), attrs...)
}

func (e EchoLogger) Error(i ...interface{}) {
	if len(i) == 0 {
		return
	}

	msg, ok := i[0].(string)
	if !ok {
		return
	}

	attrs := []any{slog.String("id", e.id)}
	if len(i) > 1 {
		attrs = append(attrs, i[1:]...)
	}

	e.Logger.Error(msg, attrs...)
}

func (e EchoLogger) Fatal(i ...interface{}) {
	e.Error(i...)
}

func (e EchoLogger) Panic(i ...interface{}) {
	e.Error(i...)
}

func (e EchoLogger) SetOutput(w io.Writer)                     {}
func (e EchoLogger) SetPrefix(p string)                        {}
func (e EchoLogger) SetLevel(v log.Lvl)                        {}
func (e EchoLogger) SetHeader(h string)                        {}
func (e EchoLogger) Printf(format string, args ...interface{}) {}
func (e EchoLogger) Printj(j log.JSON)                         {}
func (e EchoLogger) Debugf(format string, args ...interface{}) {}
func (e EchoLogger) Debugj(j log.JSON)                         {}
func (e EchoLogger) Infof(format string, args ...interface{})  {}
func (e EchoLogger) Infoj(j log.JSON)                          {}
func (e EchoLogger) Warnf(format string, args ...interface{})  {}
func (e EchoLogger) Warnj(j log.JSON)                          {}
func (e EchoLogger) Errorf(format string, args ...interface{}) {}
func (e EchoLogger) Errorj(j log.JSON)                         {}
func (e EchoLogger) Fatalj(j log.JSON)                         {}
func (e EchoLogger) Fatalf(format string, args ...interface{}) {}
func (e EchoLogger) Panicj(j log.JSON)                         {}
func (e EchoLogger) Panicf(format string, args ...interface{}) {}
