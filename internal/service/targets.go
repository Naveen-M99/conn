package service

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
)

// fileLikeExtensions mark an argument as "meant to be a file", so a typo in a
// filename is reported as a missing file instead of being dialled as a hostname.
// TargetError marks a problem with the targets the user supplied, such as a
// missing file or an unusable hostname. The caller reports it as a usage error.
type TargetError struct{ err error }

func (e *TargetError) Error() string { return e.err.Error() }
func (e *TargetError) Unwrap() error { return e.err }

func targetErrorf(format string, args ...any) error {
	return &TargetError{err: fmt.Errorf(format, args...)}
}

// utf8BOM is the UTF-8 byte order mark some Windows editors prepend.
var utf8BOM = string([]byte{0xEF, 0xBB, 0xBF})

var fileLikeExtensions = []string{".txt", ".list", ".lst", ".csv", ".ips", ".hosts"}

// ResolveTargets turns raw positional arguments into an ordered, de-duplicated
// host list. Each argument may be an IP address, a hostname, or the path to a
// file holding one host per line (blank lines and '#' comments are skipped).
func ResolveTargets(args []string) ([]string, error) {
	var hosts []string
	seen := make(map[string]struct{})

	add := func(h string) {
		if _, dup := seen[h]; dup {
			return
		}
		seen[h] = struct{}{}
		hosts = append(hosts, h)
	}

	for _, arg := range args {
		arg = strings.TrimSpace(arg)
		if arg == "" {
			continue
		}

		// 1. A literal IP address is always a host, never a path.
		if net.ParseIP(arg) != nil {
			add(arg)
			continue
		}

		// 2. An existing regular file is a host list.
		if info, err := os.Stat(filepath.Clean(arg)); err == nil && !info.IsDir() {
			fileHosts, err := readHostFile(arg)
			if err != nil {
				return nil, err
			}
			for _, h := range fileHosts {
				add(h)
			}
			continue
		}

		// 3. Anything that looks like a path was meant to be a file.
		if looksLikePath(arg) {
			return nil, targetErrorf("file not found: %s", arg)
		}

		// 4. Otherwise treat it as a hostname.
		if err := validateHostname(arg); err != nil {
			return nil, err
		}
		add(arg)
	}

	if len(hosts) == 0 {
		return nil, targetErrorf("no valid hosts found in the given targets")
	}
	return hosts, nil
}

func readHostFile(path string) ([]string, error) {
	f, err := os.Open(filepath.Clean(path))
	if err != nil {
		return nil, targetErrorf("failed to open target file %s: %w", path, err)
	}
	defer f.Close()

	var hosts []string
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	line := 0
	for scanner.Scan() {
		line++
		text := strings.TrimSpace(strings.TrimPrefix(scanner.Text(), utf8BOM))
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		// Take the first whitespace- or comma-separated field, so "10.0.0.1 web01"
		// and CSV exports both work.
		field := strings.Fields(text)[0]
		field = strings.TrimSuffix(strings.Split(field, ",")[0], ",")
		if field == "" {
			continue
		}
		if net.ParseIP(field) == nil {
			if err := validateHostname(field); err != nil {
				return nil, targetErrorf("%s line %d: %w", path, line, err)
			}
		}
		hosts = append(hosts, field)
	}
	if err := scanner.Err(); err != nil {
		return nil, targetErrorf("failed to read %s: %w", path, err)
	}
	if len(hosts) == 0 {
		return nil, targetErrorf("no hosts found in %s", path)
	}
	return hosts, nil
}

func looksLikePath(arg string) bool {
	if strings.ContainsAny(arg, `/\`) || strings.HasPrefix(arg, ".") {
		return true
	}
	lower := strings.ToLower(arg)
	for _, ext := range fileLikeExtensions {
		if strings.HasSuffix(lower, ext) {
			return true
		}
	}
	return false
}

func validateHostname(h string) error {
	if len(h) > 253 {
		return targetErrorf("invalid hostname %q: longer than 253 characters", h)
	}
	for _, r := range h {
		isAlphaNum := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')
		if !isAlphaNum && r != '.' && r != '-' && r != '_' {
			return targetErrorf("invalid target %q: not an IP address, hostname or existing file", h)
		}
	}
	if strings.Trim(h, ".-_") == "" {
		return targetErrorf("invalid target %q: not an IP address, hostname or existing file", h)
	}
	return nil
}
