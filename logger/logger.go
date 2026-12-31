package logger

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

type Logger struct {
	*zap.Logger
	ljack *lumberjack.Logger
	file  *os.File
	mu    sync.RWMutex
}

var (
	globalLogger *Logger
	once         sync.Once
)

// Init initializes new logger.
func Init(opt ...Option) {
	once.Do(func() {
		opts := buildDefaultOptions()

		// apply passed options if any
		for _, o := range opt {
			o(&opts)
		}

		var (
			ljack *lumberjack.Logger
			ws    zapcore.WriteSyncer
			file  *os.File
		)

		if opts.RollingEnabled {
			ljack = &lumberjack.Logger{
				Filename:   opts.getFullFilePath(),
				MaxSize:    opts.RollingMaxSize,
				MaxAge:     opts.RollingMaxAge,
				Compress:   opts.RollingCompress,
				MaxBackups: opts.RollingMaxBackups,
			}

			//	build write syncer using lumberjack
			ws = getRollingWriteSyncer(opts.Environment, ljack)
		} else {
			ws, file = getWriteSyncer(opts.Environment, opts.Directory, opts.Filename)
		}

		encoder := getEncoder(opts.Environment)

		enabler := getLevelEnabler(opts.Environment)

		core := zapcore.NewCore(encoder, ws, enabler)

		zapLogger := zap.New(core, zap.AddCaller())

		globalLogger = &Logger{
			Logger: zapLogger,
			ljack:  ljack,
			file:   file,
		}
	})
}

// InitNoop initializes new no-op logger.
func InitNoop() {
	once.Do(func() {
		zapLogger := zap.New(zapcore.NewNopCore())

		globalLogger = &Logger{
			Logger: zapLogger,
		}
	})
}

// Get returns global logger's instance.
//
// It will panic if logger is not initialized yet.
func Get() *Logger {
	globalLogger.mu.RLock()
	defer globalLogger.mu.RUnlock()

	if globalLogger == nil || globalLogger.Logger == nil {
		panic("logger: call on nil logger instance, please call Init() or InitNoop() first")
	}

	return globalLogger
}

// SetOp sets "op" context attribute with provided value
// which should point to operation where logger was invoked from.
func (l *Logger) SetOp(v string) *zap.Logger {
	return l.With(zap.String("op", v))
}

// Close closes Logger, syncs underlying zap.Logger and closes opened log file if any.
func (l *Logger) Close() error {
	globalLogger.mu.Lock()
	defer globalLogger.mu.Unlock()

	if l == nil {
		return nil
	}

	var errs []error

	if l.Logger != nil {
		errs = append(errs, l.Sync())
		l.Logger = nil
	}

	if l.ljack != nil {
		errs = append(errs, l.ljack.Close())
		l.ljack = nil
	}

	if l.file != nil {
		errs = append(errs, l.file.Close())
		l.file = nil
	}

	return errors.Join(errs...)
}

func getEncoder(env Environment) zapcore.Encoder {
	encoderCfg := buildEncoderConfig(env)

	var encoder zapcore.Encoder

	switch env {
	case EnvDev, EnvLocal:
		encoder = zapcore.NewConsoleEncoder(encoderCfg)
	case EnvProd:
		encoder = zapcore.NewJSONEncoder(encoderCfg)
	default:
		encoder = zapcore.NewJSONEncoder(encoderCfg)
	}

	return encoder
}

func getWriteSyncer(env Environment, dir, name string) (zapcore.WriteSyncer, *os.File) {
	var (
		ws   zapcore.WriteSyncer
		file *os.File
	)

	switch env {
	case EnvDev, EnvLocal:
		ws = zapcore.AddSync(os.Stdout)
	case EnvProd:
		file = buildLogFile(dir, name)
		ws = zapcore.Lock(zapcore.AddSync(file))
	default:
		file = buildLogFile(dir, name)
		ws = zapcore.Lock(zapcore.AddSync(file))
	}

	return ws, file
}

func getRollingWriteSyncer(env Environment, ljack *lumberjack.Logger) zapcore.WriteSyncer {
	var ws zapcore.WriteSyncer

	switch env {
	case EnvDev, EnvLocal:
		ws = zapcore.AddSync(os.Stdout)
	case EnvProd:
		ws = zapcore.Lock(zapcore.AddSync(ljack))
	default:
		ws = zapcore.Lock(zapcore.AddSync(ljack))
	}

	return ws
}

func getLevelEnabler(env Environment) zapcore.LevelEnabler {
	var e zapcore.LevelEnabler

	switch env {
	case EnvDev, EnvLocal:
		e = zapcore.DebugLevel
	case EnvProd:
		e = zapcore.InfoLevel
	default:
		e = zapcore.InfoLevel
	}

	return e
}

func buildEncoderConfig(env Environment) zapcore.EncoderConfig {
	var lvlEncoder zapcore.LevelEncoder

	switch env {
	case EnvDev, EnvLocal:
		lvlEncoder = zapcore.CapitalColorLevelEncoder
	case EnvProd:
		lvlEncoder = zapcore.CapitalLevelEncoder
	default:
		lvlEncoder = zapcore.CapitalLevelEncoder
	}

	return zapcore.EncoderConfig{
		NameKey:        "logger",
		LevelKey:       "level",
		CallerKey:      "caller",
		MessageKey:     "message",
		TimeKey:        "timestamp",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeName:     zapcore.FullNameEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
		EncodeLevel:    lvlEncoder,
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeDuration: zapcore.SecondsDurationEncoder,
	}
}

func buildLogFile(dir, name string) *os.File {
	logFilePath := filepath.Join(dir, name+".log")

	if err := os.MkdirAll(filepath.Dir(logFilePath), 0755); err != nil {
		panic(fmt.Sprintf("logger: failed to create log file: %s", err))
	}

	file, err := os.OpenFile(logFilePath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		panic(fmt.Sprintf("logger: failed to open log file: %s", err))
	}

	return file
}
