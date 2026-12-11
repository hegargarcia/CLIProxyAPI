package registry

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/MoeForge/moego/json"
)

func TestEarlyCodexRefresh(t *testing.T) {
	path := filepath.Join(t.TempDir(), "early.json")
	old := GetCodexClientModelsJSON()
	t.Cleanup(func() {
		if _, err := loadCodexClientModelsFromBytes(old, "restore"); err != nil {
			t.Fatal(err)
		}
	})
	var payload codexClientModelsPayload
	if err := json.Unmarshal(embeddedCodexClientModelsJSON, &payload); err != nil {
		t.Fatal(err)
	}
	model := payload.Models[0]
	model["slug"] = "next"
	model["available_in_plans"] = []string{"plus", "free"}
	model["model_messages"] = map[string]any{"instructions_template": "real template"}
	delete(model, "base_instructions")
	raw, err := json.Marshal([]earlyCodexModel{{Inherit: "previous", Model: model}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	additions, err := parseEarlyCodex(raw)
	if err != nil {
		t.Fatal(err)
	}
	base := &ModelInfo{ID: "previous", MaxCompletionTokens: 42, SupportConfigurationUpdate: true}
	catalog := staticModelsJSON{CodexPro: []*ModelInfo{base}, CodexPlus: []*ModelInfo{base}, CodexFree: []*ModelInfo{base}}
	if err := addEarlyRoutes(&catalog, additions); err != nil {
		t.Fatal(err)
	}
	route := findStaticModel(catalog.CodexPlus, "next")
	if len(catalog.CodexPro) != 1 || route == nil || route.MaxCompletionTokens != 42 || !route.SupportConfigurationUpdate || len(catalog.CodexFree) != 1 || len(catalog.CodexTeam) != 0 || base.ID != "previous" {
		t.Fatal("wrong inherited route or plan")
	}
	upstream := staticModelsJSON{CodexPro: []*ModelInfo{{ID: "next"}}, CodexPlus: []*ModelInfo{base}}
	if err := addEarlyRoutes(&upstream, additions); err != nil {
		t.Fatal(err)
	}
	if len(upstream.CodexPlus) != 1 || len(upstream.CodexPro) != 1 {
		t.Fatal("upstream plan restrictions overridden")
	}

	updater := catalogUpdater{earlyFile: path, publishEarly: publishEarlyCodexCatalog}
	refresh := func(data []byte) map[string]any {
		t.Helper()
		if _, err := updater.publishCatalog(data); err != nil {
			t.Fatal(err)
		}
		var got codexClientModelsPayload
		if err := json.Unmarshal(GetCodexClientModelsJSON(), &got); err != nil {
			t.Fatal(err)
		}
		for _, entry := range got.Models {
			if entry["slug"] == "next" {
				return entry
			}
		}
		t.Fatal("missing next")
		return nil
	}
	if refresh(embeddedCodexClientModelsJSON)["base_instructions"] != "real template" {
		t.Fatal("lost template fallback")
	}
	model["base_instructions"] = "native"
	native, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	if refresh(native)["base_instructions"] != "native" {
		t.Fatal("overrode upstream metadata")
	}
	revision := GetCodexClientModelsRevision()
	if err := os.WriteFile(path, []byte("[{}]"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := updater.publishCatalog(embeddedCodexClientModelsJSON); err == nil || revision != GetCodexClientModelsRevision() {
		t.Fatal("bad early file replaced valid catalog")
	}
}
