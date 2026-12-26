package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func writeTestFile(t *testing.T, filePath, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(filePath), 0o755); err != nil {
		t.Fatalf("MkdirAll(%s): %v", filepath.Dir(filePath), err)
	}
	if err := os.WriteFile(filePath, []byte(content), 0o600); err != nil {
		t.Fatalf("WriteFile(%s): %v", filePath, err)
	}
}

func readJSONMap(t *testing.T, filePath string) map[string]any {
	t.Helper()
	data, err := os.ReadFile(filePath)
	if err != nil {
		t.Fatalf("ReadFile(%s): %v", filePath, err)
	}
	var out map[string]any
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("Unmarshal(%s): %v\n%s", filePath, err, data)
	}
	return out
}

func objectField(t *testing.T, parent map[string]any, key string) map[string]any {
	t.Helper()
	value, ok := parent[key]
	if !ok {
		t.Fatalf("missing field %q in %#v", key, parent)
	}
	obj, ok := value.(map[string]any)
	if !ok {
		t.Fatalf("field %q is %T, want object", key, value)
	}
	return obj
}

func arrayField(t *testing.T, parent map[string]any, key string) []any {
	t.Helper()
	value, ok := parent[key]
	if !ok {
		t.Fatalf("missing field %q in %#v", key, parent)
	}
	arr, ok := value.([]any)
	if !ok {
		t.Fatalf("field %q is %T, want array", key, value)
	}
	return arr
}

func TestSupportedThinkingLevels(t *testing.T) {
	// Non-reasoning models offer no thinking levels.
	if got := SupportedThinkingLevels(ModelConfig{}); got != nil {
		t.Fatalf("non-reasoning model: got %v, want nil", got)
	}

	// Reasoning model without a map: off through high (xhigh/max are opt-in).
	got := SupportedThinkingLevels(ModelConfig{Reasoning: true})
	want := []string{"off", "minimal", "low", "medium", "high"}
	if len(got) != len(want) {
		t.Fatalf("no map: got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("no map: got %v, want %v", got, want)
		}
	}

	// Explicit map: string values are offered, null hides the level.
	got = SupportedThinkingLevels(ModelConfig{
		Reasoning:     true,
		ThinkingLevelMap: map[string]any{
			"off": nil, "minimal": nil, "low": "low", "medium": "medium",
			"high": "high", "xhigh": nil, "max": nil,
		},
	})
	want = []string{"low", "medium", "high"}
	if len(got) != len(want) {
		t.Fatalf("explicit map: got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("explicit map: got %v, want %v", got, want)
		}
	}

	// xhigh/max are opt-in: only offered when explicitly mapped to a string.
	got = SupportedThinkingLevels(ModelConfig{
		Reasoning:         true,
		ThinkingLevelMap:  map[string]any{"high": "high", "max": "max"},
	})
	want = []string{"off", "minimal", "low", "medium", "high", "max"}
	if len(got) != len(want) {
		t.Fatalf("opt-in map: got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("opt-in map: got %v, want %v", got, want)
		}
	}

	// A map that hides everything leaves no levels.
	if got := SupportedThinkingLevels(ModelConfig{
		Reasoning:        true,
		ThinkingLevelMap: map[string]any{"off": nil, "minimal": nil, "low": nil, "medium": nil, "high": nil},
	}); got != nil {
		t.Fatalf("all hidden: got %v, want nil", got)
	}
}

