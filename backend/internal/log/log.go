package log

import (
	"context"
	"log/slog"
	"os"
	"time"

	"vod-lab/internal/httpx"
)

type contextHandler struct {
	next    slog.Handler
	service string
}

func (h *contextHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.next.Enabled(ctx, level)
}

func (h *contextHandler) Handle(ctx context.Context, r slog.Record) error {
	if h.service != "" {
		r.AddAttrs(slog.String("service", h.service))
	}
	if rid, ok := httpx.RequestIDFromContext(ctx); ok {
		r.AddAttrs(slog.String("request_id", rid))
	}
	return h.next.Handle(ctx, r)
}

func (h *contextHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &contextHandler{next: h.next.WithAttrs(attrs), service: h.service}
}

func (h *contextHandler) WithGroup(name string) slog.Handler {
	return &contextHandler{next: h.next.WithGroup(name), service: h.service}
}

// New returns a JSON logger with keys:
// timestamp, level, service, request_id(when present), message.
func New(service string) *slog.Logger {
	opts := &slog.HandlerOptions{
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			switch a.Key {
			case slog.TimeKey:
				a.Key = "timestamp"
				if t, ok := a.Value.Any().(time.Time); ok {
					a.Value = slog.StringValue(t.UTC().Format(time.RFC3339Nano))
				}
			case slog.MessageKey:
				a.Key = "message"
			}
			return a
		},
	}

	base := slog.NewJSONHandler(os.Stdout, opts)
	return slog.New(&contextHandler{next: base, service: service})
}

// Setup sets the default slog logger and returns it.
func Setup(service string) *slog.Logger {
	lg := New(service)
	slog.SetDefault(lg)
	return lg
}


