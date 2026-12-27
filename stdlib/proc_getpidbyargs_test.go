package stdlib

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"vbx-core/value"
)

// TestHelperProcessGetPidByArgs ist kein eigenständiger Test, sondern der
// Fixture-Prozess für die Kommandozeilentests. Er wartet, bis der Test ihn
// beendet.
func TestHelperProcessGetPidByArgs(t *testing.T) {
	if os.Getenv("VBX_GETPIDBYARGS_HELPER") != "1" {
		return
	}
	time.Sleep(10 * time.Minute)
}

func startProbeProcess(t *testing.T, arg string) int32 {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(exe, "-test.run=^TestHelperProcessGetPidByArgs$", "--", arg)
	cmd.Env = append(os.Environ(), "VBX_GETPIDBYARGS_HELPER=1")
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard
	if err := cmd.Start(); err != nil {
		t.Fatalf("Fixture-Prozess starten: %v", err)
	}
	pid := int32(cmd.Process.Pid)
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
	})
	return pid
}

func waitForGetPidByArgs(t *testing.T, arg string, wantPID int32) {
	t.Helper()
	info, ok := Lookup("proc.GetPidByArgs")
	if !ok {
		t.Fatal("proc.GetPidByArgs is not registered")
	}
	deadline := time.Now().Add(10 * time.Second)
	var last value.Value
	for time.Now().Before(deadline) {
		last = info.Fn([]value.Value{value.StrVal(arg)})
		if last.Kind == value.KindNum && int32(last.Num) == wantPID {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("GetPidByArgs(%q) fand PID %d nicht (letzter Wert: %v %q)", arg, wantPID, last.Kind, last.Str)
}

func uniqueProbeArg(t *testing.T, suffix string) string {
	t.Helper()
	return fmt.Sprintf("--monitor-id=probe-%d-%s", os.Getpid(), suffix)
}

func TestGetPidByArgsFindsExactArgument(t *testing.T) {
	// Zwei Prozesse mit gleichem Programm, aber unterschiedlichen Argumenten:
	// nur der exakt passende darf gefunden werden.
	short := uniqueProbeArg(t, "prod")
	long := short + "uction"
	shortPID := startProbeProcess(t, short)
	longPID := startProbeProcess(t, long)

	waitForGetPidByArgs(t, short, shortPID)
	waitForGetPidByArgs(t, long, longPID)
}

func TestGetPidByArgsNoMatch(t *testing.T) {
	info, ok := Lookup("proc.GetPidByArgs")
	if !ok {
		t.Fatal("proc.GetPidByArgs is not registered")
	}
	arg := uniqueProbeArg(t, "missing")
	got := info.Fn([]value.Value{value.StrVal(arg)})
	if got.Kind != value.KindError || !strings.Contains(got.Str, "Kein Prozess") {
		t.Fatalf("GetPidByArgs(%q) = %v %q, erwartet Kein-Prozess-Fehler", arg, got.Kind, got.Str)
	}
}

func TestGetPidByArgsMultipleMatches(t *testing.T) {
	info, ok := Lookup("proc.GetPidByArgs")
	if !ok {
		t.Fatal("proc.GetPidByArgs is not registered")
	}
	arg := uniqueProbeArg(t, "duplicate")
	startProbeProcess(t, arg)
	startProbeProcess(t, arg)

	deadline := time.Now().Add(10 * time.Second)
	var last value.Value
	for time.Now().Before(deadline) {
		last = info.Fn([]value.Value{value.StrVal(arg)})
		if last.Kind == value.KindError && strings.Contains(last.Str, "Mehrere Prozesse") {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("GetPidByArgs(%q) meldete keine Mehrfachtreffer (letzter Wert: %v %q)", arg, last.Kind, last.Str)
}

func TestContainsStringSequence(t *testing.T) {
	tests := []struct {
		name   string
		args   []string
		target []string
		want   bool
	}{
		{name: "exact single argument", args: []string{"worker", "--monitor-id=java-prod"}, target: []string{"--monitor-id=java-prod"}, want: true},
		{name: "similar but different argument", args: []string{"worker", "--monitor-id=java-production"}, target: []string{"--monitor-id=java-prod"}, want: false},
		{name: "no substring match", args: []string{"--monitor-id=java-production"}, target: []string{"java-prod"}, want: false},
		{name: "consecutive sequence", args: []string{"worker", "--mode", "fast", "--verbose"}, target: []string{"--mode", "fast"}, want: true},
		{name: "wrong order", args: []string{"worker", "fast", "--mode"}, target: []string{"--mode", "fast"}, want: false},
		{name: "gap not allowed", args: []string{"worker", "--mode", "other", "fast"}, target: []string{"--mode", "fast"}, want: false},
		{name: "empty target", args: []string{"worker"}, target: nil, want: false},
		{name: "target longer than args", args: []string{"worker"}, target: []string{"worker", "--id"}, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := containsStringSequence(tt.args, tt.target); got != tt.want {
				t.Errorf("containsStringSequence(%q, %q) = %v, want %v", tt.args, tt.target, got, tt.want)
			}
		})
	}
}

func TestUniquePidForArgs(t *testing.T) {
	tests := []struct {
		name       string
		target     []string
		candidates []pidArgsCandidate
		wantPID    int32
		wantErr    string
	}{
		{name: "one match", target: []string{"worker", "--id", "7"}, candidates: []pidArgsCandidate{{pid: 41, args: []string{"worker", "--id", "7"}}}, wantPID: 41},
		{name: "no match", target: []string{"worker"}, candidates: []pidArgsCandidate{{pid: 41, args: []string{"other"}}}, wantErr: "Kein Prozess"},
		{name: "similar argument is not a match", target: []string{"--monitor-id=java-prod"}, candidates: []pidArgsCandidate{{pid: 41, args: []string{"java", "--monitor-id=java-production"}}}, wantErr: "Kein Prozess"},
		{name: "similar and exact argument selects exact", target: []string{"--monitor-id=java-prod"}, candidates: []pidArgsCandidate{{pid: 41, args: []string{"java", "--monitor-id=java-production"}}, {pid: 42, args: []string{"java", "--monitor-id=java-prod"}}}, wantPID: 42},
		{name: "multiple matches", target: []string{"worker"}, candidates: []pidArgsCandidate{{pid: 41, args: []string{"worker"}}, {pid: 42, args: []string{"worker"}}}, wantErr: "Mehrere Prozesse"},
		{name: "multiple consecutive args within command line", target: []string{"--mode", "fast"}, candidates: []pidArgsCandidate{{pid: 43, args: []string{"/usr/bin/worker", "worker", "--mode", "fast", "--verbose"}}}, wantPID: 43},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := uniquePidForArgs(tt.target, tt.candidates)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("uniquePidForArgs() error = %v, erwartet %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("uniquePidForArgs() = %v", err)
			}
			if got != tt.wantPID {
				t.Errorf("uniquePidForArgs() = %d, want %d", got, tt.wantPID)
			}
		})
	}
}

func TestGetPidByArgsRejectsInvalidArguments(t *testing.T) {
	info, ok := Lookup("proc.GetPidByArgs")
	if !ok {
		t.Fatal("proc.GetPidByArgs is not registered")
	}
	for _, args := range [][]value.Value{
		{},
		{value.NumVal(1)},
		{value.StrVal("ok"), value.NumVal(1)},
	} {
		if got := info.Fn(args); got.Kind != value.KindError {
			t.Errorf("GetPidByArgs(%v) kind = %v, want error", args, got.Kind)
		}
	}
}
