package registry

import (
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/MoeForge/moego/json"
)

type earlyCodexModel struct {
	Inherit string         `json:"inherit"`
	Model   map[string]any `json:"model"`
}

func (u *catalogUpdater) publishCatalog(data []byte) ([]string, error) {
	if u.earlyFile == "" || u.publishEarly == nil {
		return u.publish(data)
	}
	raw, err := os.ReadFile(u.earlyFile)
	if err != nil {
		return nil, fmt.Errorf("read early Codex models: %w", err)
	}
	additions, err := parseEarlyCodex(raw)
	if err != nil {
		return nil, err
	}
	if len(additions) == 0 {
		return u.publish(data)
	}
	return u.publishEarly(data, additions)
}

func parseEarlyCodex(raw []byte) ([]earlyCodexModel, error) {
	var additions []earlyCodexModel
	if err := json.Unmarshal(raw, &additions); err != nil {
		return nil, fmt.Errorf("decode early Codex models: %w", err)
	}
	seen := make(map[string]bool)
	for i, entry := range additions {
		model := entry.Model
		id, err := requiredCodexClientModelString(model, "slug")
		if err != nil || id != model["slug"] || seen[id] || strings.TrimSpace(entry.Inherit) == "" || entry.Inherit == id {
			return nil, fmt.Errorf("invalid or duplicate early Codex entry %d", i)
		}
		seen[id] = true
		if _, exists := model["base_instructions"]; !exists {
			messages, _ := model["model_messages"].(map[string]any)
			model["base_instructions"] = messages["instructions_template"]
		}
		if err := validateCodexClientModel(model); err != nil {
			return nil, fmt.Errorf("early Codex model %s: %w", id, err)
		}
	}
	return additions, nil
}

func addEarlyRoutes(catalog *staticModelsJSON, additions []earlyCodexModel) error {
	paid := map[string]*[]*ModelInfo{"team": &catalog.CodexTeam, "plus": &catalog.CodexPlus, "pro": &catalog.CodexPro}
	for _, entry := range additions {
		id := entry.Model["slug"].(string)
		// Once upstream lists the model, its plan eligibility is authoritative.
		if findStaticModel(catalog.CodexFree, id) != nil || findStaticModel(catalog.CodexTeam, id) != nil ||
			findStaticModel(catalog.CodexPlus, id) != nil || findStaticModel(catalog.CodexPro, id) != nil {
			continue
		}
		added := false
		plans, restricted := entry.Model["available_in_plans"].([]any)
		for name, plan := range paid {
			if restricted && !slices.Contains(plans, any(name)) {
				continue
			}
			route := cloneModelInfo(findStaticModel(*plan, entry.Inherit))
			if route == nil {
				continue
			}
			route.ID = id
			route.Version = id
			route.Created = 0
			route.DisplayName = entry.Model["display_name"].(string)
			route.Description = entry.Model["description"].(string)
			route.ContextLength = int(entry.Model["context_window"].(float64))
			*plan = append(*plan, route)
			added = true
		}
		if !added {
			return fmt.Errorf("no eligible paid Codex route for %s from %s", id, entry.Inherit)
		}
	}
	return nil
}

func publishEarlyCodexCatalog(data []byte, additions []earlyCodexModel) ([]string, error) {
	var payload codexClientModelsPayload
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, err
	}
	for _, entry := range additions {
		if !slices.ContainsFunc(payload.Models, func(model map[string]any) bool { return model["slug"] == entry.Model["slug"] }) {
			payload.Models = append(payload.Models, entry.Model)
		}
	}
	merged, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	_, err = loadCodexClientModelsFromBytes(merged, "early Codex catalog")
	return nil, err
}
