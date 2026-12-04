package repository

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/Naveen-M99/conn/internal/models"
)

// OutputRepository persists scan results.
type OutputRepository interface {
	Write(result models.ScanResult) error
	Close() error
}

// StatusFileNames maps each status to the file it is written to.
var StatusFileNames = map[models.ScanStatus]string{
	models.StatusSuccess:          "success_ips.txt",
	models.StatusTimeout:          "timeout_ips.txt",
	models.StatusRejected:         "rejected_ips.txt",
	models.StatusPermissionDenied: "permission_denied_ips.txt",
	models.StatusUnknown:          "unknown_ips.txt",
}

// NoopWriter discards results. It is used when no output directory is given,
// so a scan writes nothing to disk.
type NoopWriter struct{}

func (NoopWriter) Write(models.ScanResult) error { return nil }
func (NoopWriter) Close() error                  { return nil }

// FileWriter writes one file per status into a directory. Files that receive no
// results are deleted on Close, so a run never leaves empty or stale files.
type FileWriter struct {
	mu       sync.Mutex
	dir      string
	withPort bool
	files    map[models.ScanStatus]*os.File
	writers  map[models.ScanStatus]*bufio.Writer
	counts   map[models.ScanStatus]int
}

// NewFileWriter creates (and truncates) the status files inside dir, creating
// dir if needed. withPort appends ":port" to each line, which is what you want
// when a run covers more than one port.
func NewFileWriter(dir string, withPort bool) (*FileWriter, error) {
	cleanDir := filepath.Clean(dir)
	if err := os.MkdirAll(cleanDir, 0o755); err != nil {
		return nil, fmt.Errorf("failed to create output directory %s: %w", cleanDir, err)
	}

	fw := &FileWriter{
		dir:      cleanDir,
		withPort: withPort,
		files:    make(map[models.ScanStatus]*os.File, len(StatusFileNames)),
		writers:  make(map[models.ScanStatus]*bufio.Writer, len(StatusFileNames)),
		counts:   make(map[models.ScanStatus]int, len(StatusFileNames)),
	}

	for status, name := range StatusFileNames {
		path := filepath.Join(cleanDir, name)
		f, err := os.Create(path)
		if err != nil {
			for _, opened := range fw.files {
				_ = opened.Close()
			}
			return nil, fmt.Errorf("failed to create %s: %w", path, err)
		}
		fw.files[status] = f
		fw.writers[status] = bufio.NewWriterSize(f, 32*1024)
	}

	return fw, nil
}

// Dir returns the directory results are written to.
func (fw *FileWriter) Dir() string { return fw.dir }

func (fw *FileWriter) Write(result models.ScanResult) error {
	fw.mu.Lock()
	defer fw.mu.Unlock()

	writer, ok := fw.writers[result.Status]
	if !ok {
		return fmt.Errorf("unknown status: %s", result.Status)
	}

	if _, err := writer.WriteString(result.Target.Label(fw.withPort) + "\n"); err != nil {
		return err
	}
	fw.counts[result.Status]++
	return nil
}

// Close flushes every buffer, closes the files and removes those that stayed
// empty.
func (fw *FileWriter) Close() error {
	fw.mu.Lock()
	defer fw.mu.Unlock()

	var firstErr error
	keep := func(err error) {
		if err != nil && firstErr == nil {
			firstErr = err
		}
	}

	for status, writer := range fw.writers {
		keep(writer.Flush())
		keep(fw.files[status].Close())
		if fw.counts[status] == 0 {
			_ = os.Remove(filepath.Join(fw.dir, StatusFileNames[status]))
		}
	}
	return firstErr
}

// WrittenFiles returns the files that actually received results.
func (fw *FileWriter) WrittenFiles() []string {
	fw.mu.Lock()
	defer fw.mu.Unlock()

	var written []string
	for _, status := range models.AllStatuses {
		if fw.counts[status] > 0 {
			written = append(written, filepath.Join(fw.dir, StatusFileNames[status]))
		}
	}
	return written
}
