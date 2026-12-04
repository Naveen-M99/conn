package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/Naveen-M99/conn/internal/models"
	"github.com/Naveen-M99/conn/internal/repository"
	"github.com/Naveen-M99/conn/internal/service"
)

// version is overridden at build time with -ldflags "-X main.version=x.y.z".
var version = "1.1.0"

// Exit codes.
const (
	exitOK          = 0 // scan completed, every probe connected
	exitError       = 1 // runtime error
	exitUsage       = 2 // bad arguments
	exitUnreachable = 3 // scan completed, some probes did not connect
	exitInterrupted = 130
)

func main() { os.Exit(run(os.Args[1:])) }

func run(argv []string) int {
	var (
		timeoutSec  float64
		concurrency int
		outputDir   string
		quiet       bool
		noColor     bool
		showVersion bool
		showHelp    bool
	)

	fs := flag.NewFlagSet("conn", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.Float64Var(&timeoutSec, "t", 3, "")
	fs.Float64Var(&timeoutSec, "timeout", 3, "")
	fs.IntVar(&concurrency, "c", 50, "")
	fs.IntVar(&concurrency, "concurrency", 50, "")
	fs.StringVar(&outputDir, "o", "", "")
	fs.StringVar(&outputDir, "output", "", "")
	fs.BoolVar(&quiet, "q", false, "")
	fs.BoolVar(&quiet, "quiet", false, "")
	fs.BoolVar(&noColor, "no-color", false, "")
	fs.BoolVar(&showVersion, "v", false, "")
	fs.BoolVar(&showVersion, "version", false, "")
	fs.BoolVar(&showHelp, "h", false, "")
	fs.BoolVar(&showHelp, "help", false, "")

	if err := fs.Parse(reorderArgs(argv)); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n\n", err)
		usage(os.Stderr)
		return exitUsage
	}

	if showHelp {
		usage(os.Stdout)
		return exitOK
	}
	if showVersion {
		fmt.Printf("conn %s\n", version)
		return exitOK
	}

	args := fs.Args()
	if len(args) == 0 {
		usage(os.Stdout)
		return exitUsage
	}
	if len(args) < 2 {
		fmt.Fprintf(os.Stderr, "Error: missing <ports> argument.\n")
		fmt.Fprintf(os.Stderr, "Usage: conn [options] <target>... <ports>   e.g. conn %s 443\n", args[0])
		return exitUsage
	}

	portSpec := args[len(args)-1]
	ports, err := models.ParsePorts(portSpec)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		fmt.Fprintf(os.Stderr, "The last argument is the port list, e.g. 443, 22,80,443 or 1000-1010.\n")
		return exitUsage
	}

	cfg := models.ScanConfig{
		TargetArgs:  args[:len(args)-1],
		Ports:       ports,
		Timeout:     time.Duration(timeoutSec * float64(time.Second)),
		Concurrency: concurrency,
		OutputDir:   outputDir,
	}
	if err := cfg.Validate(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return exitUsage
	}

	// Graceful shutdown on Ctrl+C / SIGTERM: buffers are still flushed.
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	printer := &service.Printer{
		Out:      os.Stdout,
		Color:    colorEnabled(noColor),
		Quiet:    quiet,
		WithPort: cfg.MultiPort(),
	}

	var repo repository.OutputRepository = repository.NoopWriter{}
	var fileWriter *repository.FileWriter
	if cfg.OutputDir != "" {
		fileWriter, err = repository.NewFileWriter(cfg.OutputDir, cfg.MultiPort())
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return exitError
		}
		repo = fileWriter
	}

	scanner := service.NewScannerService(repo, printer)
	summary, scanErr := scanner.Run(ctx, cfg)

	var written []string
	if fileWriter != nil {
		written = fileWriter.WrittenFiles()
		if err := fileWriter.Close(); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to flush results to disk: %v\n", err)
		}
	}

	if scanErr != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", scanErr)
		var targetErr *service.TargetError
		if errors.As(scanErr, &targetErr) {
			return exitUsage
		}
		return exitError
	}

	printer.Summary(summary, cfg.OutputDir, written)

	switch {
	case summary.Interrupted:
		return exitInterrupted
	case summary.Failed() > 0:
		return exitUnreachable
	default:
		return exitOK
	}
}

// valueFlags are the flags that consume the next argument.
var valueFlags = map[string]bool{
	"t": true, "timeout": true,
	"c": true, "concurrency": true,
	"o": true, "output": true,
}

// reorderArgs moves flags ahead of positional arguments, so that both
// "conn -o . ips.txt 443" and "conn ips.txt 443 -o ." work. Everything after a
// literal "--" is treated as positional.
func reorderArgs(argv []string) []string {
	var flags, positional []string

	for i := 0; i < len(argv); i++ {
		arg := argv[i]

		if arg == "--" {
			positional = append(positional, argv[i+1:]...)
			break
		}

		if len(arg) > 1 && strings.HasPrefix(arg, "-") {
			flags = append(flags, arg)
			name := strings.TrimLeft(arg, "-")
			if !strings.Contains(name, "=") && valueFlags[name] && i+1 < len(argv) {
				flags = append(flags, argv[i+1])
				i++
			}
			continue
		}

		positional = append(positional, arg)
	}

	return append(flags, positional...)
}

// colorEnabled reports whether ANSI colour should be used.
func colorEnabled(noColor bool) bool {
	if noColor || os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
		return false
	}
	info, err := os.Stdout.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice == 0 {
		return false // piped or redirected
	}
	return enableVirtualTerminal()
}

func usage(w io.Writer) {
	fmt.Fprintf(w, `conn %s - concurrent TCP connectivity prober

USAGE
  conn [options] <target>... <ports>

TARGETS
  One or more targets, in any order and freely mixed:
    IP address    172.22.123.22, 2001:db8::1
    Hostname      db.corp.local
    File          ips.txt  (one host per line; blank lines and # comments skipped)

PORTS
  The last argument. A single port, a comma-separated list, a range, or a mix:
    5444            22,80,443            1000-1010            22,80,8000-8010

OPTIONS
  -t, --timeout <sec>     Connection timeout in seconds (default 3, accepts 0.5)
  -c, --concurrency <n>   Parallel workers, 1-1000 (default 50)
  -o, --output <dir>      Write result files into <dir>. Without -o nothing is
                          written to disk.
                            -o .           current directory
                            -o /home/app   that directory (created if missing)
  -q, --quiet             Print only the summary, not every probe
      --no-color          Disable coloured output
  -v, --version           Print version and exit
  -h, --help              Show this help

  Options may appear before or after the targets.

OUTPUT FILES (only with -o)
  success_ips.txt             connected
  rejected_ips.txt            actively refused or reset
  timeout_ips.txt             no answer within the timeout
  permission_denied_ips.txt   blocked by the OS or a firewall
  unknown_ips.txt             anything else, including DNS failures
  Files with no results are removed. When more than one port is scanned, lines
  are written as host:port instead of host.

EXIT CODES
  0 all probes connected      2 bad arguments        130 interrupted
  1 error                     3 some probes failed

EXAMPLES
  conn 172.22.123.22 5444                 one host, one port
  conn ips.txt 443                        host list from a file
  conn 10.0.0.5 ips.txt db.corp.local 22  mix hosts and files
  conn 10.0.0.5 22,80,443                 several ports
  conn ips.txt 8000-8010                  a port range
  conn -o . ips.txt 443                   save results in the current directory
  conn -o /home/app -q ips.txt 22,443     save to /home/app, summary only
  conn -t 5 -c 200 ips.txt 1000-1010      slower link, more workers
`, version)
}
