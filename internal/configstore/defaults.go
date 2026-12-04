package configstore

import (
	_ "embed"
	"sync"

	"github.com/hglattergotz/glance-go/internal/jsonx"
)

//go:embed seed.json
var seedJSON []byte

// moduleOrder is the Node example order, with recipe after slideshow.
// Each object is the one config.example.json seeds for that module.
var moduleOrder = []string{"clock", "weather", "calendar", "slideshow", "recipe"}

var (
	seedOnce sync.Once
	seedNode *jsonx.Node
	seedErr  error
)

func seedDocument() *jsonx.Node {
	seedOnce.Do(func() {
		seedNode, seedErr = jsonx.Parse(seedJSON)
	})
	if seedErr != nil || seedNode == nil || !seedNode.IsObject() {
		return jsonx.Object()
	}
	return seedNode.Clone()
}

// fillMissingModules adds any of the five modules that are absent.
// A module that is already an object is left alone, including enabled: false.
func fillMissingModules(doc *jsonx.Node) bool {
	if doc == nil || !doc.IsObject() {
		return false
	}
	defaults := seedDocument().Get("modules")
	changed := false
	modules := doc.Get("modules")
	if modules == nil || !modules.IsObject() {
		modules = jsonx.Object()
		doc.Set("modules", modules)
		changed = true
	}
	for _, id := range moduleOrder {
		cur := modules.Get(id)
		if cur != nil && cur.IsObject() {
			continue
		}
		def := defaults.Get(id)
		if def == nil || !def.IsObject() {
			continue
		}
		modules.Set(id, def.Clone())
		changed = true
	}
	return changed
}
