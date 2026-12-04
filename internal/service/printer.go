package service

import (
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"github.com/Naveen-M99/conn/internal/models"
)

// Printer renders scan progress and the final summary.
type Printer struct {
	Out      io.Writer
	Color    bool
	Quiet    bool
	WithPort bool
}

const (
	colReset  = "\033[0m"
	colGreen  = "\033[32m"
	colRed    = "\033[31m"
	colYellow = "\033[33m"
	colCyan   = "\033[36m"
	colPurple = "\033[35m"
	colDim    = "\033[2m"
	colBold   = "\033[1m"
)

func (p *Printer) paint(color, text string) string {
	if !p.Color {
		return text
	}
	return color + text + colReset
}

func (p *Printer) printf(format string, args ...any) {
	fmt.Fprintf(p.Out, format, args...)
}

// Header announces what is about to be scanned.
func (p *Printer) Header(cfg models.ScanConfig, hosts, targets int) {
	if p.Quiet {
		return
	}
	p.printf("%s scanning %d host(s) x %d port(s) = %d probes\n",
		p.paint(colBold, "conn:"), hosts, len(cfg.Ports), targets)
	p.printf("      %s\n\n", p.paint(colDim, fmt.Sprintf(
		"ports %s | timeout %s | %d workers | output %s",
		formatPorts(cfg.Ports), cfg.Timeout, cfg.Concurrency, outputLabel(cfg.OutputDir))))
}

// Result prints a single probe outcome.
func (p *Printer) Result(res models.ScanResult) {
	if p.Quiet {
		return
	}
	label := res.Target.Label(p.WithPort)
	switch res.Status {
	case models.StatusSuccess:
		p.printf("%s %s\n", p.paint(colGreen, "[OK]      "), label)
	case models.StatusRejected:
		p.printf("%s %s\n", p.paint(colRed, "[REJECTED]"), label)
	case models.StatusTimeout:
		p.printf("%s %s\n", p.paint(colYellow, "[TIMEOUT] "), label)
	case models.StatusPermissionDenied:
		p.printf("%s %s %s\n", p.paint(colCyan, "[BLOCKED] "), label, p.paint(colDim, brief(res.Err)))
	default:
		p.printf("%s %s %s\n", p.paint(colPurple, "[UNKNOWN] "), label, p.paint(colDim, brief(res.Err)))
	}
}

// Summary prints the end-of-run totals.
func (p *Printer) Summary(s *models.Summary, outputDir string, files []string) {
	p.printf("\n%s %d/%d probes in %s\n",
		p.paint(colBold, "summary:"), s.Probed, s.Total, s.Elapsed.Round(time.Millisecond))

	for _, status := range models.AllStatuses {
		count := s.Counts[status]
		if count == 0 {
			continue
		}
		p.printf("  %-18s %d\n", strings.ToLower(string(status)), count)
	}

	if s.Interrupted {
		p.printf("\n%s scan interrupted; results collected so far are kept\n", p.paint(colYellow, "warning:"))
	}

	if outputDir == "" {
		p.printf("\n%s\n", p.paint(colDim, "no files written (pass -o <dir> to save results)"))
		return
	}
	if len(files) == 0 {
		p.printf("\n%s\n", p.paint(colDim, "no results to write to "+outputDir))
		return
	}
	p.printf("\nwrote %d file(s) to %s\n", len(files), outputDir)
	for _, f := range files {
		p.printf("  %s\n", f)
	}
}

func outputLabel(dir string) string {
	if dir == "" {
		return "none (-o <dir> to save)"
	}
	return dir
}

// formatPorts renders a port list compactly, collapsing runs into ranges.
func formatPorts(ports []int) string {
	if len(ports) == 0 {
		return ""
	}
	sorted := append([]int(nil), ports...)
	sort.Ints(sorted)

	var parts []string
	start, prev := sorted[0], sorted[0]
	flush := func() {
		switch {
		case start == prev:
			parts = append(parts, fmt.Sprintf("%d", start))
		case prev == start+1:
			parts = append(parts, fmt.Sprintf("%d,%d", start, prev))
		default:
			parts = append(parts, fmt.Sprintf("%d-%d", start, prev))
		}
	}
	for _, p := range sorted[1:] {
		if p == prev+1 {
			prev = p
			continue
		}
		flush()
		start, prev = p, p
	}
	flush()

	out := strings.Join(parts, ",")
	if len(out) > 60 {
		return fmt.Sprintf("%s... (%d ports)", out[:57], len(sorted))
	}
	return out
}

// brief shortens a dial error to its most useful part.
func brief(err error) string {
	if err == nil {
		return ""
	}
	msg := err.Error()
	if idx := strings.LastIndex(msg, ": "); idx >= 0 && idx+2 < len(msg) {
		msg = msg[idx+2:]
	}
	return "(" + msg + ")"
}
