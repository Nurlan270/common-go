package logger

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestLogger(t *testing.T) {
	t.Run("it should set log file name as timestamp if not filename provided", func(t *testing.T) {
		reset()

		dir := t.TempDir()

		Init( // init logger with options
			WithDirectory(dir),
			WithEnvironment(EnvProd),
		)

		log := Get()

		fullpath := log.file.Name()

		stat, err := os.Stat(fullpath)
		require.NoErrorf(t, err, "could not stat log file %s", fullpath)

		require.Truef(t, stat.Mode().IsRegular(), "log file mode is not regular")

		//	normalize filename for comparison with time layout
		filename := strings.TrimSuffix(filepath.Base(fullpath), ".log")

		_, err = time.Parse(timeLayout, filename)
		require.NoErrorf(t, err, "could not parse log filename %s as a time", fullpath)

		err = log.Close() // close logger
		require.NoErrorf(t, err, "could not close logger")
	})

	t.Run("it should create new log file on rotate", func(t *testing.T) {
		reset()

		dir := t.TempDir()

		Init( // init logger with options
			WithDirectory(dir),
			WithFilename("test.log"),
			WithEnvironment(EnvProd),
			WithRollingEnabled(true), // enable rotation
		)

		log := Get()

		//	log level INFO used because EnvProd uses log level INFO internally
		log.Info("test message")

		err := log.ljack.Rotate()
		require.NoErrorf(t, err, "could not rotate log file")

		files, err := os.ReadDir(dir)
		require.NoErrorf(t, err, "could not read log directory")

		require.Len(t, files, 2)

		err = log.Close() // close logger
		require.NoErrorf(t, err, "could not close logger")
	})
}

func reset() {
	globalLogger = nil
	once = sync.Once{}
}
