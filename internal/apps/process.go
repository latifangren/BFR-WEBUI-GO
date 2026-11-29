package apps

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Processes lists running processes mapped to their Android package.
//
// Source of truth is /proc (same pattern as internal/sysinfo/memory.go):
//
//	/proc/<pid>/comm    process name
//	/proc/<pid>/statm   resident pages -> RSS
//	/proc/<pid>/stat    state + utime/stime (CPU, two samples 300ms apart)
//	/proc/<pid>/status  Uid:
//
// UID -> package comes from `pm list packages -U` (one call, not per pid).
//
// Honest limitation, shown in the UI: killing a process does not stop an
// app — Android restarts its services. Force-stop (per package) is the
// real "stop" and lives in manage.go.
func Processes() ([]ProcessInfo, error) {
	uidToPkg := map[int]string{}
	if out, err := runSu(procTimeout, "pm", "list", "packages", "-U"); err == nil {
		uidToPkg = parsePackageUIDs(string(out))
	}

	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil, err
	}
	first := map[int]procStat{}
	var pids []int
	for _, e := range entries {
		pid, err := strconv.Atoi(e.Name())
		if err != nil || pid <= 0 || !e.IsDir() {
			continue
		}
		if s, ok := readProcStat(pid); ok {
			first[pid] = s
			pids = append(pids, pid)
		}
	}
	// Second CPU sample after a short interval; total CPU time comes from
	// /proc/stat so the percentage is relative to all cores.
	total1 := readTotalCPUTime()
	time.Sleep(300 * time.Millisecond)
	total2 := readTotalCPUTime()

	procs := make([]ProcessInfo, 0, len(pids))
	for _, pid := range pids {
		s2, ok := readProcStat(pid)
		if !ok {
			continue
		}
		s1 := first[pid]
		name := readProcComm(pid)
		uid := readProcUID(pid)
		rss := readProcRSS(pid)
		state := readProcState(pid)
		cpu := 0.0
		if total2 > total1 {
			delta := float64((s2.utime + s2.stime) - (s1.utime + s1.stime))
			cpu = delta / float64(total2-total1) * 100
			if cpu < 0 {
				cpu = 0
			}
		}
		procs = append(procs, ProcessInfo{
			PID:         pid,
			PackageName: uidToPkg[uid],
			Name:        name,
			UID:         uid,
			RSSBytes:    rss,
			CPUPercent:  cpu,
			State:       state,
		})
	}
	sort.Slice(procs, func(i, j int) bool {
		if procs[i].RSSBytes != procs[j].RSSBytes {
			return procs[i].RSSBytes > procs[j].RSSBytes
		}
		return procs[i].PID < procs[j].PID
	})
	if len(procs) > 200 {
		procs = procs[:200]
	}
	return procs, nil
}

func readProcComm(pid int) string {
	b, err := os.ReadFile(fmt.Sprintf("/proc/%d/comm", pid))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func readProcRSS(pid int) int64 {
	b, err := os.ReadFile(fmt.Sprintf("/proc/%d/statm", pid))
	if err != nil {
		return 0
	}
	fields := strings.Fields(string(b))
	if len(fields) < 2 {
		return 0
	}
	pages, err := strconv.ParseInt(fields[1], 10, 64)
	if err != nil {
		return 0
	}
	return pages * int64(os.Getpagesize())
}

func readProcUID(pid int) int {
	b, err := os.ReadFile(fmt.Sprintf("/proc/%d/status", pid))
	if err != nil {
		return -1
	}
	for _, line := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(line, "Uid:") {
			fields := strings.Fields(strings.TrimPrefix(line, "Uid:"))
			if len(fields) > 0 {
				if uid, err := strconv.Atoi(fields[0]); err == nil {
					return uid
				}
			}
		}
	}
	return -1
}

type procStat struct {
	pid   int
	utime uint64
	stime uint64
}

func readProcStat(pid int) (procStat, bool) {
	return readProcStatFields(pid)
}

func readProcStatFields(pid int) (procStat, bool) {
	b, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return procStat{}, false
	}
	s := string(b)
	closeIdx := strings.LastIndex(s, ")")
	if closeIdx < 0 {
		return procStat{}, false
	}
	fields := strings.Fields(s[closeIdx+1:])
	// fields[0]=state, fields[11]=utime, fields[12]=stime (0-based after ')').
	if len(fields) < 13 {
		return procStat{}, false
	}
	utime, err1 := strconv.ParseUint(fields[11], 10, 64)
	stime, err2 := strconv.ParseUint(fields[12], 10, 64)
	if err1 != nil || err2 != nil {
		return procStat{}, false
	}
	return procStat{pid: pid, utime: utime, stime: stime}, true
}

func readProcState(pid int) string {
	b, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return ""
	}
	s := string(b)
	closeIdx := strings.LastIndex(s, ")")
	if closeIdx < 0 {
		return ""
	}
	fields := strings.Fields(s[closeIdx+1:])
	if len(fields) == 0 {
		return ""
	}
	return fields[0]
}

func readTotalCPUTime() uint64 {
	b, err := os.ReadFile("/proc/stat")
	if err != nil {
		return 0
	}
	for _, line := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(line, "cpu ") {
			var total uint64
			for _, f := range strings.Fields(line)[1:] {
				if v, err := strconv.ParseUint(f, 10, 64); err == nil {
					total += v
				}
			}
			return total
		}
	}
	return 0
}
