package storage

import (
	"log"
	"os"
	"strconv"
	"strings"
	"time"
)

// RetentionPolicy removes segment files older than TTL.
type RetentionPolicy struct {
	dataDir string
	ttl     time.Duration
}

// NewRetentionPolicy creates a policy that removes segments older than ttl.
func NewRetentionPolicy(dataDir string, ttl time.Duration) *RetentionPolicy {
	return &RetentionPolicy{dataDir: dataDir, ttl: ttl}
}

// Run blocks and enforces the retention policy on the given interval.
func (rp *RetentionPolicy) Run(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for range ticker.C {
		rp.enforce()
	}
}

func (rp *RetentionPolicy) enforce() {
	paths, err := ListSegments(rp.dataDir)
	if err != nil {
		log.Printf("retention: list segments: %v", err)
		return
	}
	cutoff := time.Now().Add(-rp.ttl)
	for _, path := range paths {
		base := strings.TrimSuffix(strings.TrimSuffix(path, ".gz"), ".seg")
		base = base[strings.LastIndex(base, "/")+1:]
		nanos, err := strconv.ParseInt(base, 10, 64)
		if err != nil {
			continue
		}
		segTime := time.Unix(0, nanos)
		if segTime.Before(cutoff) {
			if err := os.Remove(path); err != nil {
				log.Printf("retention: remove %s: %v", path, err)
			} else {
				log.Printf("retention: removed %s", path)
			}
		}
	}
}
