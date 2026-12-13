package logger_test

import (
	"bytes"
	"encoding/json"
	"log"
	"testing"

	"myanimeapi/internal/logger"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newBufferedLogger() (*logger.Logger, *bytes.Buffer) {
	buf := &bytes.Buffer{}
	l := logger.New()
	l.SetOutput(buf)
	l.SetFlags(0)
	return l, buf
}

func parseLogEntry(t *testing.T, buf *bytes.Buffer) logger.LogEntry {
	t.Helper()
	var entry logger.LogEntry
	require.NoError(t, json.NewDecoder(buf).Decode(&entry))
	return entry
}

func TestNew_ReturnsLogger(t *testing.T) {
	l := logger.New()
	assert.NotNil(t, l)
}

func TestLogger_Debug(t *testing.T) {
	l, buf := newBufferedLogger()
	l.Debug("hello debug")
	entry := parseLogEntry(t, buf)
	assert.Equal(t, logger.LogLevelDebug, entry.Level)
	assert.Equal(t, "hello debug", entry.Message)
}

func TestLogger_Info(t *testing.T) {
	l, buf := newBufferedLogger()
	l.Info("hello info")
	entry := parseLogEntry(t, buf)
	assert.Equal(t, logger.LogLevelInfo, entry.Level)
}

func TestLogger_Warning(t *testing.T) {
	l, buf := newBufferedLogger()
	l.Warning("watch out")
	entry := parseLogEntry(t, buf)
	assert.Equal(t, logger.LogLevelWarning, entry.Level)
}

func TestLogger_Error(t *testing.T) {
	l, buf := newBufferedLogger()
	l.Error("something broke")
	entry := parseLogEntry(t, buf)
	assert.Equal(t, logger.LogLevelError, entry.Level)
}

func TestLogger_Debugf(t *testing.T) {
	l, buf := newBufferedLogger()
	l.Debugf("val=%d", 42)
	entry := parseLogEntry(t, buf)
	assert.Equal(t, "val=42", entry.Message)
}

func TestLogger_Infof(t *testing.T) {
	l, buf := newBufferedLogger()
	l.Infof("user=%s", "alice")
	entry := parseLogEntry(t, buf)
	assert.Equal(t, "user=alice", entry.Message)
}

func TestLogger_Warningf(t *testing.T) {
	l, buf := newBufferedLogger()
	l.Warningf("retries=%d", 3)
	entry := parseLogEntry(t, buf)
	assert.Equal(t, "retries=3", entry.Message)
}

func TestLogger_Errorf(t *testing.T) {
	l, buf := newBufferedLogger()
	l.Errorf("code=%d", 500)
	entry := parseLogEntry(t, buf)
	assert.Equal(t, "code=500", entry.Message)
}

func TestLogger_WithField(t *testing.T) {
	l, buf := newBufferedLogger()
	l2 := l.WithField("key", "value")
	l2.Info("with field")
	entry := parseLogEntry(t, buf)
	assert.Equal(t, "value", entry.Fields["key"])
}

func TestLogger_WithFields(t *testing.T) {
	l, buf := newBufferedLogger()
	l2 := l.WithFields(map[string]interface{}{"a": 1, "b": "two"})
	l2.Info("with fields")
	entry := parseLogEntry(t, buf)
	assert.NotNil(t, entry.Fields["a"])
	assert.Equal(t, "two", entry.Fields["b"])
}

func TestLogger_WithField_DoesNotMutateOriginal(t *testing.T) {
	l, buf := newBufferedLogger()
	_ = l.WithField("x", 1)
	l.Info("original")
	entry := parseLogEntry(t, buf)
	assert.Nil(t, entry.Fields["x"])
}

func TestLogger_TimestampPresent(t *testing.T) {
	l, buf := newBufferedLogger()
	l.Info("ts check")
	entry := parseLogEntry(t, buf)
	assert.NotEmpty(t, entry.Timestamp)
}

func TestSetDefaultLogger_And_Get(t *testing.T) {
	custom := logger.New()
	logger.SetDefaultLogger(custom)
	assert.Equal(t, custom, logger.Get())
	// restore
	logger.SetDefaultLogger(logger.New())
}

func TestPackageLevel_Debug(t *testing.T) {
	buf := &bytes.Buffer{}
	l := logger.New()
	l.SetOutput(buf)
	l.SetFlags(0)
	logger.SetDefaultLogger(l)
	logger.Debug("pkg debug")
	var entry logger.LogEntry
	require.NoError(t, json.NewDecoder(buf).Decode(&entry))
	assert.Equal(t, logger.LogLevelDebug, entry.Level)
	logger.SetDefaultLogger(logger.New())
}

func TestPackageLevel_Info(t *testing.T) {
	buf := &bytes.Buffer{}
	l := logger.New()
	l.SetOutput(buf)
	l.SetFlags(0)
	logger.SetDefaultLogger(l)
	logger.Info("pkg info")
	var entry logger.LogEntry
	require.NoError(t, json.NewDecoder(buf).Decode(&entry))
	assert.Equal(t, logger.LogLevelInfo, entry.Level)
	logger.SetDefaultLogger(logger.New())
}

func TestPackageLevel_Warning(t *testing.T) {
	buf := &bytes.Buffer{}
	l := logger.New()
	l.SetOutput(buf)
	l.SetFlags(0)
	logger.SetDefaultLogger(l)
	logger.Warning("pkg warn")
	var entry logger.LogEntry
	require.NoError(t, json.NewDecoder(buf).Decode(&entry))
	assert.Equal(t, logger.LogLevelWarning, entry.Level)
	logger.SetDefaultLogger(logger.New())
}

func TestPackageLevel_Error(t *testing.T) {
	buf := &bytes.Buffer{}
	l := logger.New()
	l.SetOutput(buf)
	l.SetFlags(0)
	logger.SetDefaultLogger(l)
	logger.Error("pkg error")
	var entry logger.LogEntry
	require.NoError(t, json.NewDecoder(buf).Decode(&entry))
	assert.Equal(t, logger.LogLevelError, entry.Level)
	logger.SetDefaultLogger(logger.New())
}

func TestPackageLevel_Debugf(t *testing.T) {
	buf := &bytes.Buffer{}
	l := logger.New()
	l.SetOutput(buf)
	l.SetFlags(0)
	logger.SetDefaultLogger(l)
	logger.Debugf("x=%d", 1)
	var entry logger.LogEntry
	require.NoError(t, json.NewDecoder(buf).Decode(&entry))
	assert.Equal(t, "x=1", entry.Message)
	logger.SetDefaultLogger(logger.New())
}

func TestPackageLevel_Infof(t *testing.T) {
	buf := &bytes.Buffer{}
	l := logger.New()
	l.SetOutput(buf)
	l.SetFlags(0)
	logger.SetDefaultLogger(l)
	logger.Infof("y=%s", "z")
	var entry logger.LogEntry
	require.NoError(t, json.NewDecoder(buf).Decode(&entry))
	assert.Equal(t, "y=z", entry.Message)
	logger.SetDefaultLogger(logger.New())
}

func TestPackageLevel_Warningf(t *testing.T) {
	buf := &bytes.Buffer{}
	l := logger.New()
	l.SetOutput(buf)
	l.SetFlags(0)
	logger.SetDefaultLogger(l)
	logger.Warningf("n=%d", 9)
	var entry logger.LogEntry
	require.NoError(t, json.NewDecoder(buf).Decode(&entry))
	assert.Equal(t, "n=9", entry.Message)
	logger.SetDefaultLogger(logger.New())
}

func TestPackageLevel_Errorf(t *testing.T) {
	buf := &bytes.Buffer{}
	l := logger.New()
	l.SetOutput(buf)
	l.SetFlags(0)
	logger.SetDefaultLogger(l)
	logger.Errorf("e=%s", "oops")
	var entry logger.LogEntry
	require.NoError(t, json.NewDecoder(buf).Decode(&entry))
	assert.Equal(t, "e=oops", entry.Message)
	logger.SetDefaultLogger(logger.New())
}

func TestPackageLevel_WithField(t *testing.T) {
	buf := &bytes.Buffer{}
	l := logger.New()
	l.SetOutput(buf)
	l.SetFlags(0)
	logger.SetDefaultLogger(l)
	derived := logger.WithField("req", "abc")
	derived.Info("field")
	var entry logger.LogEntry
	require.NoError(t, json.NewDecoder(buf).Decode(&entry))
	assert.Equal(t, "abc", entry.Fields["req"])
	logger.SetDefaultLogger(logger.New())
}

func TestPackageLevel_WithFields(t *testing.T) {
	buf := &bytes.Buffer{}
	l := logger.New()
	l.SetOutput(buf)
	l.SetFlags(0)
	logger.SetDefaultLogger(l)
	derived := logger.WithFields(map[string]interface{}{"p": "q"})
	derived.Info("fields")
	var entry logger.LogEntry
	require.NoError(t, json.NewDecoder(buf).Decode(&entry))
	assert.Equal(t, "q", entry.Fields["p"])
	logger.SetDefaultLogger(logger.New())
}

// ensure Logger embeds stdlib logger (SetOutput / SetFlags are stdlib methods)
var _ *log.Logger = logger.New().Logger
