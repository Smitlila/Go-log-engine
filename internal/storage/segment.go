package storage

import (
	"compress/gzip"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/smitlila/logagg/internal/model"
)

const segmentExt = ".seg.gz"

// Segment is an immutable, compressed file containing a batch of log entries.
type Segment struct {
	Path      string
	StartTime time.Time
	EndTime   time.Time
}

// WriteSegment compresses and writes entries to a new segment file in dir.
func WriteSegment(dir string, entries []*model.LogEntry) (*Segment, error) {
	if len(entries) == 0 {
		return nil, fmt.Errorf("no entries to write")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}

	seg := &Segment{
		StartTime: entries[0].Timestamp,
		EndTime:   entries[len(entries)-1].Timestamp,
	}
	name := fmt.Sprintf("%d%s", seg.StartTime.UnixNano(), segmentExt)
	seg.Path = filepath.Join(dir, name)

	f, err := os.Create(seg.Path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	gz := gzip.NewWriter(f)
	enc := json.NewEncoder(gz)
	for _, e := range entries {
		if err := enc.Encode(e); err != nil {
			return nil, err
		}
	}
	if err := gz.Close(); err != nil {
		return nil, err
	}
	return seg, nil
}

// ReadSegment decompresses and returns all entries from a segment file.
func ReadSegment(path string) ([]*model.LogEntry, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	gz, err := gzip.NewReader(f)
	if err != nil {
		return nil, err
	}
	defer gz.Close()

	var entries []*model.LogEntry
	dec := json.NewDecoder(gz)
	for dec.More() {
		var e model.LogEntry
		if err := dec.Decode(&e); err != nil {
			return nil, err
		}
		entries = append(entries, &e)
	}
	return entries, nil
}

// ListSegments returns all segment paths in dir sorted by name (time-ordered).
func ListSegments(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var paths []string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), segmentExt) {
			paths = append(paths, filepath.Join(dir, e.Name()))
		}
	}
	sort.Strings(paths)
	return paths, nil
}
