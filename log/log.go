package log

import (
	"context"
	"fmt"
	"os"
)

type contextKey string

const JobIdKey = contextKey("jobid")

// output is an internal container for messages to be logged.
type output struct {
	std     *os.File
	message string
}

// outputCh is used to synchronize writes to standard output. Multi-line
// logging is not possible if all workers print logs at the same time.
var outputCh = make(chan output, 10000)

var global *Logger

// Init inits global logger.
func Init(level string, json bool) {
	global = New(level, json)
}

// Trace prints message in trace mode.
func Trace(ctx context.Context, msg Message) {
	global.printf(ctx, LevelTrace, msg, os.Stdout)
}

// Debug prints message in debug mode.
func Debug(ctx context.Context, msg Message) {
	global.printf(ctx, LevelDebug, msg, os.Stdout)
}

// Info prints message in info mode.
func Info(ctx context.Context, msg Message) {
	global.printf(ctx, LevelInfo, msg, os.Stdout)
}

// Stat prints stat message regardless of the log level with info print formatting.
// It uses printfHelper instead of printf to ignore the log level condition.
func Stat(ctx context.Context, msg Message) {
	global.printfHelper(ctx, LevelInfo, msg, os.Stdout)
}

// Error prints message in error mode.
func Error(ctx context.Context, msg Message) {
	global.printf(ctx, LevelError, msg, os.Stderr)
}

// Close closes logger and its channel.
func Close() {
	if global != nil {
		close(outputCh)
		<-global.donech
	}
}

// Logger is a structure for logging messages.
type Logger struct {
	donech chan struct{}
	json   bool
	level  LogLevel
}

// New creates new logger.
func New(level string, json bool) *Logger {
	logLevel := LevelFromString(level)
	logger := &Logger{
		donech: make(chan struct{}),
		json:   json,
		level:  logLevel,
	}
	go logger.out()
	return logger
}

// printf prints message according to the given level, message and std mode.
func (l *Logger) printf(ctx context.Context, level LogLevel, message Message, std *os.File) {
	if level < l.level {
		return
	}
	l.printfHelper(ctx, level, message, std)
}

func (l *Logger) printfHelper(ctx context.Context, level LogLevel, message Message, std *os.File) {
	var finalMsg string
	if l.json {
		finalMsg = message.JSON()
	} else {
		finalMsg = fmt.Sprintf("%v%v", level, message.String())
	}

	if ctx != nil {
		if jobID, ok := ctx.Value(JobIdKey).(int); ok {
			finalMsg = fmt.Sprintf("%d %s", jobID, finalMsg)
		}
	}

	outputCh <- output{
		message: finalMsg,
		std:     std,
	}
}

// out listens for outputCh and logs messages.
func (l *Logger) out() {
	defer close(l.donech)

	for output := range outputCh {
		_, _ = fmt.Fprintln(output.std, output.message)
	}
}

// LogLevel is the level of Logger.
type LogLevel int

const (
	LevelTrace LogLevel = iota
	LevelDebug
	LevelInfo
	LevelError
)

// String returns the string representation of logLevel.
func (l LogLevel) String() string {
	switch l {
	case LevelInfo:
		return ""
	case LevelError:
		return "ERROR "
	case LevelDebug:
		return "DEBUG "
	case LevelTrace:
		// levelTrace is used for printing aws sdk logs and
		// aws-sdk-go already adds "DEBUG" prefix to logs.
		// So do not add another prefix to log which makes it
		// look weird.
		return ""
	default:
		return "UNKNOWN "
	}
}

// LevelFromString returns logLevel for given string. It
// return `levelInfo` as a default.
func LevelFromString(s string) LogLevel {
	switch s {
	case "debug":
		return LevelDebug
	case "info":
		return LevelInfo
	case "error":
		return LevelError
	case "trace":
		return LevelTrace
	default:
		return LevelInfo
	}
}
