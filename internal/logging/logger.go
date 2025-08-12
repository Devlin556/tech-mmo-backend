package logging

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"time"
)

type Level int

const (
	Debug Level = iota
	Info
	Warn
	Error
)

func (l Level) String() string {
	switch l {
	case Debug:
		return "DEBUG"
	case Info:
		return "INFO"
	case Warn:
		return "WARN"
	case Error:
		return "ERROR"
	default:
		return "INFO"
	}
}

type Format string

const (
	FormatPretty Format = "pretty"
	FormatJSON   Format = "json"
)

type Config struct {
	Level  string
	Format string
}

type Logger struct {
	min Level
	fmt Format
	lg  *log.Logger
}

func New(cfg Config) *Logger {
	lvl := parseLevel(cfg.Level)
	f := parseFormat(cfg.Format)
	return &Logger{min: lvl, fmt: f, lg: log.New(os.Stdout, "", 0)}
}

func parseLevel(s string) Level {
	switch strings.ToLower(s) {
	case "debug":
		return Debug
	case "info":
		return Info
	case "warn":
		return Warn
	case "error":
		return Error
	default:
		return Info
	}
}

func parseFormat(s string) Format {
	switch strings.ToLower(s) {
	case string(FormatPretty):
		return FormatPretty
	case string(FormatJSON):
		return FormatJSON
	default:
		return FormatPretty
	}
}

func (l *Logger) enabled(level Level) bool { return level >= l.min }

func (l *Logger) log(level Level, msg string, kv map[string]any) {
	if !l.enabled(level) {
		return
	}
	ts := time.Now().UTC()
	if l.fmt == FormatJSON {
		payload := map[string]any{"ts": ts.Format(time.RFC3339Nano), "level": level.String(), "msg": msg}
		for k, v := range kv {
			payload[k] = v
		}
		b, _ := json.Marshal(payload)
		l.lg.Println(string(b))
		return
	}
	// pretty
	prefix := fmt.Sprintf("%s %-5s", ts.Format(time.RFC3339), level.String())
	if len(kv) == 0 {
		l.lg.Println(prefix, msg)
		return
	}
	// render key-values
	parts := make([]string, 0, len(kv))
	for k, v := range kv {
		parts = append(parts, fmt.Sprintf("%s=%v", k, v))
	}
	l.lg.Println(prefix, msg, strings.Join(parts, " "))
}

func (l *Logger) Debug(msg string, kv ...any) { l.log(Debug, msg, kvToMap(kv...)) }
func (l *Logger) Info(msg string, kv ...any)  { l.log(Info, msg, kvToMap(kv...)) }
func (l *Logger) Warn(msg string, kv ...any)  { l.log(Warn, msg, kvToMap(kv...)) }
func (l *Logger) Error(msg string, kv ...any) { l.log(Error, msg, kvToMap(kv...)) }

func kvToMap(kv ...any) map[string]any {
	m := map[string]any{}
	for i := 0; i+1 < len(kv); i += 2 {
		k, _ := kv[i].(string)
		m[k] = kv[i+1]
	}
	return m
}
