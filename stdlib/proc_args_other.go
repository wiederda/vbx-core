//go:build !windows && (!vbx_trim || vbxns_proc)

package stdlib

import "github.com/shirou/gopsutil/v3/process"

// processArgs liefert die bereits korrekt zerlegten Kommandozeilenargumente
// (unter Linux aus der NUL-getrennten /proc/<pid>/cmdline).
func processArgs(p *process.Process) ([]string, error) {
	return p.CmdlineSlice()
}
