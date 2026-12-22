# vbx-core

Gemeinsames Go-Kernmodul der VBX-Komponenten (`vbxc`, `vbxr`, `vbxd`, `vbxw`).

Modulpfad: `vbx-core`

## Pakete

- `token`, `lexer`, `parser`, `ast`
- `value`, `bytecode`, `compiler`, `evaluator`
- `host`, `plugin`, `stdlib`
- `jit`, `vm`
- `vbbsign`
- `vbxapp` (Container-Format für Standalone-Programme)

## Verwendung durch die Komponenten

Die Komponenten liegen im Repository `vbxc` und binden den Kern über `go.mod` ein:

```go
require vbx-core v0.0.0

replace vbx-core => ../vbx-core
```

Die Komponenten setzen in ihren Go-Imports den Modulpfad `vbx-core/...` ein, zum Beispiel:

```go
import (
    "vbx-core/bytecode"
    "vbx-core/jit"
    "vbx-core/vm"
)
```

Der VBXC-eigene Standalone-Build (`internal/standalone`, `cmd/vbxprofiles`, `cmd/vbxapp`) bleibt im Repository `vbxc` und nutzt den Kern ebenfalls über `vbx-core`.

## Bauen und Testen

```bash
go build ./...
go vet ./...
go test ./...
```

Bekannter vorbestehender Testfehler: `vm/TestJITParitaet` scheitert an `map.Create` ohne `#use map`.
