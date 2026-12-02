package server_test

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

const structTagModelSource = `package PKG

import "fmt"

type Path struct {
	Post int ` + "`" + `"/post/:ID":"view | edit"` + "`" + `
}

func Log() {
	fmt.Printf("%d\n", "x")
}
`

func (h *lspHarness) waitForAnalyzedDiagnostics(uri string) []lspDiagnostic {
	h.t.Helper()
	raw := h.waitForEventAfter(0, "notification", "textDocument/publishDiagnostics", func(raw json.RawMessage) bool {
		var params publishDiagnosticsParams
		if json.Unmarshal(raw, &params) != nil || params.URI != uri {
			return false
		}
		for _, d := range params.Diagnostics {
			if strings.Contains(d.Message, "fmt.Printf format %d") {
				return true
			}
		}
		return false
	})
	var params publishDiagnosticsParams
	if err := json.Unmarshal(raw, &params); err != nil {
		h.t.Fatal(err)
	}
	return params.Diagnostics
}

func TestLSPStructTagAnalyzerDisabledForGoAndGox(t *testing.T) {
	root := filepath.Join(t.TempDir(), "main")
	writeFile(t, filepath.Join(root, "go.mod"), singleFolderGoMod)
	goFile := filepath.Join(root, "plain", "model.go")
	writeFile(t, goFile, strings.ReplaceAll(structTagModelSource, "PKG", "plain"))
	goxFile := filepath.Join(root, "pkg", "model.gox")
	writeFile(t, goxFile, strings.ReplaceAll(structTagModelSource, "PKG", "pkg"))

	folder := workspaceFolder{URI: uriForPath(root), Name: "main"}
	h := newLSPHarness(t, []workspaceFolder{folder})
	h.configuration.Store(map[string]any{"analyses": map[string]any{"unusedparams": true}})
	h.callRaw("initialize", map[string]any{
		"processId": nil,
		"rootUri":   folder.URI,
		"capabilities": map[string]any{
			"workspace": map[string]any{
				"configuration":    true,
				"workspaceFolders": true,
			},
			"textDocument": map[string]any{
				"publishDiagnostics": map[string]any{},
			},
			"window": map[string]any{},
		},
		"workspaceFolders": []workspaceFolder{folder},
	})
	h.notify("initialized", map[string]any{})

	for _, file := range []struct{ path, lang string }{{goFile, "go"}, {goxFile, "gox"}} {
		for _, d := range h.waitForAnalyzedDiagnostics(h.openFile(file.path, file.lang)) {
			if strings.Contains(d.Message, "struct field tag") {
				t.Fatalf("%s: structtag diagnostic was published: %q", file.path, d.Message)
			}
		}
	}
}
