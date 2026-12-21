// SPDX-License-Identifier: AGPL-3.0-only

package ingest

import (
	"github.com/go-kit/log"
	"github.com/go-kit/log/level"
	"github.com/twmb/franz-go/pkg/kgo"
)

type logger struct {
	logger log.Logger
}

func newLogger(l log.Logger) *logger {
	return &logger{
		logger: log.With(l, "component", "kafka_client"),
	}
}

func (l *logger) Level() kgo.LogLevel {
	// The Kafka client calls Level() to check whether debug logging is enabled.
	// Reporting Info here made franz-go drop all of its internal debug
	// diagnostics (offset-load lifecycle, fetch lifecycle, metadata handling)
	// before they ever reached our go-kit logger, which made the Kafka
	// consumer impossible to debug even when running with -log.level=debug
	// (see grafana/tempo#8639). Report Debug and let go-kit's level filter
	// decide what actually gets emitted: at log level info the debug messages
	// are filtered out by the go-kit filter, at debug they flow through.
	return kgo.LogLevelDebug
}

func (l *logger) Log(lev kgo.LogLevel, msg string, keyvals ...any) {
	keyvals = append([]any{"msg", msg}, keyvals...)
	switch lev {
	case kgo.LogLevelDebug:
		level.Debug(l.logger).Log(keyvals...)
	case kgo.LogLevelInfo:
		level.Info(l.logger).Log(keyvals...)
	case kgo.LogLevelWarn:
		level.Warn(l.logger).Log(keyvals...)
	case kgo.LogLevelError:
		level.Error(l.logger).Log(keyvals...)
	case kgo.LogLevelNone:
		// Do nothing.
	}
}
