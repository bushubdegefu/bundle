package logs

import (
	"bytes"
	"encoding/json"

	"go.uber.org/zap/zapcore"
)

type prettyWriteSyncer struct {
	ws zapcore.WriteSyncer
}

func (p prettyWriteSyncer) Write(b []byte) (int, error) {
	var buf bytes.Buffer
	if err := json.Indent(&buf, b, "", "  "); err != nil {
		return p.ws.Write(b) // fallback to original if indent fails
	}
	return p.ws.Write(buf.Bytes())
}

func (p prettyWriteSyncer) Sync() error {
	return p.ws.Sync()
}

// nopSyncWriter wraps a zapcore.WriteSyncer and ignores Sync calls.
// This prevents the background flushLoop from blocking on disk I/O.
type nopSyncWriter struct {
	zapcore.WriteSyncer
}

func (w *nopSyncWriter) Sync() error {
	return nil // Ignore the sync request
}
