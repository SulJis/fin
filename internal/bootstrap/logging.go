package bootstrap

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/suljis/fin/pkg/logging"
)

type Loggers struct {
	App     logging.Logger
	Access  logging.Logger
	closers []io.Closer
}

func SetupLoggers(cfg LoggingConfig) (*Loggers, error) {
	if err := os.MkdirAll("logs", 0o755); err != nil {
		return nil, err
	}

	appLogFile, err := openLogFile(filepath.Join("logs", "app.log"))
	if err != nil {
		return nil, err
	}

	accessLogFile, err := openLogFile(filepath.Join("logs", "access.log"))
	if err != nil {
		_ = appLogFile.Close()
		return nil, err
	}

	handler, err := newHandler(cfg, os.Stdout, appLogFile)
	if err != nil {
		_ = appLogFile.Close()
		_ = accessLogFile.Close()
		return nil, err
	}

	accessHandler, err := newHandler(cfg, os.Stdout, accessLogFile)
	if err != nil {
		_ = appLogFile.Close()
		_ = accessLogFile.Close()
		return nil, err
	}

	return &Loggers{
		App:     logging.New(handler),
		Access:  logging.New(accessHandler),
		closers: []io.Closer{appLogFile, accessLogFile},
	}, nil
}

func (l *Loggers) Close() error {
	if l == nil {
		return nil
	}

	var err error
	for _, closer := range l.closers {
		err = errors.Join(err, closer.Close())
	}

	return err
}

func newHandler(cfg LoggingConfig, stdout io.Writer, file io.Writer) (slog.Handler, error) {
	var level slog.Level
	if err := level.UnmarshalText([]byte(cfg.Level)); err != nil {
		return nil, err
	}

	options := &slog.HandlerOptions{Level: level}
	return &fanoutHandler{handlers: []slog.Handler{
		slog.NewTextHandler(stdout, options),
		slog.NewJSONHandler(file, options),
	}}, nil
}

type fanoutHandler struct {
	handlers []slog.Handler
}

func (h *fanoutHandler) Enabled(ctx context.Context, level slog.Level) bool {
	for _, handler := range h.handlers {
		if handler.Enabled(ctx, level) {
			return true
		}
	}

	return false
}

func (h *fanoutHandler) Handle(ctx context.Context, record slog.Record) error {
	var err error
	for _, handler := range h.handlers {
		if !handler.Enabled(ctx, record.Level) {
			continue
		}

		err = errors.Join(err, handler.Handle(ctx, record.Clone()))
	}

	return err
}

func (h *fanoutHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	handlers := make([]slog.Handler, 0, len(h.handlers))
	for _, handler := range h.handlers {
		handlers = append(handlers, handler.WithAttrs(attrs))
	}

	return &fanoutHandler{handlers: handlers}
}

func (h *fanoutHandler) WithGroup(name string) slog.Handler {
	handlers := make([]slog.Handler, 0, len(h.handlers))
	for _, handler := range h.handlers {
		handlers = append(handlers, handler.WithGroup(name))
	}

	return &fanoutHandler{handlers: handlers}
}

func openLogFile(path string) (*os.File, error) {
	return os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
}
