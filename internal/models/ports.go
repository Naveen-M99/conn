package models

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// maxPortsPerSpec guards against a typo such as "1-65535" queueing millions of
// probes when combined with a large host list.
const maxPortsPerSpec = 10000

// ParsePorts expands a port specification into a sorted, de-duplicated list.
//
// Accepted forms, freely combined with commas:
//
//	443                single port
//	22,80,443          list
//	1000-1010          inclusive range
//	22,80,8000-8010    mix of both
func ParsePorts(spec string) ([]int, error) {
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return nil, fmt.Errorf("empty port specification")
	}

	seen := make(map[int]struct{})
	var ports []int

	for _, part := range strings.Split(spec, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			return nil, fmt.Errorf("empty entry in port specification %q", spec)
		}

		start, end, err := parsePortRange(part)
		if err != nil {
			return nil, err
		}

		for p := start; p <= end; p++ {
			if _, dup := seen[p]; dup {
				continue
			}
			seen[p] = struct{}{}
			ports = append(ports, p)
			if len(ports) > maxPortsPerSpec {
				return nil, fmt.Errorf("port specification %q expands to more than %d ports", spec, maxPortsPerSpec)
			}
		}
	}

	sort.Ints(ports)
	return ports, nil
}

func parsePortRange(part string) (int, int, error) {
	if idx := strings.Index(part, "-"); idx >= 0 {
		lo, hi := strings.TrimSpace(part[:idx]), strings.TrimSpace(part[idx+1:])
		start, err := parsePort(lo, part)
		if err != nil {
			return 0, 0, err
		}
		end, err := parsePort(hi, part)
		if err != nil {
			return 0, 0, err
		}
		if start > end {
			return 0, 0, fmt.Errorf("port range %q starts above its end", part)
		}
		return start, end, nil
	}

	p, err := parsePort(part, part)
	if err != nil {
		return 0, 0, err
	}
	return p, p, nil
}

func parsePort(value, context string) (int, error) {
	if value == "" {
		return 0, fmt.Errorf("incomplete port range %q", context)
	}
	p, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("invalid port %q", value)
	}
	if p < 1 || p > 65535 {
		return 0, fmt.Errorf("port %d is out of range (1-65535)", p)
	}
	return p, nil
}
