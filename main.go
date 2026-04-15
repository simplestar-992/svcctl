package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var (
	jsonOutput = flag.Bool("j", false, "JSON output")
	allProcs  = flag.Bool("a", false, "Show all processes")
)

type ProcInfo struct {
	PID    int    `json:"pid"`
	PPID   int    `json:"ppid"`
	Name  string `json:"name"`
	State string `json:"state"`
	Cmd   string `json:"cmd"`
}

func main() {
	flag.Parse()
	procs := getProcs()
	if *jsonOutput {
		data, _ := json.MarshalIndent(procs, "", "  ")
		fmt.Println(string(data))
	} else {
		fmt.Printf("%6s %6s %-20s %s\n", "PID", "PPID", "NAME", "CMD")
		fmt.Println(strings.Repeat("-", 70))
		for _, p := range procs {
			cmd := p.Cmd
			if len(cmd) > 40 {
				cmd = cmd[:40] + "..."
			}
			fmt.Printf("%6d %6d %-20s %s\n", p.PID, p.PPID, p.Name, cmd)
		}
	}
}

func getProcs() []ProcInfo {
	var procs []ProcInfo
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return procs
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !*allProcs {
			_, err := strconv.Atoi(name)
			if err != nil {
				continue
			}
		}
		proc := readProc(name)
		if proc.PID > 0 {
			procs = append(procs, proc)
		}
	}
	return procs
}

func readProc(pidStr string) ProcInfo {
	var proc ProcInfo
	fmt.Sscanf(pidStr, "%d", &proc.PID)

	data, _ := os.ReadFile("/proc/" + pidStr + "/cmdline")
	if len(data) > 0 {
		proc.Cmd = strings.ReplaceAll(string(data), "\x00", " ")
		proc.Cmd = strings.TrimSpace(proc.Cmd)
	}

	statusData, _ := os.ReadFile("/proc/" + pidStr + "/status")
	scanner := bufio.NewScanner(strings.NewReader(string(statusData)))
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "Name:") {
			proc.Name = strings.TrimSpace(strings.TrimPrefix(line, "Name:"))
		} else if strings.HasPrefix(line, "State:") {
			proc.State = strings.TrimSpace(strings.TrimPrefix(line, "State:"))
		} else if strings.HasPrefix(line, "PPid:") {
			fmt.Sscanf(strings.TrimSpace(strings.TrimPrefix(line, "PPid:")), "%d", &proc.PPID)
		}
	}
	return proc
}