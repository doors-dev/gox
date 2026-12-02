package lsp

import (
	"strings"

	"github.com/bytedance/sonic/ast"
)

var jsonSettings jsonSettingsDriver

type jsonSettingsDriver struct{}

const goplsSection = "gopls"

var disabledAnalyzers = []string{
	"structtag",
}

func (r jsonSettingsDriver) newDisabledAnalyses() ast.Node {
	pairs := make([]ast.Pair, 0, len(disabledAnalyzers))
	for _, name := range disabledAnalyzers {
		pairs = append(pairs, ast.NewPair(name, ast.NewBool(false)))
	}
	return ast.NewObject(pairs)
}

func (r jsonSettingsDriver) newSettings() ast.Node {
	return ast.NewObject([]ast.Pair{ast.NewPair("analyses", r.newDisabledAnalyses())})
}

func (r jsonSettingsDriver) isAnalysesKey(key string) bool {
	return key[strings.LastIndex(key, ".")+1:] == "analyses"
}

func (r jsonSettingsDriver) disableAnalyzers(settings Json) {
	found := false
	settings.ForEach(func(path ast.Sequence, node *ast.Node) bool {
		if path.Key == nil || !r.isAnalysesKey(*path.Key) {
			return true
		}
		found = true
		if node.TypeSafe() != ast.V_OBJECT {
			return true
		}
		for _, name := range disabledAnalyzers {
			node.Set(name, ast.NewBool(false))
		}
		return true
	})
	if !found {
		settings.Set("analyses", r.newDisabledAnalyses())
	}
}

func (r jsonSettingsDriver) disableAnalyzersInInitialize(j Json) {
	options := j.Get("initializationOptions")
	if !options.Exists() || options.TypeSafe() == ast.V_NULL {
		j.Set("initializationOptions", r.newSettings())
		return
	}
	if options.TypeSafe() == ast.V_OBJECT {
		r.disableAnalyzers(options)
	}
}

func (r jsonSettingsDriver) disableAnalyzersInConfiguration(params Json, res Json) {
	items, err := params.Get("items").ArrayUseNode()
	if err != nil {
		return
	}
	for i, item := range items {
		if section, err := item.Get("section").String(); err != nil || section != goplsSection {
			continue
		}
		settings := res.Index(i)
		if !settings.Exists() {
			continue
		}
		switch settings.TypeSafe() {
		case ast.V_OBJECT:
			r.disableAnalyzers(settings)
		case ast.V_NULL:
			res.SetByIndex(i, r.newSettings())
		}
	}
}
