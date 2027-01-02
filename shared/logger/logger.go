package log

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/fatih/color"
)

// Log severity. Loggers built from the error colour (red) log at LevelError,
// those built from the warning colour (bright red) at LevelWarn, and all others
// at LevelInfo.
type Level int32

const (
	LevelInfo Level = iota
	LevelWarn
	LevelError
)

func (l Level) String() string {
	switch l {
	case LevelWarn:
		return "warn"
	case LevelError:
		return "error"
	default:
		return "info"
	}
}

// Parse a level name ("info", "warn" or "error")
func ParseLevel(s string) (Level, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "info":
		return LevelInfo, nil
	case "warn", "warning":
		return LevelWarn, nil
	case "error":
		return LevelError, nil
	}
	return LevelInfo, fmt.Errorf("unknown log level %q (expected info, warn or error)", s)
}

// Log output formats
const (
	FormatText = "text"
	FormatJSON = "json"
)

var (
	minLevel atomic.Int32
	jsonOut  atomic.Pointer[jsonSink]
)

// Configure sets the output format and the minimum level for all loggers. It
// should be called once at daemon startup. "text" keeps the plain, coloured
// output; "json" writes one JSON object per line without ANSI codes, and also
// converts lines written through the standard library logger.
func Configure(format string, level string) error {
	lvl, err := ParseLevel(level)
	if err != nil {
		return err
	}
	switch format {
	case FormatText:
	case FormatJSON:
		if jsonOut.Load() == nil {
			sink := &jsonSink{out: log.Writer()}
			jsonOut.Store(sink)
			log.SetFlags(0)
			log.SetPrefix("")
			log.SetOutput(stdlibWriter{sink})
		}
	default:
		return fmt.Errorf("unknown log format %q (expected text or json)", format)
	}
	minLevel.Store(int32(lvl))
	return nil
}

// Logger with ANSI color output. It is safe for concurrent use, so one can be
// shared.
type ColorLogger struct {
	Color color.Attribute
	Level Level
	Task  string
	c     *color.Color
}

// Create new color logger
func NewColorLogger(colorAttr color.Attribute) ColorLogger {
	return NewTaskLogger(colorAttr, "")
}

// Create a new color logger whose JSON lines carry the given task name
func NewTaskLogger(colorAttr color.Attribute, task string) ColorLogger {
	level := LevelInfo
	switch colorAttr {
	case color.FgRed:
		level = LevelError
	case color.FgHiRed:
		level = LevelWarn
	}
	return ColorLogger{
		Color: colorAttr,
		Level: level,
		Task:  task,
		c:     color.New(colorAttr),
	}
}

// Print values
func (l *ColorLogger) Print(v ...any) {
	l.output(l.Level, false, fmt.Sprint(v...))
}

// Print values with a newline
func (l *ColorLogger) Println(v ...any) {
	l.output(l.Level, true, fmt.Sprint(v...))
}

// Print a formatted string
func (l *ColorLogger) Printf(format string, v ...any) {
	l.output(l.Level, false, fmt.Sprintf(format, v...))
}

// Print a formatted string with a newline
func (l *ColorLogger) Printlnf(format string, v ...any) {
	l.output(l.Level, true, fmt.Sprintf(format, v...))
}

// Print a formatted string with a newline at warn level, in this logger's color
func (l *ColorLogger) Warnlnf(format string, v ...any) {
	l.output(max(l.Level, LevelWarn), true, fmt.Sprintf(format, v...))
}

// Print a formatted string with a newline at error level, in this logger's color
func (l *ColorLogger) Errorlnf(format string, v ...any) {
	l.output(LevelError, true, fmt.Sprintf(format, v...))
}

func (l *ColorLogger) output(level Level, newline bool, msg string) {
	if level < Level(minLevel.Load()) {
		return
	}
	if sink := jsonOut.Load(); sink != nil {
		sink.write(level, l.Task, msg)
		return
	}
	if newline {
		log.Println(l.c.Sprint(msg))
	} else {
		log.Print(l.c.Sprint(msg))
	}
}

var ansiCodes = regexp.MustCompile("\x1b\\[[0-9;]*m")

type jsonSink struct {
	mu  sync.Mutex
	out io.Writer
}

func (s *jsonSink) write(level Level, task, msg string) {
	msg = strings.TrimSpace(ansiCodes.ReplaceAllString(msg, ""))
	if msg == "" {
		return
	}
	line, err := json.Marshal(struct {
		Time  string `json:"time"`
		Level string `json:"level"`
		Task  string `json:"task,omitempty"`
		Msg   string `json:"msg"`
	}{time.Now().UTC().Format(time.RFC3339Nano), level.String(), task, msg})
	if err != nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	_, _ = s.out.Write(append(line, '\n'))
}

// Turns lines from the standard library logger into info-level JSON lines
type stdlibWriter struct{ sink *jsonSink }

func (w stdlibWriter) Write(p []byte) (int, error) {
	if LevelInfo >= Level(minLevel.Load()) {
		w.sink.write(LevelInfo, "", string(p))
	}
	return len(p), nil
}
