package service

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/Naveen-M99/conn/internal/models"
	"github.com/Naveen-M99/conn/internal/repository"
)

// ScannerService probes targets concurrently and reports each outcome.
type ScannerService struct {
	repo    repository.OutputRepository
	printer *Printer
}

// NewScannerService wires the scanner to an output repository and a printer.
func NewScannerService(repo repository.OutputRepository, printer *Printer) *ScannerService {
	return &ScannerService{repo: repo, printer: printer}
}

// Run expands the configured targets and probes every host/port pair. It
// returns a summary even when the run is interrupted part-way.
func (s *ScannerService) Run(ctx context.Context, cfg models.ScanConfig) (*models.Summary, error) {
	hosts, err := ResolveTargets(cfg.TargetArgs)
	if err != nil {
		return nil, err
	}

	targets := make([]models.ScanTarget, 0, len(hosts)*len(cfg.Ports))
	for _, host := range hosts {
		for _, port := range cfg.Ports {
			targets = append(targets, models.ScanTarget{Host: host, Port: port})
		}
	}

	summary := models.NewSummary(len(targets))
	s.printer.Header(cfg, len(hosts), len(targets))

	started := time.Now()
	jobs := make(chan models.ScanTarget, cfg.Concurrency*2)
	results := make(chan models.ScanResult, cfg.Concurrency*2)

	var workerWg sync.WaitGroup
	for i := 0; i < cfg.Concurrency; i++ {
		workerWg.Add(1)
		go func() {
			defer workerWg.Done()
			for target := range jobs {
				if ctx.Err() != nil {
					return
				}
				results <- s.probe(ctx, target, cfg.Timeout)
			}
		}()
	}

	go func() {
		defer close(jobs)
		for _, target := range targets {
			select {
			case jobs <- target:
			case <-ctx.Done():
				return
			}
		}
	}()

	go func() {
		workerWg.Wait()
		close(results)
	}()

	for res := range results {
		summary.Add(res.Status)
		s.printer.Result(res)
		if err := s.repo.Write(res); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to record result for %s: %v\n", res.Target.Addr(), err)
		}
	}

	summary.Elapsed = time.Since(started)
	summary.Interrupted = ctx.Err() != nil
	return summary, nil
}

func (s *ScannerService) probe(ctx context.Context, target models.ScanTarget, timeout time.Duration) models.ScanResult {
	dialer := net.Dialer{Timeout: timeout}
	conn, err := dialer.DialContext(ctx, "tcp", target.Addr())
	if err == nil {
		_ = conn.Close()
		return models.ScanResult{Target: target, Status: models.StatusSuccess}
	}

	// 1. OS-level or firewall permission errors.
	if isPermissionDenied(err) {
		return models.ScanResult{Target: target, Status: models.StatusPermissionDenied, Err: err}
	}

	// 2. Timeouts (dropped packets / silent filtering).
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return models.ScanResult{Target: target, Status: models.StatusTimeout, Err: err}
	}

	// 3. Active refusals and resets.
	errStr := strings.ToLower(err.Error())
	if errors.Is(err, syscall.ECONNREFUSED) ||
		strings.Contains(errStr, "refused") ||
		strings.Contains(errStr, "reset") {
		return models.ScanResult{Target: target, Status: models.StatusRejected, Err: err}
	}

	// 4. Everything else, including DNS failures and unreachable networks.
	return models.ScanResult{Target: target, Status: models.StatusUnknown, Err: err}
}

// isPermissionDenied inspects syscall errors and message text across Linux and
// Windows.
func isPermissionDenied(err error) bool {
	if err == nil {
		return false
	}

	var syscallErr syscall.Errno
	if errors.As(err, &syscallErr) {
		if errors.Is(syscallErr, syscall.EACCES) || errors.Is(syscallErr, syscall.EPERM) {
			return true
		}
	}

	errLower := strings.ToLower(err.Error())
	return strings.Contains(errLower, "permission denied") ||
		strings.Contains(errLower, "operation not permitted") ||
		strings.Contains(errLower, "forbidden by its access permissions") || // Winsock 10013 (WSAEACCES)
		strings.Contains(errLower, "administratively prohibited") // ICMP type 3, code 10/13
}
