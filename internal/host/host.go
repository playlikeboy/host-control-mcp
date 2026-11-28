package host

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"syscall"
)

type HostInfo struct {
	Hostname     string `json:"hostname"`
	OperatingSystem string `json:"operating_system"`
	Distribution string `json:"distribution,omitempty"`
	DistributionVersion string `json:"distribution_version,omitempty"`
	Kernel       string `json:"kernel"`
	Architecture string `json:"architecture"`
	UptimeSeconds uint64 `json:"uptime_seconds"`
}

type MemoryInfo struct {
	TotalBytes     uint64  `json:"total_bytes"`
	AvailableBytes uint64  `json:"available_bytes"`
	UsedBytes      uint64  `json:"used_bytes"`
	FreeBytes      uint64  `json:"free_bytes"`
	UsedPercent    float64 `json:"used_percent"`
}

type DiskInfo struct {
	Path        string  `json:"path"`
	TotalBytes  uint64  `json:"total_bytes"`
	FreeBytes   uint64  `json:"free_bytes"`
	UsedBytes   uint64  `json:"used_bytes"`
	UsedPercent float64 `json:"used_percent"`
}

type Process struct {
	PID   int    `json:"pid"`
	PPID  int    `json:"ppid"`
	Name  string `json:"name"`
	State string `json:"state"`
}

func Info() (HostInfo, error) {
	hostname, err := os.Hostname()
	if err != nil {
		return HostInfo{}, fmt.Errorf("read hostname: %w", err)
	}
	release, _ := os.ReadFile("/etc/os-release")
	osValues := parseOSRelease(string(release))
	kernel, _ := os.ReadFile("/proc/sys/kernel/osrelease")
	uptime, err := readUptime()
	if err != nil {
		return HostInfo{}, err
	}
	return HostInfo{
		Hostname: hostname,
		OperatingSystem: runtime.GOOS,
		Distribution: osValues["NAME"],
		DistributionVersion: osValues["VERSION_ID"],
		Kernel: strings.TrimSpace(string(kernel)),
		Architecture: runtime.GOARCH,
		UptimeSeconds: uptime,
	}, nil
}

func Memory() (MemoryInfo, error) {
	values, err := parseMemInfo("/proc/meminfo")
	if err != nil {
		return MemoryInfo{}, err
	}
	total := values["MemTotal"]
	available := values["MemAvailable"]
	free := values["MemFree"]
	if total == 0 {
		return MemoryInfo{}, fmt.Errorf("MemTotal missing from /proc/meminfo")
	}
	if available == 0 {
		available = free + values["Buffers"] + values["Cached"]
	}
	if available > total {
		available = total
	}
	used := total - available
	return MemoryInfo{
		TotalBytes: total,
		AvailableBytes: available,
		UsedBytes: used,
		FreeBytes: free,
		UsedPercent: float64(used) / float64(total) * 100,
	}, nil
}

func Disk(path string) (DiskInfo, error) {
	if strings.TrimSpace(path) == "" {
		return DiskInfo{}, fmt.Errorf("path is required")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return DiskInfo{}, fmt.Errorf("resolve path: %w", err)
	}
	var stat syscall.Statfs_t
	if err := syscall.Statfs(abs, &stat); err != nil {
		return DiskInfo{}, fmt.Errorf("stat filesystem %q: %w", abs, err)
	}
	total := stat.Blocks * uint64(stat.Bsize)
	free := stat.Bavail * uint64(stat.Bsize)
	if free > total {
		free = total
	}
	used := total - free
	percent := float64(0)
	if total > 0 {
		percent = float64(used) / float64(total) * 100
	}
	return DiskInfo{Path: abs, TotalBytes: total, FreeBytes: free, UsedBytes: used, UsedPercent: percent}, nil
}

func Processes(limit int) ([]Process, error) {
	if limit < 1 {
		limit = 50
	}
	if limit > 500 {
		limit = 500
	}
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil, fmt.Errorf("read /proc: %w", err)
	}
	processes := make([]Process, 0, limit)
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		pid, err := strconv.Atoi(entry.Name())
		if err != nil || pid < 1 {
			continue
		}
		data, err := os.ReadFile(filepath.Join("/proc", entry.Name(), "stat"))
		if err != nil {
			continue
		}
		process, err := ParseProcessStat(string(data))
		if err != nil {
			continue
		}
		process.PID = pid
		processes = append(processes, process)
	}
	sort.Slice(processes, func(i, j int) bool { return processes[i].PID < processes[j].PID })
	if len(processes) > limit {
		processes = processes[:limit]
	}
	return processes, nil
}

func ParseProcessStat(line string) (Process, error) {
	open := strings.IndexByte(line, '(')
	close := strings.LastIndex(line, ")")
	if open < 0 || close <= open {
		return Process{}, fmt.Errorf("malformed process stat")
	}
	name := line[open+1 : close]
	fields := strings.Fields(line[close+1:])
	// The first field after the command name is field 3 (state); PPID is field 4.
	if len(fields) < 2 {
		return Process{}, fmt.Errorf("process stat has too few fields")
	}
	ppid, err := strconv.Atoi(fields[1])
	if err != nil {
		return Process{}, fmt.Errorf("parse process parent pid: %w", err)
	}
	return Process{Name: name, State: fields[0], PPID: ppid}, nil
}

func parseMemInfo(path string) (map[string]uint64, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open meminfo: %w", err)
	}
	defer file.Close()
	values := make(map[string]uint64)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 2 {
			continue
		}
		key := strings.TrimSuffix(fields[0], ":")
		value, err := strconv.ParseUint(fields[1], 10, 64)
		if err != nil {
			continue
		}
		// Linux reports these values in kB.
		if len(fields) >= 3 && fields[2] == "kB" {
			value *= 1024
		}
		values[key] = value
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan meminfo: %w", err)
	}
	return values, nil
}

func parseOSRelease(raw string) map[string]string {
	values := make(map[string]string)
	scanner := bufio.NewScanner(strings.NewReader(raw))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		value = strings.TrimSpace(value)
		value = strings.Trim(value, "\"'")
		values[key] = value
	}
	return values
}

func readUptime() (uint64, error) {
	data, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return 0, fmt.Errorf("read uptime: %w", err)
	}
	fields := strings.Fields(string(data))
	if len(fields) == 0 {
		return 0, fmt.Errorf("invalid /proc/uptime")
	}
	seconds, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return 0, fmt.Errorf("parse uptime: %w", err)
	}
	return uint64(seconds), nil
}
