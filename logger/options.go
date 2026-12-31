package logger

import (
	"path/filepath"
	"strings"
	"time"
)

// Option is an option applied to Logger.
type Option func(*Options)

// Options to be applied to Logger while initialization.
type Options struct {
	//	Log file's name. Default: current timestamp.
	Filename string

	//	Where to store log files. Default: logs folder
	Directory string

	//	Application's environment, this will determine which logging level to use,
	//	where to write logs, and other options depending on environment. Default: EnvLocal
	Environment Environment

	//	Determines whether to use log rolling or not. Default: false.
	RollingEnabled bool

	//  Maximum size in megabytes of the log file before it gets rotated. Default: 100 megabytes.
	RollingMaxSize int

	// Maximum number of days to retain old log files based on the
	// timestamp encoded in their filename. Default: not to remove old log files based on age.
	RollingMaxAge int

	// Maximum number of old log files to retain.
	// Default: to retain all old log files (though RollingMaxAge may still cause them to get deleted.)
	RollingMaxBackups int

	// Determines if the rotated log files should be compressed using gzip.
	// Default: not to perform compression.
	RollingCompress bool
}

// Environment defines application's environment.
type Environment string

const (
	EnvDev   Environment = "dev"
	EnvLocal Environment = "local"
	EnvProd  Environment = "prod"
)

const timeLayout = time.RFC3339 // defined here for tests

func buildDefaultOptions() Options {
	return Options{
		Filename:          time.Now().Format(timeLayout),
		Directory:         "logs",
		Environment:       EnvLocal,
		RollingEnabled:    false,
		RollingMaxSize:    100,
		RollingMaxAge:     0,
		RollingMaxBackups: 0,
		RollingCompress:   false,
	}
}

func (o Options) getFullFilePath() string {
	return filepath.Join(o.Directory, o.Filename) + ".log"
}

////////////////////////
//	Option Functions  //
////////////////////////

// WithFilename defines which filename to use on log files.
func WithFilename(name string) Option {
	return func(o *Options) {
		o.Filename = strings.TrimRight(name, ".log")
	}
}

// WithDirectory defines where to store log files.
func WithDirectory(dir string) Option {
	return func(o *Options) {
		o.Directory = dir
	}
}

// WithEnvironment defines environment.
func WithEnvironment(env Environment) Option {
	return func(o *Options) {
		o.Environment = env
	}
}

// WithRollingEnabled defines whether to enable or not rolling of log files.
func WithRollingEnabled(enabled bool) Option {
	return func(o *Options) {
		o.RollingEnabled = enabled
	}
}

// WithRollingMaxSize defines the maximum size in megabytes of the log file before it gets rotated.
func WithRollingMaxSize(size int) Option {
	return func(o *Options) {
		o.RollingMaxSize = size
	}
}

// WithRollingMaxAge defines the maximum number of days to retain old log files
// based on the timestamp encoded in their filename.
func WithRollingMaxAge(days int) Option {
	return func(o *Options) {
		o.RollingMaxAge = days
	}
}

// WithRollingMaxBackups defines the maximum number of old log files to retain.
func WithRollingMaxBackups(num int) Option {
	return func(o *Options) {
		o.RollingMaxBackups = num
	}
}

// WithRollingCompress defines if the rotated log files should be compressed using gzip.
func WithRollingCompress(compress bool) Option {
	return func(o *Options) {
		o.RollingCompress = compress
	}
}
