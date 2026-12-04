package models

import (
	"errors"
	"net"
	"strconv"
	"time"
)

// ScanStatus is the classification assigned to a single probe.
type ScanStatus string

const (
	StatusSuccess          ScanStatus = "SUCCESS"
	StatusTimeout          ScanStatus = "TIMEOUT"
	StatusRejected         ScanStatus = "REJECTED"
	StatusPermissionDenied ScanStatus = "PERMISSION_DENIED"
	StatusUnknown          ScanStatus = "UNKNOWN"
)

// AllStatuses lists every status in reporting order.
var AllStatuses = []ScanStatus{
	StatusSuccess,
	StatusRejected,
	StatusTimeout,
	StatusPermissionDenied,
	StatusUnknown,
}

// ScanTarget is one host/port pair to probe.
type ScanTarget struct {
	Host string
	Port int
}

// Addr returns the dial address, IPv6-safe (e.g. "[2001:db8::1]:443").
func (t ScanTarget) Addr() string {
	return net.JoinHostPort(t.Host, strconv.Itoa(t.Port))
}

// Label renders the target for console and file output. The port is included
// only when a scan covers more than one port, keeping single-port output files
// as plain host lists.
func (t ScanTarget) Label(withPort bool) string {
	if withPort {
		return t.Addr()
	}
	return t.Host
}

// ScanResult is the outcome of probing a single target.
type ScanResult struct {
	Target ScanTarget
	Status ScanStatus
	Err    error
}

// ScanConfig holds everything a scan run needs.
type ScanConfig struct {
	// TargetArgs are the raw positional targets: IPs, hostnames or files.
	TargetArgs []string
	// Ports is the expanded, de-duplicated, ascending port list.
	Ports []int
	// Timeout is the per-connection dial timeout.
	Timeout time.Duration
	// Concurrency is the number of parallel workers.
	Concurrency int
	// OutputDir is where result files are written. Empty means no file output.
	OutputDir string
}

// MultiPort reports whether the run covers more than one port.
func (c *ScanConfig) MultiPort() bool { return len(c.Ports) > 1 }

// Validate checks the configuration and clamps concurrency into range.
func (c *ScanConfig) Validate() error {
	if len(c.TargetArgs) == 0 {
		return errors.New("no targets given")
	}
	if len(c.Ports) == 0 {
		return errors.New("no ports given")
	}
	for _, p := range c.Ports {
		if p < 1 || p > 65535 {
			return errors.New("port " + strconv.Itoa(p) + " is out of range (1-65535)")
		}
	}
	if c.Timeout <= 0 {
		return errors.New("timeout must be greater than 0")
	}
	if c.Concurrency < 1 {
		c.Concurrency = 1
	} else if c.Concurrency > 1000 {
		c.Concurrency = 1000
	}
	return nil
}

// Summary aggregates the results of a completed (or interrupted) run.
type Summary struct {
	Counts      map[ScanStatus]int
	Total       int
	Probed      int
	Elapsed     time.Duration
	Interrupted bool
}

// NewSummary returns a Summary with every counter initialised to zero.
func NewSummary(total int) *Summary {
	counts := make(map[ScanStatus]int, len(AllStatuses))
	for _, s := range AllStatuses {
		counts[s] = 0
	}
	return &Summary{Counts: counts, Total: total}
}

// Add records one result.
func (s *Summary) Add(status ScanStatus) {
	s.Counts[status]++
	s.Probed++
}

// Failed returns the number of probes that did not connect.
func (s *Summary) Failed() int { return s.Probed - s.Counts[StatusSuccess] }