func TestModelsCRUDAndPreserveUnknownFields(t *testing.T) {
	store := NewStore(t.TempDir())
	writeTestFile(t, store.ModelsPath(), `{
  "$schema": "https://pi.dev/schemas/models.schema.json",
  "customRoot": {"keep": true},
  "providers": {
    "acme": {
      "api": "openai-completions",
      "apiKey": "acme-key",
      "baseUrl": "https://api.acme.test/v1",
      "name": "Acme",
      "customProvider": {"keep": "yes"},
      "models": [
        {
          "id": "a-1",
          "name": "A1",
          "reasoning": true,
          "contextWindow": 128000,
          "maxTokens": 16384,
          "customModel": {"x": 1}
        }
      ]
    }
  }
}`)

	models, err := store.LoadModels()
	if err != nil {
		t.Fatalf("LoadModels: %v", err)
	}
	if models.Schema == "" || models.Providers["acme"] == nil {
		t.Fatalf("models.json was not loaded: %#v", models)
	}
	if models.Providers["acme"].Extra["customProvider"] == nil {
		t.Fatalf("provider extras were not captured")
	}

	if err := store.AddModel("acme", ModelConfig{ID: "a-2", Name: "A2", ContextWindow: 64000}); err != nil {
		t.Fatalf("AddModel existing provider: %v", err)
	}
	if err := store.AddModel("beta", ModelConfig{ID: "b-1", Name: "B1"}, ProviderConfig{
		API:     "anthropic-messages",
		BaseURL: "https://api.beta.test",
		APIKey:  "beta-key",
	}); err != nil {
		t.Fatalf("AddModel new provider: %v", err)
	}
	if err := store.AddModel("acme", ModelConfig{ID: "a-1"}, ProviderConfig{}); !errors.Is(err, ErrModelExists) {
		t.Fatalf("duplicate AddModel error = %v, want ErrModelExists", err)
	}

	if err := store.UpdateModel("acme", "a-1", ModelConfig{Name: "A1 Renamed", ContextWindow: 256000}); err != nil {
		t.Fatalf("UpdateModel: %v", err)
	}
	if err := store.PatchModel("acme", "a-1", map[string]any{"reasoning": false}); err != nil {
		t.Fatalf("PatchModel: %v", err)
	}
	if err := store.DeleteModel("acme", "a-2"); err != nil {
		t.Fatalf("DeleteModel: %v", err)
	}

	updated, found, err := store.GetModel("acme", "a-1")
	if err != nil || !found {
		t.Fatalf("GetModel: found=%v err=%v", found, err)
	}
	if updated.Name != "A1 Renamed" || updated.ContextWindow != 256000 || updated.Reasoning {
		t.Fatalf("updated model = %#v", updated)
	}

	raw := readJSONMap(t, store.ModelsPath())
	customRoot := objectField(t, raw, "customRoot")
	if customRoot["keep"] != true {
		t.Fatalf("customRoot was not preserved: %#v", customRoot)
	}
	providers := objectField(t, raw, "providers")
	acme := objectField(t, providers, "acme")
	customProvider := objectField(t, acme, "customProvider")
	if customProvider["keep"] != "yes" {
		t.Fatalf("provider unknown field was not preserved: %#v", customProvider)
	}
	if acme["apiKey"] != "acme-key" || acme["baseUrl"] != "https://api.acme.test/v1" {
		t.Fatalf("provider fields were not preserved: %#v", acme)
	}
	modelItems := arrayField(t, acme, "models")
	if len(modelItems) != 1 {
		t.Fatalf("acme model count = %d, want 1: %#v", len(modelItems), modelItems)
	}
	a1, ok := modelItems[0].(map[string]any)
	if !ok {
		t.Fatalf("model item is %T", modelItems[0])
	}
	customModel, ok := a1["customModel"].(map[string]any)
	if !ok || customModel["x"] != float64(1) {
		t.Fatalf("model unknown field was not preserved: %#v", a1)
	}
	if a1["reasoning"] != false {
		t.Fatalf("reasoning patch not applied: %#v", a1)
	}
	beta := objectField(t, providers, "beta")
	if beta["api"] != "anthropic-messages" || beta["apiKey"] != "beta-key" {
		t.Fatalf("new provider defaults were not written: %#v", beta)
	}

	list, err := store.ListModels()
	if err != nil {
		t.Fatalf("ListModels: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("ListModels len = %d, want 2: %#v", len(list), list)
	}
	var betaInfo *ModelInfo
	for i := range list {
		if list[i].Provider == "beta" && list[i].ID == "b-1" {
			betaInfo = &list[i]
		}
	}
	if betaInfo == nil || betaInfo.API != "anthropic-messages" || betaInfo.BaseURL != "https://api.beta.test" || !betaInfo.HasAPIKey {
		t.Fatalf("beta model info = %#v", betaInfo)
	}
}

func TestMCPExposurePreservesOriginalFields(t *testing.T) {
	store := NewStore(t.TempDir())
	writeTestFile(t, store.MCPPath(), `{
  "$schema": "https://pi.dev/schemas/mcp.schema.json",
  "autoEnableCodemode": false,
  "xTop": 123,
  "mcpServers": {
    "alpha": {
      "url": "https://alpha.test/mcp",
      "headers": {"X-Custom-Header": "custom-header-value"},
      "toolExposure": {"tool_a": "direct"},
      "timeout": 620,
      "requestTimeoutMs": 60000,
      "xUnknown": {"deep": [1, 2, 3]}
    },
    "beta": {
      "command": "node",
      "args": ["server.js"],
      "env": {"TOKEN": "beta-token"},
      "enabled": false
    }
  }
}`)

	cfg, err := store.LoadMCP()
	if err != nil {
		t.Fatalf("LoadMCP: %v", err)
	}
	if cfg.AutoEnableCodemode == nil || *cfg.AutoEnableCodemode {
		t.Fatalf("autoEnableCodemode not loaded: %#v", cfg.AutoEnableCodemode)
	}
	if cfg.Servers["alpha"].ToolExposure["tool_a"] != "direct" {
		t.Fatalf("toolExposure not loaded: %#v", cfg.Servers["alpha"].ToolExposure)
	}
	if cfg.Servers["beta"].Enabled == nil || *cfg.Servers["beta"].Enabled {
		t.Fatalf("enabled=false not loaded: %#v", cfg.Servers["beta"].Enabled)
	}

	if err := store.SetMCPExposure("deferred"); err != nil {
		t.Fatalf("SetMCPExposure: %v", err)
	}
	if err := store.SetMCPExposureForServer("beta", "hidden"); err != nil {
		t.Fatalf("SetMCPExposureForServer: %v", err)
	}
	if err := store.SetMCPServerEnabled("beta", true); err != nil {
		t.Fatalf("SetMCPServerEnabled: %v", err)
	}
	if err := store.SetMCPExposure("nonsense"); err == nil {
		t.Fatalf("SetMCPExposure accepted an invalid mode")
	}

	raw := readJSONMap(t, store.MCPPath())
	if raw["xTop"] != float64(123) {
		t.Fatalf("top-level unknown field missing: %#v", raw)
	}
	if raw["autoEnableCodemode"] != false {
		t.Fatalf("autoEnableCodemode not preserved: %#v", raw["autoEnableCodemode"])
	}
	servers := objectField(t, raw, "mcpServers")
	alpha := objectField(t, servers, "alpha")
	beta := objectField(t, servers, "beta")
	if alpha["exposure"] != "deferred" {
		t.Fatalf("alpha exposure = %#v", alpha["exposure"])
	}
	if beta["exposure"] != "hidden" {
		t.Fatalf("beta exposure = %#v", beta["exposure"])
	}
	if beta["enabled"] != true {
		t.Fatalf("beta enabled = %#v", beta["enabled"])
	}
	headers := objectField(t, alpha, "headers")
	if headers["X-Custom-Header"] != "custom-header-value" {
		t.Fatalf("alpha headers not preserved: %#v", headers)
	}
	toolExposure := objectField(t, alpha, "toolExposure")
	if toolExposure["tool_a"] != "direct" {
		t.Fatalf("toolExposure not preserved: %#v", toolExposure)
	}
	if alpha["timeout"] != float64(620) || alpha["requestTimeoutMs"] != float64(60000) {
		t.Fatalf("timeouts not preserved: %#v", alpha)
	}
	unknown := objectField(t, alpha, "xUnknown")
	if deep, ok := unknown["deep"].([]any); !ok || len(deep) != 3 {
		t.Fatalf("unknown server field not preserved: %#v", unknown)
	}
	env := objectField(t, beta, "env")
	if env["TOKEN"] != "beta-token" {
		t.Fatalf("beta env not preserved: %#v", env)
	}

	list, err := store.ListMCPServers()
	if err != nil {
		t.Fatalf("ListMCPServers: %v", err)
	}
	if len(list) != 2 || list[0].Name != "alpha" || list[1].Name != "beta" {
		t.Fatalf("ListMCPServers = %#v", list)
	}
	if list[0].ToolExposureCount != 1 || list[1].Transport != "stdio" {
		t.Fatalf("ListMCPServers details = %#v", list)
	}
}

func TestExtensionsAndSkillsEnumeration(t *testing.T) {
	store := NewStore(t.TempDir())
	writeTestFile(t, filepath.Join(store.ExtensionsDir(), "alpha.ts"), "export default {}\n")
	writeTestFile(t, filepath.Join(store.ExtensionsDir(), "beta.js"), "module.exports = {}\n")
	writeTestFile(t, filepath.Join(store.ExtensionsDir(), "old.ts.bak"), "backup\n")
	writeTestFile(t, filepath.Join(store.ExtensionsDir(), "bundle", "index.ts"), "export default {}\n")
	writeTestFile(t, filepath.Join(store.ExtensionsDir(), "not-extension", "readme.txt"), "ignore\n")
	writeTestFile(t, store.SettingsPath(), `{
  "extensions": ["-extensions/beta.js"],
  "skills": ["-skills/old"]
}`)

	writeTestFile(t, filepath.Join(store.SkillsDir(), "alpha", "SKILL.md"), `---
name: alpha-skill
description: Alpha description with 中文说明
---

# Alpha
`)
	writeTestFile(t, filepath.Join(store.SkillsDir(), "bundle", "sub", "SKILL.md"), `---
name: bundle-sub
description: "Bundle sub-description"
---

Body.
`)
	writeTestFile(t, filepath.Join(store.SkillsDir(), "standalone.md"), `# Standalone

Standalone description paragraph.
`)
	writeTestFile(t, filepath.Join(store.SkillsDir(), "old", "SKILL.md"), `---
name: old-skill
description: Old skill
---
`)

	extensions, err := store.ListExtensions()
	if err != nil {
		t.Fatalf("ListExtensions: %v", err)
	}
	if len(extensions) != 3 {
		t.Fatalf("extensions = %#v, want 3 entries", extensions)
	}
	byName := map[string]ExtensionInfo{}
	for _, ext := range extensions {
		byName[ext.Name] = ext
	}
	if _, ok := byName["alpha"]; !ok {
		t.Fatalf("alpha extension missing: %#v", extensions)
	}
	if _, ok := byName["bundle"]; !ok {
		t.Fatalf("bundle extension missing: %#v", extensions)
	}
	if beta, ok := byName["beta"]; !ok || beta.Enabled {
		t.Fatalf("beta should be disabled: %#v", byName["beta"])
	}
	if _, ok := byName["old"]; ok {
		t.Fatalf("backup file was enumerated: %#v", extensions)
	}

	skills, err := store.ListSkills()
	if err != nil {
		t.Fatalf("ListSkills: %v", err)
	}
	if len(skills) != 4 {
		t.Fatalf("skills = %#v, want 4 entries", skills)
	}
	skillByName := map[string]SkillInfo{}
	for _, skill := range skills {
		skillByName[skill.Name] = skill
	}
	if got := skillByName["alpha-skill"]; got.Description != "Alpha description with 中文说明" || !got.Enabled {
		t.Fatalf("alpha skill = %#v", got)
	}
	if got := skillByName["bundle-sub"]; got.Description != "Bundle sub-description" {
		t.Fatalf("bundle skill = %#v", got)
	}
	if _, ok := skillByName["standalone"]; !ok {
		t.Fatalf("standalone skill missing: %#v", skills)
	}
	if got := skillByName["old-skill"]; got.Enabled {
		t.Fatalf("old skill should be disabled: %#v", got)
	}
}

func TestDesktopSettingsDefaultsAndRoundTrip(t *testing.T) {
	store := NewStore(t.TempDir())
	defaults, err := store.LoadDesktopSettings()
	if err != nil {
		t.Fatalf("LoadDesktopSettings defaults: %v", err)
	}
	if defaults.Theme != ThemeLight || defaults.Language != LanguageChinese ||
		defaults.ToolPreset != ToolPresetDefault || defaults.MCPExposure != ExposureCodemode ||
		!defaults.Codemode || !defaults.MemlogEnabled || !defaults.SparkleEnabled || !defaults.AutoUpdate {
		t.Fatalf("unexpected defaults: %#v", defaults)
	}
	if len(defaults.Shortcuts) != 7 {
		t.Fatalf("default shortcut count = %d, want 7: %#v", len(defaults.Shortcuts), defaults.Shortcuts)
	}
	if defaults.MemlogDataDir != store.MemlogDataDir() {
		t.Fatalf("default memlog data dir = %q, want %q", defaults.MemlogDataDir, store.MemlogDataDir())
	}

	custom := &DesktopSettings{
		Theme:          ThemeDark,
		Language:       LanguageEnglish,
		ToolPreset:     ToolPresetFull,
		Codemode:       false,
		MCPExposure:    ExposureHidden,
		MemlogEnabled:  false,
		MemlogDataDir:  filepath.Join(t.TempDir(), "custom-memlog"),
		Shortcuts:      DefaultShortcuts(),
		SparkleEnabled: false,
		AutoUpdate:     false,
	}
	custom.Shortcuts[ShortcutNewChat] = "Alt+N"
	if err := store.SaveDesktopSettings(custom); err != nil {
		t.Fatalf("SaveDesktopSettings: %v", err)
	}
	raw := readJSONMap(t, store.DesktopSettingsPath())
	if raw["theme"] != ThemeDark || raw["language"] != LanguageEnglish || raw["toolPreset"] != ToolPresetFull {
		t.Fatalf("desktop settings JSON = %#v", raw)
	}
	if raw["codemode"] != false || raw["mcpExposure"] != ExposureHidden || raw["memlogEnabled"] != false {
		t.Fatalf("desktop switches JSON = %#v", raw)
	}
	shortcuts := objectField(t, raw, "shortcuts")
	if len(shortcuts) != 7 || shortcuts[ShortcutNewChat] != "Alt+N" {
		t.Fatalf("shortcuts JSON = %#v", shortcuts)
	}

	loaded, err := store.LoadDesktopSettings()
	if err != nil {
		t.Fatalf("LoadDesktopSettings round trip: %v", err)
	}
	if loaded.Theme != ThemeDark || loaded.Language != LanguageEnglish || loaded.ToolPreset != ToolPresetFull ||
		loaded.Codemode || loaded.MCPExposure != ExposureHidden || loaded.MemlogEnabled ||
		loaded.SparkleEnabled || loaded.AutoUpdate {
		t.Fatalf("round-tripped settings = %#v", loaded)
	}
	if loaded.MemlogDataDir != custom.MemlogDataDir || loaded.Shortcuts[ShortcutNewChat] != "Alt+N" {
		t.Fatalf("round-tripped values = %#v", loaded)
	}

	writeTestFile(t, store.DesktopSettingsPath(), `{
  "codemodeEnabled": false,
  "memlog": false,
  "shortcuts": {"newChat": "Alt+X"}
}`)
	aliases, err := store.LoadDesktopSettings()
	if err != nil {
		t.Fatalf("LoadDesktopSettings aliases: %v", err)
	}
	if aliases.Codemode || aliases.MemlogEnabled {
		t.Fatalf("alias keys were not honored: %#v", aliases)
	}
	if len(aliases.Shortcuts) != 7 || aliases.Shortcuts[ShortcutNewChat] != "Alt+X" {
		t.Fatalf("shortcut merge = %#v", aliases.Shortcuts)
	}

	invalid := &DesktopSettings{Theme: "nope", Language: "fr", ToolPreset: "half", MCPExposure: "nope"}
	if err := store.SaveDesktopSettings(invalid); err != nil {
		t.Fatalf("SaveDesktopSettings invalid: %v", err)
	}
	repaired, err := store.LoadDesktopSettings()
	if err != nil {
		t.Fatalf("LoadDesktopSettings repaired: %v", err)
	}
	if repaired.Theme != ThemeLight || repaired.Language != LanguageChinese ||
		repaired.ToolPreset != ToolPresetDefault || repaired.MCPExposure != ExposureCodemode {
		t.Fatalf("invalid settings were not normalized: %#v", repaired)
	}
}

func TestUpdateDesktopSettingsSerializesConcurrentPatches(t *testing.T) {
	store := NewStore(t.TempDir())
	const writers = 8
	var wg sync.WaitGroup
	wg.Add(writers)
	for i := 0; i < writers; i++ {
		i := i
		go func() {
			defer wg.Done()
			_, err := store.UpdateDesktopSettings(func(settings *DesktopSettings) error {
				if i%2 == 0 {
					settings.Theme = ThemeDark
				} else {
					settings.Language = LanguageEnglish
				}
				return nil
			})
			if err != nil {
				t.Errorf("UpdateDesktopSettings[%d]: %v", i, err)
			}
		}()
	}
	wg.Wait()

	final, err := store.LoadDesktopSettings()
	if err != nil {
		t.Fatalf("LoadDesktopSettings: %v", err)
	}
	if final.Theme != ThemeDark {
		t.Fatalf("theme patch lost: %#v", final)
	}
	if final.Language != LanguageEnglish {
		t.Fatalf("language patch lost: %#v", final)
	}
}

func TestToolsForPreset(t *testing.T) {
	none, err := ToolsForPreset(ToolPresetNone)
	if err != nil || len(none) != 0 {
		t.Fatalf("none preset = %#v, %v", none, err)
	}
	def, err := ToolsForPreset(ToolPresetDefault)
	if err != nil || strings.Join(def, ",") != "read,bash,edit,write" {
		t.Fatalf("default preset = %#v, %v", def, err)
	}
	full, err := ToolsForPreset(ToolPresetFull)
	if err != nil || len(full) != 8 || full[2] != "powershell" {
		t.Fatalf("full preset = %#v, %v", full, err)
	}
	if _, err := ToolsForPreset("bogus"); err == nil {
		t.Fatalf("bogus preset was accepted")
	}
}

func TestProjectTrustStore(t *testing.T) {
	base := t.TempDir()
	project := filepath.Join(base, "project")
	sub := filepath.Join(project, "sub")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	trust := NewProjectTrustStore(base)
	if err := trust.Set(project, true); err != nil {
		t.Fatalf("Set project: %v", err)
	}
	if trusted, found, err := trust.Lookup(sub); err != nil || !found || !trusted {
		t.Fatalf("Lookup sub inherited = %v, %v, %v", trusted, found, err)
	}
	if err := trust.Set(sub, false); err != nil {
		t.Fatalf("Set sub: %v", err)
	}
	if trusted, found, err := trust.Lookup(sub); err != nil || !found || trusted {
		t.Fatalf("Lookup sub = %v, %v, %v", trusted, found, err)
	}
	if err := trust.Remove(sub); err != nil {
		t.Fatalf("Remove sub: %v", err)
	}
	if trusted, found, err := trust.Lookup(sub); err != nil || !found || !trusted {
		t.Fatalf("Lookup sub after remove = %v, %v, %v", trusted, found, err)
	}
	entries, err := trust.Entries()
	if err != nil {
		t.Fatalf("Entries: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("trust entries = %#v", entries)
	}
}

func TestMemlogIntegrationWithRealProcess(t *testing.T) {
	exe := ResolveMemlogExecutable()
	if exe == "" {
		t.Skipf("memlog executable not found (set %s or place memlog.exe next to the test binary)", MemlogExeEnv)
	}
	root := t.TempDir()
	dataDir := filepath.Join(root, "memlog-data")
	sessionsDir := filepath.Join(root, "sessions")
	projectRoot := `C:\test\project`
	sessionFile := filepath.Join(sessionsDir, "sample.jsonl")
	writeTestFile(t, sessionFile, strings.Join([]string{
		`{"type":"session","version":3,"id":"cfg-test-session","timestamp":"2026-12-23T00:00:00Z","cwd":"C:\\test\\project"}`,
		`{"type":"message","id":"m1","timestamp":"2026-12-23T00:00:01Z","message":{"role":"user","content":[{"type":"text","text":"alpha beta 中文分词记忆检索测试"}]}}`,
		`{"type":"message","id":"m2","timestamp":"2026-12-23T00:00:02Z","message":{"role":"assistant","content":[{"type":"text","text":"memlog 支持中文 Bigram Trigram 检索"}]}}`,
	}, "\n")+"\n")

	memlog := NewMemlogWithExecutable(exe, dataDir)
	memlog.Timeout = 2 * time.Minute
	if err := memlog.Init(); err != nil {
		t.Fatalf("Init: %v", err)
	}
	count, err := memlog.IngestCount(sessionsDir)
	if err != nil {
		t.Fatalf("IngestCount: %v", err)
	}
	if count != 2 {
		t.Fatalf("IngestCount = %d, want 2", count)
	}
	if err := memlog.Ingest(sessionsDir); err != nil {
		t.Fatalf("Ingest second pass: %v", err)
	}

	hits, err := memlog.Search("中文分词", projectRoot, 5)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(hits) == 0 {
		t.Fatalf("Search returned no hits")
	}
	// memlog normalizes project roots to forward slashes; compare canonically.
	wantRoot := strings.ReplaceAll(projectRoot, "\\", "/")
	gotRoot := strings.ReplaceAll(hits[0].ProjectRoot, "\\", "/")
	if hits[0].SessionID != "cfg-test-session" || gotRoot != wantRoot {
		t.Fatalf("unexpected hit: %#v", hits[0])
	}
	if _, err := memlog.Search("  ", "", 5); err == nil {
		t.Fatalf("empty search query was accepted")
	}

	report, err := memlog.SleepReport("shallow")
	if err != nil {
		t.Fatalf("SleepReport shallow: %v", err)
	}
	if report.Mode != "shallow" || report.Indexed != 2 {
		t.Fatalf("shallow report = %#v", report)
	}
	if err := memlog.Sleep("deep"); err != nil {
		t.Fatalf("Sleep deep: %v", err)
	}
	if err := memlog.Sleep("bogus"); err == nil {
		t.Fatalf("invalid sleep mode was accepted")
	}
}
