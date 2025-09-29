package logger

import (
	"log/slog"
	"os"
	"strings"
)

const (
	LevelEcho = slog.LevelError + 4
)

type Logger struct {
	*slog.Logger
}

func New() *Logger {
	opts := &slog.HandlerOptions{
		Level:       slog.LevelDebug,
		ReplaceAttr: replaceAttr,
	}
	return &Logger{
		Logger: slog.New(slog.NewJSONHandler(os.Stdout, opts)),
	}
}

func replaceAttr(_ []string, a slog.Attr) slog.Attr {
	if a.Key == "msg" && a.Value.String() == "" {
		return slog.Attr{} // remove
	}
	if a.Key == "level" {
		level, ok := a.Value.Any().(slog.Level)
		if !ok {
			return a
		}
		if level == LevelEcho {
			a.Value = slog.StringValue("echo")
		} else {
			s := strings.ToLower(level.String())
			a.Value = slog.StringValue(s)
		}
	}
	return a
}

func Err(err error) slog.Attr {
	return slog.Any("error", err)
}
