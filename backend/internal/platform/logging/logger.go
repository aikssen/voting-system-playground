package logging

import (
	"os"
	"strings"
	"time"

	"github.com/rs/zerolog"
)

type Logger struct {
	z zerolog.Logger
}

func (l Logger) Info(msg string, kv ...any)  { l.log(zerolog.InfoLevel, msg, kv...) }
func (l Logger) Error(msg string, kv ...any) { l.log(zerolog.ErrorLevel, msg, kv...) }
func (l Logger) Debug(msg string, kv ...any) { l.log(zerolog.DebugLevel, msg, kv...) }
func (l Logger) Warn(msg string, kv ...any)  { l.log(zerolog.WarnLevel, msg, kv...) }

func (l Logger) log(level zerolog.Level, msg string, kv ...any) {
	e := l.z.WithLevel(level)
	for i := 0; i+1 < len(kv); i += 2 {
		k, ok := kv[i].(string)
		if !ok {
			continue
		}
		e = e.Interface(k, kv[i+1])
	}
	e.Msg(msg)
}

func New(level string) Logger {
	zerolog.TimeFieldFormat = time.RFC3339Nano
	lvl, err := zerolog.ParseLevel(strings.ToLower(level))
	if err != nil || lvl == zerolog.NoLevel {
		lvl = zerolog.InfoLevel
	}
	zerolog.SetGlobalLevel(lvl)
	return Logger{z: zerolog.New(os.Stdout).With().Timestamp().Logger()}
}
