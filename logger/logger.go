package logger

import (
	"io"
	"log/slog"
	"os"
	"zesty/settings"
)

var Logger *slog.Logger

func Init(cfg *settings.LoggerConfig) (err error) {
	file, err := os.OpenFile(cfg.FileName, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		return err
	}
	var writers []io.Writer
	writers = append(writers, file)
	if cfg.EnableConsole {
		writers = append(writers, os.Stdout)
	}
	multiWriter := io.MultiWriter(writers...)

	slogLevel := slog.LevelInfo

	switch cfg.Level {
	case "debug":
		slogLevel = slog.LevelDebug
	case "info":
		slogLevel = slog.LevelInfo
	case "warn":
		slogLevel = slog.LevelWarn
	case "error":
		slogLevel = slog.LevelError
	default:
		slogLevel = slog.LevelInfo
	}

	// 创建 Handler 并设置日志级别
	handler := slog.NewJSONHandler(multiWriter, &slog.HandlerOptions{
		Level: slogLevel,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				return slog.String("time", a.Value.Time().Format("2006-01-02 15:04:05"))
			}
			return a
		},
	})

	Logger = slog.New(handler)
	return nil
}

func L() *slog.Logger {
	return Logger
}
