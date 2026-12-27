//go:build windows && (!vbx_trim || vbxns_proc)

package stdlib

import (
	"github.com/shirou/gopsutil/v3/process"
	"golang.org/x/sys/windows"
)

// processArgs zerlegt die Kommandozeile eines Prozesses unter Windows mit
// derselben Regelwerk wie CommandLineToArgv. Die von gopsutil gelieferte
// CmdlineSlice würde lediglich an Leerzeichen trennen und Anführungszeichen
// ignorieren; dadurch würden Argumente mit Leerzeichen falsch verglichen.
func processArgs(p *process.Process) ([]string, error) {
	cmdline, err := p.Cmdline()
	if err != nil {
		return nil, err
	}
	if cmdline == "" {
		return nil, nil
	}
	return windows.DecomposeCommandLine(cmdline)
}
