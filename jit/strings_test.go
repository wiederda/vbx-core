//go:build amd64

package jit

import (
	"runtime"
	"testing"

	"vbx-core/compiler"
	"vbx-core/parser"
	"vbx-core/value"
)

// TestStringKonstantenUeberlebenProgrammClose prüft, dass String-Konstanten
// aus dem JIT Go-Heap-Strings sind: auch nach dem Freigeben des ausführbaren
// Speichers bleiben sie und davon abgeleitete Substrings gültig.
func TestStringKonstantenUeberlebenProgrammClose(t *testing.T) {
	stmts, err := parser.ParseSource(`Dim a = "konstante-zeichenkette"`, parser.Options{File: "str.vb"})
	if err != nil {
		t.Fatal(err)
	}
	chunk, err := compiler.Compile("str.vb", stmts)
	if err != nil {
		t.Fatal(err)
	}
	p := Prepare(chunk, 0)
	if p == nil {
		t.Fatal("Prepare lieferte kein Programm")
	}
	e := p.TableFor(chunk.Code)
	if len(e) == 0 || e[0] == nil {
		p.Close()
		t.Fatal("kein JIT-Einstieg an IP 0")
	}
	st := p.NewState()
	stk := make([]value.Value, 0, 4)
	e[0].RunState(st, emptyEnv{}, &stk)
	if len(stk) == 0 || stk[0].Kind != value.KindStr {
		p.Close()
		t.Fatalf("Ergebnis: %#v", stk)
	}
	const full = "konstante-zeichenkette"
	got := stk[0].Str
	sub := got[10:]
	if got != full {
		p.Close()
		t.Fatalf("String-Konstante = %q, erwartet %q", got, full)
	}

	p.Close()
	runtime.GC()
	if got != full {
		t.Fatalf("String nach Close = %q, erwartet %q", got, full)
	}
	if sub != "zeichenkette" {
		t.Fatalf("Substring nach Close = %q", sub)
	}
}
