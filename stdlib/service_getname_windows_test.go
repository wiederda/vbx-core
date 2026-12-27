//go:build windows

package stdlib

import (
	"strings"
	"testing"

	"vbx-core/value"
)

func TestServiceNameByPrefix(t *testing.T) {
	tests := []struct {
		name    string
		names   []string
		prefix  string
		want    string
		wantErr string
	}{
		{name: "matching prefix", names: []string{"testservice_prod", "Other"}, prefix: "testservice_", want: "testservice_prod"},
		{name: "no match", names: []string{"Other"}, prefix: "testservice_", wantErr: "Kein Dienst"},
		{name: "case insensitive", names: []string{"TestService_PROD"}, prefix: "testservice_", want: "TestService_PROD"},
		{name: "multiple matches", names: []string{"testservice_prod", "testservice_dev"}, prefix: "testservice_", wantErr: "Mehrere Dienste"},
		{name: "multiple matches case insensitive", names: []string{"TestService_A", "TESTSERVICE_B"}, prefix: "testservice_", wantErr: "Mehrere Dienste"},
		{name: "full name as prefix matches both", names: []string{"testservice_prod", "testservice_production"}, prefix: "testservice_prod", wantErr: "Mehrere Dienste"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := serviceNameByPrefix(tt.names, tt.prefix)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("serviceNameByPrefix() error = %v, erwartet %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("serviceNameByPrefix() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("serviceNameByPrefix() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestServiceGetNameArgs(t *testing.T) {
	tests := []struct {
		name       string
		args       []value.Value
		wantPrefix string
		wantServer string
		wantErr    bool
	}{
		{name: "local default", args: []value.Value{value.StrVal("svc_")}, wantPrefix: "svc_"},
		{name: "optional remote server", args: []value.Value{value.StrVal("svc_"), value.StrVal("server01")}, wantPrefix: "svc_", wantServer: "server01"},
		{name: "missing prefix", wantErr: true},
		{name: "empty prefix", args: []value.Value{value.StrVal("")}, wantErr: true},
		{name: "non-string prefix", args: []value.Value{value.NumVal(1)}, wantErr: true},
		{name: "non-string server", args: []value.Value{value.StrVal("svc_"), value.NumVal(1)}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			prefix, server, err := serviceGetNameArgs(tt.args)
			if (err != nil) != tt.wantErr {
				t.Fatalf("serviceGetNameArgs() error = %v, wantErr %v", err, tt.wantErr)
			}
			if prefix != tt.wantPrefix || server != tt.wantServer {
				t.Errorf("serviceGetNameArgs() = (%q, %q), want (%q, %q)", prefix, server, tt.wantPrefix, tt.wantServer)
			}
		})
	}
}

func TestServicePidArgs(t *testing.T) {
	tests := []struct {
		name       string
		args       []value.Value
		wantName   string
		wantServer string
		wantErr    bool
	}{
		{name: "local", args: []value.Value{value.StrVal("Spooler")}, wantName: "Spooler"},
		{name: "remote", args: []value.Value{value.StrVal("Spooler"), value.StrVal("server01")}, wantName: "Spooler", wantServer: "server01"},
		{name: "missing", wantErr: true},
		{name: "empty", args: []value.Value{value.StrVal("  ")}, wantErr: true},
		{name: "non-string name", args: []value.Value{value.NumVal(1)}, wantErr: true},
		{name: "non-string server", args: []value.Value{value.StrVal("Spooler"), value.NumVal(1)}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			name, server, err := servicePidArgs(tt.args)
			if (err != nil) != tt.wantErr {
				t.Fatalf("servicePidArgs() error = %v, wantErr %v", err, tt.wantErr)
			}
			if name != tt.wantName || server != tt.wantServer {
				t.Errorf("servicePidArgs() = (%q, %q), want (%q, %q)", name, server, tt.wantName, tt.wantServer)
			}
		})
	}
}

func TestServicePidRejectsInvalidArguments(t *testing.T) {
	info, ok := Lookup("service.Pid")
	if !ok {
		t.Fatal("service.Pid is not registered")
	}
	for _, args := range [][]value.Value{
		{},
		{value.NumVal(1)},
		{value.StrVal("Spooler"), value.NumVal(1)},
	} {
		got := info.Fn(args)
		if got.Kind != value.KindStr || !strings.HasPrefix(got.Str, "error: ") {
			t.Errorf("service.Pid(%v) = %v %q, erwartet Fehlerstring", args, got.Kind, got.Str)
		}
	}
}
