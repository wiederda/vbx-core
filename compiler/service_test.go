package compiler

import (
	"strings"
	"testing"

	"vbx-core/ast"
	"vbx-core/parser"
)

func parseServiceProgram(t *testing.T, src string) []ast.Stmt {
	t.Helper()
	stmts, err := parser.ParseSource(src, parser.Options{File: "test.vb"})
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	return stmts
}

func TestValidateServiceTimers(t *testing.T) {
	cases := []struct {
		name     string
		src      string
		wantErr  bool
		contains string
	}{
		{
			name: "ein Timer mit Start und Stop",
			src: `
Sub OnStart()
    timer.Start("convert", 30000)
End Sub
Sub OnStop()
    timer.Stop("convert")
End Sub
`,
		},
		{
			name: "mehrere unterschiedliche Timer",
			src: `
Sub OnStart()
    timer.Start("convert", 30000)
    timer.Start("cleanup", 60000)
End Sub
Sub OnStop()
    timer.Stop("convert")
    timer.Stop("cleanup")
End Sub
`,
		},
		{
			name: "Start und Stop in verschachtelten Blöcken",
			src: `
Sub OnStart()
    If True Then
        timer.Start("convert", 30000)
    End If
End Sub
Sub OnStop()
    If True Then
        timer.Stop("convert")
    End If
End Sub
`,
		},
		{
			name: "doppelter Name mit identischer Schreibweise",
			src: `
Sub OnStart()
    timer.Start("convert", 30000)
    timer.Start("convert", 30000)
End Sub
Sub OnStop()
    timer.Stop("convert")
End Sub
`,
			wantErr:  true,
			contains: "mehrfach gestartet",
		},
		{
			name: "doppelter Name mit anderer Groß- und Kleinschreibung",
			src: `
Sub OnStart()
    timer.Start("Convert", 30000)
    timer.Start("convert", 30000)
End Sub
Sub OnStop()
    timer.Stop("convert")
End Sub
`,
			wantErr:  true,
			contains: "mehrfach gestartet",
		},
		{
			name: "fehlender Stop-Aufruf",
			src: `
Sub OnStart()
    timer.Start("convert", 30000)
End Sub
Sub OnStop()
End Sub
`,
			wantErr:  true,
			contains: "nicht gestoppt",
		},
		{
			name: "Stop-Aufruf ohne entsprechenden Start",
			src: `
Sub OnStart()
End Sub
Sub OnStop()
    timer.Stop("convert")
End Sub
`,
			wantErr:  true,
			contains: "nicht gestartet",
		},
		{
			name: "StopAll in OnStop bereinigt alle Timer",
			src: `
Sub OnStart()
    timer.Start("convert", 30000)
    timer.Start("cleanup", 60000)
End Sub
Sub OnStop()
    timer.StopAll()
End Sub
`,
		},
		{
			name: "StopAll erlaubt keinen Stop eines unbekannten Timers",
			src: `
Sub OnStart()
    timer.Start("convert", 30000)
End Sub
Sub OnStop()
    timer.Stop("unbekannt")
    timer.StopAll()
End Sub
`,
			wantErr:  true,
			contains: "nicht gestartet",
		},
		{
			name: "dynamischer Startname wird abgelehnt",
			src: `
Dim name = "convert"
Sub OnStart()
    timer.Start(name, 30000)
End Sub
Sub OnStop()
    timer.StopAll()
End Sub
`,
			wantErr:  true,
			contains: "Zeichenketten-Literal",
		},
		{
			name: "dynamischer Stopname wird abgelehnt",
			src: `
Dim name = "convert"
Sub OnStart()
    timer.Start("convert", 30000)
End Sub
Sub OnStop()
    timer.Stop(name)
End Sub
`,
			wantErr:  true,
			contains: "Zeichenketten-Literal",
		},
		{
			name: "täglicher Timer mit gültiger Uhrzeit",
			src: `
Sub OnStart()
    timer.StartDaily("daily", "06:00")
End Sub
Sub OnStop()
    timer.Stop("daily")
End Sub
`,
		},
		{
			name: "täglicher Timer ohne Stop wird abgelehnt",
			src: `
Sub OnStart()
    timer.StartDaily("daily", "06:00")
End Sub
Sub OnStop()
End Sub
`,
			wantErr:  true,
			contains: "nicht gestoppt",
		},
		{
			name: "ungültige Uhrzeit wird abgelehnt",
			src: `
Sub OnStart()
    timer.StartDaily("daily", "25:00")
End Sub
Sub OnStop()
    timer.StopAll()
End Sub
`,
			wantErr:  true,
			contains: "außerhalb des gültigen Bereichs",
		},
		{
			name: "dynamische Uhrzeit wird abgelehnt",
			src: `
Dim zeit = "06:00"
Sub OnStart()
    timer.StartDaily("daily", zeit)
End Sub
Sub OnStop()
    timer.StopAll()
End Sub
`,
			wantErr:  true,
			contains: "Zeichenketten-Literal",
		},
		{
			name: "gleicher Name für Intervall- und täglichen Timer wird abgelehnt",
			src: `
Sub OnStart()
    timer.Start("tick", 1000)
    timer.StartDaily("tick", "06:00")
End Sub
Sub OnStop()
    timer.StopAll()
End Sub
`,
			wantErr:  true,
			contains: "mehrfach gestartet",
		},
		{
			name: "einmaliger Timer mit StartOnce und Stop",
			src: `
Sub OnStart()
    timer.StartOnce("einmalig", 600000)
End Sub
Sub OnStop()
    timer.Stop("einmalig")
End Sub
`,
		},
		{
			name: "wöchentlicher Timer mit Wochentagsname",
			src: `
Sub OnStart()
    timer.StartWeekly("woche", "Montag", "08:00")
End Sub
Sub OnStop()
    timer.Stop("woche")
End Sub
`,
		},
		{
			name: "wöchentlicher Timer mit Wochentagsnummer",
			src: `
Sub OnStart()
    timer.StartWeekly("woche", 1, "08:00")
End Sub
Sub OnStop()
    timer.Stop("woche")
End Sub
`,
		},
		{
			name: "ungültiger Wochentag wird abgelehnt",
			src: `
Sub OnStart()
    timer.StartWeekly("woche", 8, "08:00")
End Sub
Sub OnStop()
    timer.StopAll()
End Sub
`,
			wantErr:  true,
			contains: "Wochentag",
		},
		{
			name: "ungültige Uhrzeit beim wöchentlichen Timer wird abgelehnt",
			src: `
Sub OnStart()
    timer.StartWeekly("woche", "Montag", "25:00")
End Sub
Sub OnStop()
    timer.StopAll()
End Sub
`,
			wantErr:  true,
			contains: "außerhalb des gültigen Bereichs",
		},
		{
			name: "dynamischer Wochentag wird abgelehnt",
			src: `
Dim tag = 1
Sub OnStart()
    timer.StartWeekly("woche", tag, "08:00")
End Sub
Sub OnStop()
    timer.StopAll()
End Sub
`,
			wantErr:  true,
			contains: "Literal",
		},
		{
			name: "monatlicher Timer mit Monatstag",
			src: `
Sub OnStart()
    timer.StartMonthly("monat", 1, "06:00")
End Sub
Sub OnStop()
    timer.Stop("monat")
End Sub
`,
		},
		{
			name: "ungültiger Monatstag wird abgelehnt",
			src: `
Sub OnStart()
    timer.StartMonthly("monat", 32, "06:00")
End Sub
Sub OnStop()
    timer.StopAll()
End Sub
`,
			wantErr:  true,
			contains: "Monatstag",
		},
		{
			name: "dynamischer Monatstag wird abgelehnt",
			src: `
Dim tag = 1
Sub OnStart()
    timer.StartMonthly("monat", tag, "06:00")
End Sub
Sub OnStop()
    timer.StopAll()
End Sub
`,
			wantErr:  true,
			contains: "Literal",
		},
		{
			name: "monatlicher Wochentags-Timer mit erstem Sonntag",
			src: `
Sub OnStart()
    timer.StartMonthlyWeekday("rechnung", 1, "Sunday", "08:00")
End Sub
Sub OnStop()
    timer.Stop("rechnung")
End Sub
`,
		},
		{
			name: "monatlicher Wochentags-Timer mit letztem Freitag",
			src: `
Sub OnStart()
    timer.StartMonthlyWeekday("aufraeumen", -1, "Friday", "22:00")
End Sub
Sub OnStop()
    timer.Stop("aufraeumen")
End Sub
`,
		},
		{
			name: "ungültige Nummer beim monatlichen Wochentags-Timer wird abgelehnt",
			src: `
Sub OnStart()
    timer.StartMonthlyWeekday("rechnung", 0, "Sunday", "08:00")
End Sub
Sub OnStop()
    timer.StopAll()
End Sub
`,
			wantErr:  true,
			contains: "Nummer des Wochentags im Monat",
		},
		{
			name: "ungültiger Wochentag beim monatlichen Wochentags-Timer wird abgelehnt",
			src: `
Sub OnStart()
    timer.StartMonthlyWeekday("rechnung", 1, "Funday", "08:00")
End Sub
Sub OnStop()
    timer.StopAll()
End Sub
`,
			wantErr:  true,
			contains: "Wochentag",
		},
		{
			name: "ungültige Uhrzeit beim monatlichen Wochentags-Timer wird abgelehnt",
			src: `
Sub OnStart()
    timer.StartMonthlyWeekday("rechnung", 1, "Sunday", "25:00")
End Sub
Sub OnStop()
    timer.StopAll()
End Sub
`,
			wantErr:  true,
			contains: "außerhalb des gültigen Bereichs",
		},
		{
			name: "dynamische Nummer beim monatlichen Wochentags-Timer wird abgelehnt",
			src: `
Dim nummer = 1
Sub OnStart()
    timer.StartMonthlyWeekday("rechnung", nummer, "Sunday", "08:00")
End Sub
Sub OnStop()
    timer.StopAll()
End Sub
`,
			wantErr:  true,
			contains: "Literal",
		},
		{
			name: "gleicher Name für einmaligen und wöchentlichen Timer wird abgelehnt",
			src: `
Sub OnStart()
    timer.StartOnce("tick", 1000)
    timer.StartWeekly("tick", "Montag", "08:00")
End Sub
Sub OnStop()
    timer.StopAll()
End Sub
`,
			wantErr:  true,
			contains: "mehrfach gestartet",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateServiceTimers(parseServiceProgram(t, tc.src))
			if tc.wantErr {
				if err == nil {
					t.Fatal("Fehler erwartet")
				}
				if tc.contains != "" && !strings.Contains(err.Error(), tc.contains) {
					t.Fatalf("Fehlermeldung %q enthält %q nicht", err, tc.contains)
				}
				if !strings.Contains(err.Error(), "test.vb: Zeile ") {
					t.Fatalf("Fehlermeldung ohne Quelldatei und Zeile: %q", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unerwarteter Fehler: %v", err)
			}
		})
	}
}

func TestValidateServiceTimersCaseInsensitiveStop(t *testing.T) {
	src := `
Sub OnStart()
    timer.Start("Convert", 30000)
End Sub
Sub OnStop()
    timer.Stop("convert")
End Sub
`
	if err := ValidateServiceTimers(parseServiceProgram(t, src)); err != nil {
		t.Fatalf("Groß-/Kleinschreibung wurde nicht ignoriert: %v", err)
	}
}
