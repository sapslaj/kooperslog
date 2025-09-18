package kooperslog

import (
	"fmt"
	"log/slog"

	kooperlog "github.com/spotahome/kooper/v2/log"
)

// KooperLogger is the adapter that implements the `log.Logger` interface
type KooperLogger struct {
	Logger *slog.Logger
}

// New initializes a new KooperLogger with the given slog Logger
func New(logger *slog.Logger) KooperLogger {
	return KooperLogger{
		Logger: logger,
	}
}

func (l KooperLogger) Infof(format string, args ...any) {
	l.Logger.Info(fmt.Sprintf(format, args...))
}

func (l KooperLogger) Warningf(format string, args ...any) {
	l.Logger.Warn(fmt.Sprintf(format, args...))
}

func (l KooperLogger) Errorf(format string, args ...any) {
	l.Logger.Error(fmt.Sprintf(format, args...))
}

func (l KooperLogger) Debugf(format string, args ...any) {
	l.Logger.Debug(fmt.Sprintf(format, args...))
}

func (l KooperLogger) WithKV(kv kooperlog.KV) kooperlog.Logger {
	args := []any{}
	for k, v := range kv {
		args = append(args, k, v)
	}
	return KooperLogger{
		Logger: l.Logger.With(args...),
	}
}

// typecheck
var _ kooperlog.Logger = KooperLogger{}
