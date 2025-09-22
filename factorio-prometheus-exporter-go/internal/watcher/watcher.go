package watcher

import (
	"path/filepath"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/sirupsen/logrus"
)

// FileWatcher watches for changes to the stats file
type FileWatcher struct {
	watcher  *fsnotify.Watcher
	filePath string
	onChange func()
}

// NewFileWatcher creates a new file watcher
func NewFileWatcher(filePath string, onChange func()) (*FileWatcher, error) {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	fw := &FileWatcher{
		watcher:  watcher,
		filePath: filePath,
		onChange: onChange,
	}

	// Watch the directory containing the file (more reliable than watching the file directly)
	dir := filepath.Dir(filePath)
	if err := watcher.Add(dir); err != nil {
		watcher.Close()
		return nil, err
	}

	return fw, nil
}

// Start begins watching for file changes
func (fw *FileWatcher) Start() {
	go func() {
		defer fw.watcher.Close()

		// Debounce rapid file changes
		var lastEvent time.Time
		debounceInterval := 500 * time.Millisecond

		for {
			select {
			case event, ok := <-fw.watcher.Events:
				if !ok {
					return
				}

				// Only process events for our specific file
				if event.Name != fw.filePath {
					continue
				}

				// Only process write events
				if event.Op&fsnotify.Write == fsnotify.Write {
					now := time.Now()
					if now.Sub(lastEvent) > debounceInterval {
						lastEvent = now
						logrus.WithField("file", fw.filePath).Info("Stats file updated, refreshing metrics")
						fw.onChange()
					}
				}

			case err, ok := <-fw.watcher.Errors:
				if !ok {
					return
				}
				logrus.WithError(err).Error("File watcher error")
			}
		}
	}()
}

// Stop stops the file watcher
func (fw *FileWatcher) Stop() {
	if fw.watcher != nil {
		fw.watcher.Close()
	}
}
