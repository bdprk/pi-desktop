// Package config implements the shared configuration layer of Pi Desktop.
//
// It reads and writes the same files as the pi coding agent under the agent
// directory (normally ~/.pi/agent):
//
//	models.json            provider and model definitions
//	mcp.json               MCP servers and their tool exposure
//	settings.json          pi settings (read only; used for resource toggles)
//	trust.json             saved project-trust decisions
//	desktop-settings.json  desktop-only preferences
//
// All writes are atomic and unknown JSON fields are preserved so the files stay
// safe to share with the pi CLI, extensions, and other tools.
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
)

const (
	// AgentDirEnv is the environment variable used by pi to relocate the agent
	// configuration directory. PI_AGENT_DIR is accepted as a convenience alias.
	AgentDirEnv    = "PI_CODING_AGENT_DIR"
	AgentDirEnvAlt = "PI_AGENT_DIR"

	ModelsFileName          = "models.json"
	MCPFileName             = "mcp.json"
	SettingsFileName        = "settings.json"
	TrustFileName           = "trust.json"
	DesktopSettingsFileName = "desktop-settings.json"

	ThemeLight = "light"
	ThemeDark  = "dark"

	LanguageChinese = "zh-CN"
	LanguageEnglish = "en"

	ToolPresetNone    = "none"
	ToolPresetDefault = "default"
	ToolPresetFull    = "full"

	ExposureCodemode = "codemode"
	ExposureDeferred = "deferred"
	ExposureDirect   = "direct"
	ExposureHidden   = "hidden"
)

// Shortcut action identifiers used by desktop-settings.json.
const (
	ShortcutNewChat     = "newChat"
	ShortcutToggleLeft  = "toggleLeft"
	ShortcutToggleRight = "toggleRight"
	ShortcutSearch      = "search"
	ShortcutSteer       = "steer"
	ShortcutArchive     = "archive"
	ShortcutSettings    = "settings"
)

var shortcutOrder = []string{
	ShortcutNewChat,
	ShortcutToggleLeft,
	ShortcutToggleRight,
	ShortcutSearch,
	ShortcutSteer,
	ShortcutArchive,
	ShortcutSettings,
}

var defaultShortcutValues = map[string]string{
	ShortcutNewChat:     "Ctrl+N",
	ShortcutToggleLeft:  "Ctrl+B",
	ShortcutToggleRight: "Ctrl+Alt+B",
	ShortcutSearch:      "Ctrl+K",
	ShortcutSteer:       "Ctrl+Enter",
	ShortcutArchive:     "Ctrl+Alt+A",
	ShortcutSettings:    "Ctrl+,",
}

// DefaultShortcuts returns a fresh copy of the seven default key bindings.
func DefaultShortcuts() map[string]string {
	out := make(map[string]string, len(defaultShortcutValues))
	for k, v := range defaultShortcutValues {
		out[k] = v
	}
	return out
}

// ShortcutIDs returns the seven shortcut action identifiers in display order.
func ShortcutIDs() []string {
	out := make([]string, len(shortcutOrder))
	copy(out, shortcutOrder)
	return out
}

// Store manages one pi agent configuration directory.
type Store struct {
	Dir string
}

// NewStore creates a store for agentDir. An empty agentDir resolves to the
// default agent directory (~/.pi/agent or PI_CODING_AGENT_DIR).
func NewStore(agentDir string) *Store {
	if strings.TrimSpace(agentDir) == "" {
		if dir, err := DefaultAgentDir(); err == nil {
			agentDir = dir
		}
	}
	if agentDir != "" {
		if abs, err := filepath.Abs(agentDir); err == nil {
			agentDir = abs
		}
	}
	return &Store{Dir: filepath.Clean(agentDir)}
}

// NewManager is an alias for NewStore.
func NewManager(agentDir string) *Store { return NewStore(agentDir) }

// NewConfig is an alias for NewStore.
func NewConfig(agentDir string) *Store { return NewStore(agentDir) }

// DefaultStore returns a store rooted at the effective pi agent directory.
func DefaultStore() (*Store, error) {
	dir, err := DefaultAgentDir()
	if err != nil {
		return nil, err
	}
	return NewStore(dir), nil
}

// DefaultAgentDir resolves ~/.pi/agent, honoring PI_CODING_AGENT_DIR and the
// PI_AGENT_DIR alias.
func DefaultAgentDir() (string, error) {
	for _, key := range []string{AgentDirEnv, AgentDirEnvAlt} {
		if dir := strings.TrimSpace(os.Getenv(key)); dir != "" {
			return filepath.Clean(expandTilde(dir)), nil
		}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve user home directory: %w", err)
	}
	return filepath.Join(home, ".pi", "agent"), nil
}

func expandTilde(p string) string {
	if p == "~" {
		if home, err := os.UserHomeDir(); err == nil {
			return home
		}
		return p
	}
	if strings.HasPrefix(p, "~/") || strings.HasPrefix(p, `~\`) {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, p[2:])
		}
	}
	return p
}

func (s *Store) ModelsPath() string          { return filepath.Join(s.Dir, ModelsFileName) }
func (s *Store) MCPPath() string             { return filepath.Join(s.Dir, MCPFileName) }
func (s *Store) SettingsPath() string        { return filepath.Join(s.Dir, SettingsFileName) }
func (s *Store) TrustPath() string           { return filepath.Join(s.Dir, TrustFileName) }
func (s *Store) DesktopSettingsPath() string { return filepath.Join(s.Dir, DesktopSettingsFileName) }
func (s *Store) ExtensionsDir() string       { return filepath.Join(s.Dir, "extensions") }
func (s *Store) SkillsDir() string           { return filepath.Join(s.Dir, "skills") }
func (s *Store) MemlogDataDir() string       { return filepath.Join(s.Dir, "memlog") }

// ---------------------------------------------------------------------------
// JSON helpers
// ---------------------------------------------------------------------------

var pathLocks sync.Map

func lockFor(p string) *sync.Mutex {
	v, _ := pathLocks.LoadOrStore(p, &sync.Mutex{})
	return v.(*sync.Mutex)
}

func readFileMaybe(p string) ([]byte, error) {
	data, err := os.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF}), nil
}

func decodeJSONObject(data []byte) (map[string]json.RawMessage, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return map[string]json.RawMessage{}, nil
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &obj); err != nil {
		return nil, err
	}
	if obj == nil {
		obj = map[string]json.RawMessage{}
	}
	return obj, nil
}

func marshalJSONIndent(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func rawJSON(v any) (json.RawMessage, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return json.RawMessage(b), nil
}

func mustRawJSON(v any) json.RawMessage {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return json.RawMessage(b)
}

func writeFileAtomic(p string, data []byte) error {
	dir := filepath.Dir(p)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create directory %s: %w", dir, err)
	}
	mode := fs.FileMode(0o600)
	if info, err := os.Stat(p); err == nil {
		mode = info.Mode().Perm()
	}
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(p)+".tmp-*")
	if err != nil {
		return fmt.Errorf("create temporary file for %s: %w", p, err)
	}
	tmpName := tmp.Name()
	defer func() {
		_ = os.Remove(tmpName)
	}()
	if err := tmp.Chmod(mode); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("set permissions on %s: %w", tmpName, err)
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write %s: %w", p, err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("sync %s: %w", p, err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close %s: %w", tmpName, err)
	}
	if err := os.Rename(tmpName, p); err != nil {
		return fmt.Errorf("replace %s: %w", p, err)
	}
	return nil
}

func writeJSONObject(p string, obj map[string]json.RawMessage) error {
	data, err := marshalJSONIndent(obj)
	if err != nil {
		return fmt.Errorf("encode %s: %w", p, err)
	}
	return writeFileAtomic(p, data)
}

func updateJSONObject(p string, mutate func(map[string]json.RawMessage) error) error {
	lock := lockFor(p)
	lock.Lock()
	defer lock.Unlock()

	data, err := readFileMaybe(p)
	if err != nil {
		return fmt.Errorf("read %s: %w", p, err)
	}
	root, err := decodeJSONObject(data)
	if err != nil {
		return fmt.Errorf("parse %s: %w", p, err)
	}
	if err := mutate(root); err != nil {
		return err
	}
	return writeJSONObject(p, root)
}

func extrasFrom(raw map[string]json.RawMessage, known []string) map[string]json.RawMessage {
	if len(raw) == 0 {
		return nil
	}
	for _, key := range known {
		delete(raw, key)
	}
	if len(raw) == 0 {
		return nil
	}
	return raw
}

func mergeExtras(encoded []byte, extra map[string]json.RawMessage) ([]byte, error) {
	if len(extra) == 0 {
		return encoded, nil
	}
	obj, err := decodeJSONObject(encoded)
	if err != nil {
		return nil, err
	}
	for key, value := range extra {
		if _, exists := obj[key]; !exists {
			obj[key] = value
		}
	}
	return json.Marshal(obj)
}

// ---------------------------------------------------------------------------
// Normalization and validation
// ---------------------------------------------------------------------------

func ValidTheme(v string) bool {
	return v == ThemeLight || v == ThemeDark
}

func NormalizeTheme(v string) string {
	if strings.EqualFold(strings.TrimSpace(v), ThemeDark) {
		return ThemeDark
	}
	return ThemeLight
}

func ValidLanguage(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "zh", "zh-cn", "zh_cn", "zh-hans", "chinese", "中文", "en", "en-us", "en_us", "english", "英文":
		return true
	}
	return false
}

func NormalizeLanguage(v string) string {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "en", "en-us", "en_us", "english", "英文":
		return LanguageEnglish
	default:
		return LanguageChinese
	}
}

func ValidToolPreset(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case ToolPresetNone, ToolPresetDefault, ToolPresetFull:
		return true
	}
	return false
}

func NormalizeToolPreset(v string) string {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case ToolPresetNone:
		return ToolPresetNone
	case ToolPresetFull:
		return ToolPresetFull
	default:
		return ToolPresetDefault
	}
}

func ValidMCPExposure(v string) bool {
	_, err := NormalizeMCPExposure(v)
	return err == nil
}

// NormalizeMCPExposure validates an exposure mode and returns its canonical
// name. "codemode-deferred" is accepted as an alias for "codemode", matching pi.
func NormalizeMCPExposure(v string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case ExposureCodemode, "codemode-deferred":
		return ExposureCodemode, nil
	case ExposureDeferred:
		return ExposureDeferred, nil
	case ExposureDirect:
		return ExposureDirect, nil
	case ExposureHidden:
		return ExposureHidden, nil
	default:
		return "", fmt.Errorf("invalid MCP exposure %q (want codemode, deferred, direct, or hidden)", v)
	}
}

// ToolsForPreset expands a desktop tool preset into pi's defaultTools list.
func ToolsForPreset(preset string) ([]string, error) {
	switch strings.ToLower(strings.TrimSpace(preset)) {
	case ToolPresetNone:
		return []string{}, nil
	case ToolPresetDefault, "":
		return []string{"read", "bash", "edit", "write"}, nil
	case ToolPresetFull:
		return []string{"read", "bash", "powershell", "edit", "write", "grep", "find", "ls"}, nil
	default:
		return nil, fmt.Errorf("invalid tool preset %q (want none, default, or full)", preset)
	}
}

// ---------------------------------------------------------------------------
// models.json
// ---------------------------------------------------------------------------

var (
	modelsFileKnownKeys = []string{"$schema", "providers"}
	providerKnownKeys   = []string{
		"name", "baseUrl", "apiKey", "api", "oauth", "headers", "compat",
		"authHeader", "models", "modelOverrides", "imageModelOverrides",
		"classifierModelOverrides",
	}
	modelKnownKeys = []string{
		"id", "name", "type", "api", "baseUrl", "reasoning", "input",
		"inputLimits", "cost", "headers", "contextWindow", "maxTokens",
		"thinkingLevelMap", "promptCache", "samplingParams",
		"samplingParamsByThinkingLevel", "compat", "output",
	}
)

// ModelsFile mirrors the top level of models.json.
type ModelsFile struct {
	Schema    string                     `json:"$schema,omitempty"`
	Providers map[string]*ProviderConfig `json:"providers"`
	Extra     map[string]json.RawMessage `json:"-"`
}

// ModelsConfig is an alias for ModelsFile.
type ModelsConfig = ModelsFile

// ProviderConfig mirrors one entry under "providers" in models.json.
type ProviderConfig struct {
	Name                     string                     `json:"name,omitempty"`
	BaseURL                  string                     `json:"baseUrl,omitempty"`
	APIKey                   string                     `json:"apiKey,omitempty"`
	API                      string                     `json:"api,omitempty"`
	OAuth                    string                     `json:"oauth,omitempty"`
	Headers                  map[string]string          `json:"headers,omitempty"`
	Compat                   map[string]any             `json:"compat,omitempty"`
	AuthHeader               *bool                      `json:"authHeader,omitempty"`
	Models                   []ModelConfig              `json:"models,omitempty"`
	ModelOverrides           map[string]json.RawMessage `json:"modelOverrides,omitempty"`
	ImageModelOverrides      map[string]json.RawMessage `json:"imageModelOverrides,omitempty"`
	ClassifierModelOverrides map[string]json.RawMessage `json:"classifierModelOverrides,omitempty"`
	Extra                    map[string]json.RawMessage `json:"-"`
}

// ModelConfig mirrors one model entry in models.json.
type ModelConfig struct {
	ID                            string                     `json:"id"`
	Name                          string                     `json:"name,omitempty"`
	Type                          string                     `json:"type,omitempty"`
	API                           string                     `json:"api,omitempty"`
	BaseURL                       string                     `json:"baseUrl,omitempty"`
	Reasoning                     bool                       `json:"reasoning,omitempty"`
	Input                         []string                   `json:"input,omitempty"`
	InputLimits                   map[string]any             `json:"inputLimits,omitempty"`
	Cost                          map[string]any             `json:"cost,omitempty"`
	Headers                       map[string]string          `json:"headers,omitempty"`
	ContextWindow                 int64                      `json:"contextWindow,omitempty"`
	MaxTokens                     int64                      `json:"maxTokens,omitempty"`
	ThinkingLevelMap              map[string]any             `json:"thinkingLevelMap,omitempty"`
	PromptCache                   map[string]any             `json:"promptCache,omitempty"`
	SamplingParams                map[string]any             `json:"samplingParams,omitempty"`
	SamplingParamsByThinkingLevel map[string]any             `json:"samplingParamsByThinkingLevel,omitempty"`
	Compat                        map[string]any             `json:"compat,omitempty"`
	Output                        []string                   `json:"output,omitempty"`
	Extra                         map[string]json.RawMessage `json:"-"`
	reasoningSet                  bool
}

// ModelSpec is an alias for ModelConfig.
type ModelSpec = ModelConfig

// ModelInfo is the flattened model view used by the desktop UI.
type ModelInfo struct {
	Provider     string `json:"provider"`
	ProviderName string `json:"providerName,omitempty"`
	ID           string `json:"id"`
	Name         string `json:"name,omitempty"`
	Type         string `json:"type,omitempty"`
	API          string `json:"api,omitempty"`
	BaseURL      string `json:"baseUrl,omitempty"`
	Reasoning    bool   `json:"reasoning"`
	// ThinkingLevels lists the thinking levels the model actually offers, in
	// display order, derived from thinkingLevelMap. Empty for non-reasoning
	// models. The picker shows exactly these levels.
	ThinkingLevels []string `json:"thinkingLevels,omitempty"`
	ContextWindow  int64    `json:"contextWindow,omitempty"`
	MaxTokens      int64    `json:"maxTokens,omitempty"`
	Input          []string `json:"input,omitempty"`
	HasAPIKey      bool     `json:"hasApiKey"`
}

func (m *ModelsFile) UnmarshalJSON(data []byte) error {
	type plain ModelsFile
	var p plain
	if err := json.Unmarshal(data, &p); err != nil {
		return err
	}
	*m = ModelsFile(p)
	raw, err := decodeJSONObject(data)
	if err != nil {
		return err
	}
	m.Extra = extrasFrom(raw, modelsFileKnownKeys)
	if m.Providers == nil {
		m.Providers = map[string]*ProviderConfig{}
	}
	return nil
}

func (m ModelsFile) MarshalJSON() ([]byte, error) {
	type plain ModelsFile
	b, err := json.Marshal(plain(m))
	if err != nil {
		return nil, err
	}
	return mergeExtras(b, m.Extra)
}

func (p *ProviderConfig) UnmarshalJSON(data []byte) error {
	type plain ProviderConfig
	var v plain
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	*p = ProviderConfig(v)
	raw, err := decodeJSONObject(data)
	if err != nil {
		return err
	}
	p.Extra = extrasFrom(raw, providerKnownKeys)
	return nil
}

func (p ProviderConfig) MarshalJSON() ([]byte, error) {
	type plain ProviderConfig
	b, err := json.Marshal(plain(p))
	if err != nil {
		return nil, err
	}
	return mergeExtras(b, p.Extra)
}

func (m *ModelConfig) UnmarshalJSON(data []byte) error {
	type plain ModelConfig
	var v plain
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	*m = ModelConfig(v)
	raw, err := decodeJSONObject(data)
	if err != nil {
		return err
	}
	_, m.reasoningSet = raw["reasoning"]
	m.Extra = extrasFrom(raw, modelKnownKeys)
	return nil
}

func (m ModelConfig) MarshalJSON() ([]byte, error) {
	type plain ModelConfig
	b, err := json.Marshal(plain(m))
	if err != nil {
		return nil, err
	}
	if !m.Reasoning && m.reasoningSet {
		obj, err := decodeJSONObject(b)
		if err != nil {
			return nil, err
		}
		obj["reasoning"] = json.RawMessage("false")
		b, err = json.Marshal(obj)
		if err != nil {
			return nil, err
		}
	}
	return mergeExtras(b, m.Extra)
}

var (
	ErrModelNotFound     = errors.New("model not found")
	ErrModelExists       = errors.New("model already exists")
	ErrProviderNotFound  = errors.New("provider not found")
	ErrMCPServerNotFound = errors.New("MCP server not found")
)

func normalizeModelType(t string) string {
	if strings.TrimSpace(t) == "" {
		return "chat"
	}
	return strings.ToLower(strings.TrimSpace(t))
}

// LoadModels reads models.json. A missing file yields an empty configuration.
func (s *Store) LoadModels() (*ModelsFile, error) {
	data, err := readFileMaybe(s.ModelsPath())
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", s.ModelsPath(), err)
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return &ModelsFile{Providers: map[string]*ProviderConfig{}}, nil
	}
	var models ModelsFile
	if err := json.Unmarshal(data, &models); err != nil {
		return nil, fmt.Errorf("parse %s: %w", s.ModelsPath(), err)
	}
	if models.Providers == nil {
		models.Providers = map[string]*ProviderConfig{}
	}
	return &models, nil
}

// SaveModels writes models.json atomically.
func (s *Store) SaveModels(models *ModelsFile) error {
	if models == nil {
		return errors.New("models configuration is nil")
	}
	if models.Providers == nil {
		models.Providers = map[string]*ProviderConfig{}
	}
	lock := lockFor(s.ModelsPath())
	lock.Lock()
	defer lock.Unlock()
	data, err := marshalJSONIndent(models)
	if err != nil {
		return fmt.Errorf("encode %s: %w", s.ModelsPath(), err)
	}
	return writeFileAtomic(s.ModelsPath(), data)
}

func copyStringMap(in map[string]string) map[string]string {
	if in == nil {
		return nil
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func copyAnyMap(in map[string]any) map[string]any {
	if in == nil {
		return nil
	}
	out := make(map[string]any, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func copyRawMap(in map[string]json.RawMessage) map[string]json.RawMessage {
	if in == nil {
		return nil
	}
	out := make(map[string]json.RawMessage, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func mergeRawMaps(dst, src map[string]json.RawMessage) map[string]json.RawMessage {
	if len(src) == 0 {
		return dst
	}
	if dst == nil {
		dst = map[string]json.RawMessage{}
	}
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

func fillProviderDefaults(dst *ProviderConfig, src ProviderConfig) {
	if dst.Name == "" {
		dst.Name = src.Name
	}
	if dst.BaseURL == "" {
		dst.BaseURL = src.BaseURL
	}
	if dst.APIKey == "" {
		dst.APIKey = src.APIKey
	}
	if dst.API == "" {
		dst.API = src.API
	}
	if dst.OAuth == "" {
		dst.OAuth = src.OAuth
	}
	if dst.Headers == nil {
		dst.Headers = copyStringMap(src.Headers)
	}
	if dst.Compat == nil {
		dst.Compat = copyAnyMap(src.Compat)
	}
	if dst.AuthHeader == nil {
		dst.AuthHeader = src.AuthHeader
	}
	dst.Extra = mergeRawMaps(dst.Extra, src.Extra)
}

// AddModel adds a model to provider, creating the provider when needed.
// Optional providerDefaults supply provider-level fields (api, baseUrl, apiKey)
// when the provider does not exist yet.
func (s *Store) AddModel(provider string, model ModelConfig, providerDefaults ...ProviderConfig) error {
	provider = strings.TrimSpace(provider)
	if provider == "" {
		return errors.New("provider name is required")
	}
	if strings.TrimSpace(model.ID) == "" {
		return errors.New("model id is required")
	}
	models, err := s.LoadModels()
	if err != nil {
		return err
	}
	p := models.Providers[provider]
	if p == nil {
		p = &ProviderConfig{}
		models.Providers[provider] = p
	}
	if len(providerDefaults) > 0 {
		fillProviderDefaults(p, providerDefaults[0])
	}
	for _, existing := range p.Models {
		if existing.ID == model.ID && normalizeModelType(existing.Type) == normalizeModelType(model.Type) {
			return fmt.Errorf("%w: %s/%s", ErrModelExists, provider, model.ID)
		}
	}
	p.Models = append(p.Models, model)
	return s.SaveModels(models)
}

// UpdateModel replaces the mutable fields of an existing model. Fields that are
// zero in model keep their previous values; use PatchModel to set false or
// otherwise clear a field explicitly.
func (s *Store) UpdateModel(provider, modelID string, model ModelConfig) error {
	models, err := s.LoadModels()
	if err != nil {
		return err
	}
	p := models.Providers[strings.TrimSpace(provider)]
	if p == nil {
		return fmt.Errorf("%w: %s", ErrProviderNotFound, provider)
	}
	idx := -1
	for i := range p.Models {
		if p.Models[i].ID == modelID {
			idx = i
			break
		}
	}
	if idx < 0 {
		return fmt.Errorf("%w: %s/%s", ErrModelNotFound, provider, modelID)
	}
	old := p.Models[idx]
	if model.ID == "" {
		model.ID = old.ID
	}
	if model.Name == "" {
		model.Name = old.Name
	}
	if model.Type == "" {
		model.Type = old.Type
	}
	if model.API == "" {
		model.API = old.API
	}
	if model.BaseURL == "" {
		model.BaseURL = old.BaseURL
	}
	if !model.Reasoning {
		model.Reasoning = old.Reasoning
		model.reasoningSet = old.reasoningSet
	}
	if model.Input == nil {
		model.Input = old.Input
	}
	if model.InputLimits == nil {
		model.InputLimits = old.InputLimits
	}
	if model.Cost == nil {
		model.Cost = old.Cost
	}
	if model.Headers == nil {
		model.Headers = old.Headers
	}
	if model.ContextWindow == 0 {
		model.ContextWindow = old.ContextWindow
	}
	if model.MaxTokens == 0 {
		model.MaxTokens = old.MaxTokens
	}
	if model.ThinkingLevelMap == nil {
		model.ThinkingLevelMap = old.ThinkingLevelMap
	}
	if model.PromptCache == nil {
		model.PromptCache = old.PromptCache
	}
	if model.SamplingParams == nil {
		model.SamplingParams = old.SamplingParams
	}
	if model.SamplingParamsByThinkingLevel == nil {
		model.SamplingParamsByThinkingLevel = old.SamplingParamsByThinkingLevel
	}
	if model.Compat == nil {
		model.Compat = old.Compat
	}
	if model.Output == nil {
		model.Output = old.Output
	}
	model.Extra = mergeRawMaps(copyRawMap(old.Extra), model.Extra)
	p.Models[idx] = model
	return s.SaveModels(models)
}

// PatchModel applies a raw JSON patch to one model entry. This is the escape
// hatch for setting booleans to false or adding arbitrary pi model fields.
func (s *Store) PatchModel(provider, modelID string, patch map[string]any) error {
	if len(patch) == 0 {
		return nil
	}
	return updateJSONObject(s.ModelsPath(), func(root map[string]json.RawMessage) error {
		providers, err := rawObjectField(root, "providers")
		if err != nil {
			return err
		}
		providerRaw, ok := providers[strings.TrimSpace(provider)]
		if !ok {
			return fmt.Errorf("%w: %s", ErrProviderNotFound, provider)
		}
		providerFields, err := decodeJSONObject(providerRaw)
		if err != nil {
			return err
		}
		var modelList []json.RawMessage
		if raw, ok := providerFields["models"]; ok {
			if err := json.Unmarshal(raw, &modelList); err != nil {
				return err
			}
		}
		for i, raw := range modelList {
			modelFields, err := decodeJSONObject(raw)
			if err != nil {
				return err
			}
			var id string
			if rawID, ok := modelFields["id"]; ok {
				_ = json.Unmarshal(rawID, &id)
			}
			if id != modelID {
				continue
			}
			for key, value := range patch {
				encoded, err := rawJSON(value)
				if err != nil {
					return err
				}
				modelFields[key] = encoded
			}
			modelList[i] = mustRawJSON(modelFields)
			providerFields["models"] = mustRawJSON(modelList)
			providers[strings.TrimSpace(provider)] = mustRawJSON(providerFields)
			root["providers"] = mustRawJSON(providers)
			return nil
		}
		return fmt.Errorf("%w: %s/%s", ErrModelNotFound, provider, modelID)
	})
}

// DeleteModel removes a model by provider and model ID.
func (s *Store) DeleteModel(provider, modelID string) error {
	models, err := s.LoadModels()
	if err != nil {
		return err
	}
	p := models.Providers[strings.TrimSpace(provider)]
	if p == nil {
		return fmt.Errorf("%w: %s", ErrProviderNotFound, provider)
	}
	idx := -1
	for i := range p.Models {
		if p.Models[i].ID == modelID {
			idx = i
			break
		}
	}
	if idx < 0 {
		return fmt.Errorf("%w: %s/%s", ErrModelNotFound, provider, modelID)
	}
	p.Models = append(p.Models[:idx], p.Models[idx+1:]...)
	return s.SaveModels(models)
}

// GetModel returns a copy of one model entry.
func (s *Store) GetModel(provider, modelID string) (ModelConfig, bool, error) {
	models, err := s.LoadModels()
	if err != nil {
		return ModelConfig{}, false, err
	}
	p := models.Providers[strings.TrimSpace(provider)]
	if p == nil {
		return ModelConfig{}, false, nil
	}
	for _, model := range p.Models {
		if model.ID == modelID {
			return model, true, nil
		}
	}
	return ModelConfig{}, false, nil
}

// thinkingLevelOrder is pi's canonical thinking ladder, lowest to highest.
var thinkingLevelOrder = []string{"off", "minimal", "low", "medium", "high", "xhigh", "max"}

// SupportedThinkingLevels derives the thinking levels a model offers from its
// thinkingLevelMap, following pi's models-configuration semantics: a string
// value sends that level to the provider; null hides the level; levels left
// out use the provider's default value from off through high, while xhigh and
// max are opt-in and only offered when explicitly mapped to a string.
func SupportedThinkingLevels(m ModelConfig) []string {
	if !m.Reasoning {
		return nil
	}
	out := []string{}
	for _, level := range thinkingLevelOrder {
		mapped, present := m.ThinkingLevelMap[level]
		switch {
		case !present:
			if level == "xhigh" || level == "max" {
				continue
			}
			out = append(out, level)
		case mapped == nil:
			continue
		default:
			out = append(out, level)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// ListModels flattens all providers into a UI-friendly list.
func (s *Store) ListModels() ([]ModelInfo, error) {
	models, err := s.LoadModels()
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(models.Providers))
	for name := range models.Providers {
		names = append(names, name)
	}
	sort.Slice(names, func(i, j int) bool {
		return strings.ToLower(names[i]) < strings.ToLower(names[j])
	})
	var out []ModelInfo
	for _, providerName := range names {
		p := models.Providers[providerName]
		if p == nil {
			continue
		}
		for _, model := range p.Models {
			api := model.API
			if api == "" {
				api = p.API
			}
			baseURL := model.BaseURL
			if baseURL == "" {
				baseURL = p.BaseURL
			}
			typeName := model.Type
			if typeName == "" {
				typeName = "chat"
			}
			out = append(out, ModelInfo{
				Provider:       providerName,
				ProviderName:   p.Name,
				ID:             model.ID,
				Name:           model.Name,
				Type:           typeName,
				API:            api,
				BaseURL:        baseURL,
				Reasoning:      model.Reasoning,
				ThinkingLevels: SupportedThinkingLevels(model),
				ContextWindow:  model.ContextWindow,
				MaxTokens:      model.MaxTokens,
				Input:          model.Input,
				HasAPIKey:      p.APIKey != "",
			})
		}
	}
	return out, nil
}

// ---------------------------------------------------------------------------
// mcp.json
// ---------------------------------------------------------------------------

var (
	mcpFileKnownKeys   = []string{"$schema", "mcpServers", "autoEnableCodemode"}
	mcpServerKnownKeys = []string{
		"command", "args", "env", "cwd", "url", "headers", "description",
		"timeout", "requestTimeoutMs", "type", "protocol", "enabled",
		"exposure", "toolExposure", "oauth", "auth",
	}
)

// MCPConfig mirrors mcp.json.
type MCPConfig struct {
	Schema             string                      `json:"$schema,omitempty"`
	Servers            map[string]*MCPServerConfig `json:"mcpServers"`
	AutoEnableCodemode *bool                       `json:"autoEnableCodemode,omitempty"`
	Extra              map[string]json.RawMessage  `json:"-"`
}

// MCPFile is an alias for MCPConfig.
type MCPFile = MCPConfig

// MCPServerConfig mirrors one entry under "mcpServers".
type MCPServerConfig struct {
	Command          string                     `json:"command,omitempty"`
	Args             []string                   `json:"args,omitempty"`
	Env              map[string]string          `json:"env,omitempty"`
	Cwd              string                     `json:"cwd,omitempty"`
	URL              string                     `json:"url,omitempty"`
	Headers          map[string]string          `json:"headers,omitempty"`
	Description      string                     `json:"description,omitempty"`
	Timeout          int                        `json:"timeout,omitempty"`
	RequestTimeoutMs int                        `json:"requestTimeoutMs,omitempty"`
	Type             string                     `json:"type,omitempty"`
	Protocol         string                     `json:"protocol,omitempty"`
	Enabled          *bool                      `json:"enabled,omitempty"`
	Exposure         string                     `json:"exposure,omitempty"`
	ToolExposure     map[string]string          `json:"toolExposure,omitempty"`
	OAuth            map[string]any             `json:"oauth,omitempty"`
	Auth             map[string]any             `json:"auth,omitempty"`
	Extra            map[string]json.RawMessage `json:"-"`
}

// MCPServer is an alias for MCPServerConfig.
type MCPServer = MCPServerConfig

// MCPServerInfo is the flattened MCP server view used by the desktop UI.
type MCPServerInfo struct {
	Name              string `json:"name"`
	Enabled           bool   `json:"enabled"`
	Exposure          string `json:"exposure"`
	Description       string `json:"description,omitempty"`
	Transport         string `json:"transport,omitempty"`
	URL               string `json:"url,omitempty"`
	Command           string `json:"command,omitempty"`
	ToolExposureCount int    `json:"toolExposureCount"`
}

func (m *MCPConfig) UnmarshalJSON(data []byte) error {
	type plain MCPConfig
	var p plain
	if err := json.Unmarshal(data, &p); err != nil {
		return err
	}
	*m = MCPConfig(p)
	raw, err := decodeJSONObject(data)
	if err != nil {
		return err
	}
	m.Extra = extrasFrom(raw, mcpFileKnownKeys)
	if m.Servers == nil {
		m.Servers = map[string]*MCPServerConfig{}
	}
	return nil
}

func (m MCPConfig) MarshalJSON() ([]byte, error) {
	type plain MCPConfig
	b, err := json.Marshal(plain(m))
	if err != nil {
		return nil, err
	}
	return mergeExtras(b, m.Extra)
}

func (m *MCPServerConfig) UnmarshalJSON(data []byte) error {
	type plain MCPServerConfig
	var p plain
	if err := json.Unmarshal(data, &p); err != nil {
		return err
	}
	*m = MCPServerConfig(p)
	raw, err := decodeJSONObject(data)
	if err != nil {
		return err
	}
	m.Extra = extrasFrom(raw, mcpServerKnownKeys)
	return nil
}

func (m MCPServerConfig) MarshalJSON() ([]byte, error) {
	type plain MCPServerConfig
	b, err := json.Marshal(plain(m))
	if err != nil {
		return nil, err
	}
	return mergeExtras(b, m.Extra)
}

// LoadMCP reads mcp.json. A missing file yields an empty configuration.
func (s *Store) LoadMCP() (*MCPConfig, error) {
	data, err := readFileMaybe(s.MCPPath())
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", s.MCPPath(), err)
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return &MCPConfig{Servers: map[string]*MCPServerConfig{}}, nil
	}
	var cfg MCPConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse %s: %w", s.MCPPath(), err)
	}
	if cfg.Servers == nil {
		cfg.Servers = map[string]*MCPServerConfig{}
	}
	return &cfg, nil
}

// SaveMCP writes mcp.json atomically.
func (s *Store) SaveMCP(cfg *MCPConfig) error {
	if cfg == nil {
		return errors.New("MCP configuration is nil")
	}
	if cfg.Servers == nil {
		cfg.Servers = map[string]*MCPServerConfig{}
	}
	lock := lockFor(s.MCPPath())
	lock.Lock()
	defer lock.Unlock()
	data, err := marshalJSONIndent(cfg)
	if err != nil {
		return fmt.Errorf("encode %s: %w", s.MCPPath(), err)
	}
	return writeFileAtomic(s.MCPPath(), data)
}

func rawObjectField(root map[string]json.RawMessage, key string) (map[string]json.RawMessage, error) {
	raw, ok := root[key]
	if !ok {
		return map[string]json.RawMessage{}, nil
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil {
		return nil, fmt.Errorf("decode %q: %w", key, err)
	}
	if obj == nil {
		obj = map[string]json.RawMessage{}
	}
	return obj, nil
}

// SetMCPExposure applies one exposure mode to every MCP server. All other
// fields, including per-tool toolExposure overrides, are preserved verbatim.
func (s *Store) SetMCPExposure(exposure string) error {
	mode, err := NormalizeMCPExposure(exposure)
	if err != nil {
		return err
	}
	return updateJSONObject(s.MCPPath(), func(root map[string]json.RawMessage) error {
		servers, err := rawObjectField(root, "mcpServers")
		if err != nil {
			return err
		}
		for name, serverRaw := range servers {
			fields, err := decodeJSONObject(serverRaw)
			if err != nil {
				return fmt.Errorf("decode MCP server %q: %w", name, err)
			}
			fields["exposure"] = mustRawJSON(mode)
			servers[name] = mustRawJSON(fields)
		}
		root["mcpServers"] = mustRawJSON(servers)
		return nil
	})
}

// SetMCPExposureForServer changes one server's exposure while preserving every
// other field in mcp.json.
func (s *Store) SetMCPExposureForServer(server, exposure string) error {
	mode, err := NormalizeMCPExposure(exposure)
	if err != nil {
		return err
	}
	return updateJSONObject(s.MCPPath(), func(root map[string]json.RawMessage) error {
		servers, err := rawObjectField(root, "mcpServers")
		if err != nil {
			return err
		}
		serverRaw, ok := servers[server]
		if !ok {
			return fmt.Errorf("%w: %s", ErrMCPServerNotFound, server)
		}
		fields, err := decodeJSONObject(serverRaw)
		if err != nil {
			return fmt.Errorf("decode MCP server %q: %w", server, err)
		}
		fields["exposure"] = mustRawJSON(mode)
		servers[server] = mustRawJSON(fields)
		root["mcpServers"] = mustRawJSON(servers)
		return nil
	})
}

// SetMCPServerEnabled toggles one server's enabled flag.
func (s *Store) SetMCPServerEnabled(server string, enabled bool) error {
	return updateJSONObject(s.MCPPath(), func(root map[string]json.RawMessage) error {
		servers, err := rawObjectField(root, "mcpServers")
		if err != nil {
			return err
		}
		serverRaw, ok := servers[server]
		if !ok {
			return fmt.Errorf("%w: %s", ErrMCPServerNotFound, server)
		}
		fields, err := decodeJSONObject(serverRaw)
		if err != nil {
			return fmt.Errorf("decode MCP server %q: %w", server, err)
		}
		fields["enabled"] = mustRawJSON(enabled)
		servers[server] = mustRawJSON(fields)
		root["mcpServers"] = mustRawJSON(servers)
		return nil
	})
}

// ListMCPServers returns the configured servers sorted by name.
func (s *Store) ListMCPServers() ([]MCPServerInfo, error) {
	cfg, err := s.LoadMCP()
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(cfg.Servers))
	for name := range cfg.Servers {
		names = append(names, name)
	}
	sort.Slice(names, func(i, j int) bool {
		return strings.ToLower(names[i]) < strings.ToLower(names[j])
	})
	var out []MCPServerInfo
	for _, name := range names {
		srv := cfg.Servers[name]
		if srv == nil {
			continue
		}
		enabled := true
		if srv.Enabled != nil {
			enabled = *srv.Enabled
		}
		exposure := srv.Exposure
		if exposure == "" {
			exposure = ExposureCodemode
		}
		transport := ""
		switch {
		case srv.URL != "":
			transport = "http"
		case srv.Command != "":
			transport = "stdio"
		}
		out = append(out, MCPServerInfo{
			Name:              name,
			Enabled:           enabled,
			Exposure:          exposure,
			Description:       srv.Description,
			Transport:         transport,
			URL:               srv.URL,
			Command:           srv.Command,
			ToolExposureCount: len(srv.ToolExposure),
		})
	}
	return out, nil
}

// ApplyUnifiedMCPExposure records the desktop-wide exposure preference and
// applies it to every server in mcp.json.
func (s *Store) ApplyUnifiedMCPExposure(exposure string) error {
	mode, err := NormalizeMCPExposure(exposure)
	if err != nil {
		return err
	}
	settings, err := s.LoadDesktopSettings()
	if err != nil {
		return err
	}
	settings.MCPExposure = mode
	if err := s.SaveDesktopSettings(settings); err != nil {
		return err
	}
	return s.SetMCPExposure(mode)
}

// ---------------------------------------------------------------------------
// settings.json resource lists (read only)
// ---------------------------------------------------------------------------

func (s *Store) resourceEntries(key string) ([]string, error) {
	data, err := readFileMaybe(s.SettingsPath())
	if err != nil || len(bytes.TrimSpace(data)) == 0 {
		return nil, err
	}
	root, err := decodeJSONObject(data)
	if err != nil {
		return nil, err
	}
	raw, ok := root[key]
	if !ok {
		return nil, nil
	}
	var entries []string
	if err := json.Unmarshal(raw, &entries); err != nil {
		return nil, err
	}
	return entries, nil
}

func resourcePathMatches(pattern, rel, abs string) bool {
	pattern = strings.TrimSpace(pattern)
	if pattern == "" {
		return false
	}
	pattern = filepath.ToSlash(strings.TrimPrefix(pattern, "./"))
	rel = filepath.ToSlash(rel)
	abs = filepath.ToSlash(abs)
	if strings.EqualFold(pattern, rel) || strings.EqualFold(pattern, abs) {
		return true
	}
	lowerPattern := strings.ToLower(pattern)
	lowerRel := strings.ToLower(rel)
	if ok, err := path.Match(lowerPattern, lowerRel); err == nil && ok {
		return true
	}
	prefix := strings.TrimSuffix(lowerPattern, "/") + "/"
	if strings.HasPrefix(lowerRel, prefix) {
		return true
	}
	return false
}

func resourceEnabled(rel, abs string, entries []string) bool {
	enabled := true
	for _, entry := range entries {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		op := entry[0]
		pattern := strings.TrimSpace(entry[1:])
		if !resourcePathMatches(pattern, rel, abs) {
			continue
		}
		switch op {
		case '-', '!':
			enabled = false
		case '+':
			enabled = true
		}
	}
	return enabled
}

// ---------------------------------------------------------------------------
// extensions enumeration
// ---------------------------------------------------------------------------

// ExtensionInfo describes one discovered pi extension.
type ExtensionInfo struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	Kind    string `json:"kind"`
	Scope   string `json:"scope"`
	Enabled bool   `json:"enabled"`
}

func isExtensionFile(name string) bool {
	lower := strings.ToLower(name)
	if strings.Contains(lower, ".bak") {
		return false
	}
	switch filepath.Ext(lower) {
	case ".ts", ".js", ".mjs", ".cjs", ".mts", ".cts", ".tsx", ".jsx":
		return true
	}
	return false
}

func hasExtensionIndex(dir string) bool {
	for _, name := range []string{"index.ts", "index.js", "index.mjs", "index.cjs", "index.mts", "index.cts"} {
		if info, err := os.Stat(filepath.Join(dir, name)); err == nil && !info.IsDir() {
			return true
		}
	}
	data, err := os.ReadFile(filepath.Join(dir, "package.json"))
	if err != nil {
		return false
	}
	var manifest struct {
		Pi struct {
			Extensions []string `json:"extensions"`
		} `json:"pi"`
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		return false
	}
	return len(manifest.Pi.Extensions) > 0
}

// ListExtensions enumerates <agent-dir>/extensions. Files ending in .bak and
// directories without an index file or pi.extensions manifest are skipped.
// Exclusion rules from settings.json are reflected in Enabled.
func (s *Store) ListExtensions() ([]ExtensionInfo, error) {
	dir := s.ExtensionsDir()
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return []ExtensionInfo{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read extensions directory: %w", err)
	}
	settingsEntries, err := s.resourceEntries("extensions")
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	var out []ExtensionInfo
	for _, entry := range entries {
		full := filepath.Join(dir, entry.Name())
		info, statErr := os.Stat(full)
		if statErr != nil {
			continue
		}
		kind := ""
		switch {
		case info.IsDir():
			if !hasExtensionIndex(full) {
				continue
			}
			kind = "directory"
		case isExtensionFile(entry.Name()):
			kind = "file"
		default:
			continue
		}
		name := entry.Name()
		if kind == "file" {
			name = strings.TrimSuffix(name, filepath.Ext(name))
		}
		rel, relErr := filepath.Rel(s.Dir, full)
		if relErr != nil {
			rel = full
		}
		out = append(out, ExtensionInfo{
			Name:    name,
			Path:    full,
			Kind:    kind,
			Scope:   "global",
			Enabled: resourceEnabled(rel, full, settingsEntries),
		})
	}
	sort.Slice(out, func(i, j int) bool {
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return out, nil
}

// ---------------------------------------------------------------------------
// skills enumeration
// ---------------------------------------------------------------------------

// SkillInfo describes one discovered pi skill.
type SkillInfo struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Path        string `json:"path"`
	Dir         string `json:"dir"`
	Scope       string `json:"scope"`
	Enabled     bool   `json:"enabled"`
}

func findSkillFiles(root string) []string {
	var files []string
	_ = filepath.WalkDir(root, func(p string, entry fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if !entry.IsDir() {
			return nil
		}
		name := entry.Name()
		if p != root && (name == ".git" || name == "node_modules") {
			return filepath.SkipDir
		}
		if info, statErr := os.Stat(filepath.Join(p, "SKILL.md")); statErr == nil && !info.IsDir() {
			files = append(files, filepath.Join(p, "SKILL.md"))
			return filepath.SkipDir
		}
		return nil
	})
	return files
}

func splitYAMLField(line string) (string, string, bool) {
	idx := strings.Index(line, ":")
	if idx <= 0 {
		return "", "", false
	}
	key := strings.TrimSpace(line[:idx])
	value := strings.TrimSpace(line[idx+1:])
	if key == "" {
		return "", "", false
	}
	return key, value, true
}

func unquoteYAML(value string) string {
	value = strings.TrimSpace(value)
	if len(value) >= 2 {
		if (value[0] == '"' && value[len(value)-1] == '"') || (value[0] == '\'' && value[len(value)-1] == '\'') {
			if unquoted, err := strconv.Unquote(value); err == nil {
				return unquoted
			}
			return value[1 : len(value)-1]
		}
	}
	if idx := strings.Index(value, " #"); idx >= 0 {
		value = strings.TrimSpace(value[:idx])
	}
	return value
}

func firstSkillParagraph(lines []string) string {
	var paragraph []string
	inBlock := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if !inBlock {
			if trimmed == "" || strings.HasPrefix(trimmed, "#") || trimmed == "---" {
				continue
			}
			inBlock = true
		}
		if trimmed == "" && len(paragraph) > 0 {
			break
		}
		if trimmed != "" {
			paragraph = append(paragraph, trimmed)
		}
	}
	text := strings.Join(paragraph, " ")
	if len(text) > 300 {
		text = text[:300]
	}
	return text
}

func parseSkillMarkdown(filePath string) (string, string) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return "", ""
	}
	text := strings.TrimPrefix(string(data), "\ufeff")
	lines := strings.Split(text, "\n")
	if len(lines) == 0 {
		return "", ""
	}
	if strings.TrimSpace(lines[0]) != "---" {
		return "", firstSkillParagraph(lines)
	}
	end := -1
	for i := 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "---" {
			end = i
			break
		}
	}
	if end < 0 {
		return "", firstSkillParagraph(lines)
	}
	var name, description string
	var descriptionBlock []string
	inBlock := false
	for i := 1; i < end; i++ {
		line := lines[i]
		if inBlock {
			if strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t") {
				descriptionBlock = append(descriptionBlock, strings.TrimSpace(line))
				continue
			}
			inBlock = false
		}
		key, value, ok := splitYAMLField(line)
		if !ok {
			continue
		}
		switch key {
		case "name":
			name = unquoteYAML(value)
		case "description":
			switch value {
			case "|", ">", "|-", ">-", "|+", ">+":
				inBlock = true
				descriptionBlock = nil
			default:
				description = unquoteYAML(value)
			}
		}
	}
	if description == "" && len(descriptionBlock) > 0 {
		description = strings.Join(descriptionBlock, " ")
	}
	if description == "" {
		description = firstSkillParagraph(lines[end+1:])
	}
	return name, description
}

// ListSkills enumerates <agent-dir>/skills. Directories are searched
// recursively for SKILL.md; standalone Markdown skills are also recognized.
func (s *Store) ListSkills() ([]SkillInfo, error) {
	dir := s.SkillsDir()
	scanDirs := []string{dir, filepath.Join(dir, "magpie-skills", ".skills")}
	if defaultDir, derr := DefaultAgentDir(); derr == nil && strings.EqualFold(filepath.Clean(s.Dir), filepath.Clean(defaultDir)) {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			scanDirs = append(scanDirs, filepath.Join(home, ".agents", "skills"))
		}
	}
	settingsEntries, err := s.resourceEntries("skills")
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	var out []SkillInfo
	seen := map[string]bool{}
	seenName := map[string]bool{}
	for _, baseDir := range scanDirs {
		entries, readErr := os.ReadDir(baseDir)
		if readErr != nil {
			continue
		}
		for _, entry := range entries {
			full := filepath.Join(baseDir, entry.Name())
			info, statErr := os.Stat(full)
			if statErr != nil {
				continue
			}
			if !info.IsDir() {
				if strings.EqualFold(filepath.Ext(entry.Name()), ".md") {
					name, description := parseSkillMarkdown(full)
					if name == "" {
						name = strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name()))
					}
					key := strings.ToLower(strings.TrimSpace(name))
					if seenName[key] {
						continue
					}
					seenName[key] = true
					rel, _ := filepath.Rel(s.Dir, full)
					out = append(out, SkillInfo{
						Name:        name,
						Description: description,
						Path:        full,
						Dir:         baseDir,
						Scope:       "global",
						Enabled:     resourceEnabled(rel, full, settingsEntries),
					})
				}
				continue
			}
			resolved, resolveErr := filepath.EvalSymlinks(full)
			if resolveErr != nil {
				resolved = full
			}
			for _, skillFile := range findSkillFiles(resolved) {
				if seen[skillFile] {
					continue
				}
				seen[skillFile] = true
				name, description := parseSkillMarkdown(skillFile)
				skillDir := filepath.Dir(skillFile)
				if name == "" {
					name = filepath.Base(skillDir)
				}
				key := strings.ToLower(strings.TrimSpace(name))
				if seenName[key] {
					continue
				}
				seenName[key] = true
				displayDir := full
				displayPath := full
				if rel, relErr := filepath.Rel(resolved, skillDir); relErr == nil && rel != "." {
					displayDir = filepath.Join(full, rel)
					displayPath = filepath.Join(displayDir, "SKILL.md")
				} else {
					displayPath = filepath.Join(full, "SKILL.md")
				}
				rel, _ := filepath.Rel(s.Dir, displayDir)
				out = append(out, SkillInfo{
					Name:        name,
					Description: description,
					Path:        displayPath,
					Dir:         displayDir,
					Scope:       "global",
					Enabled:     resourceEnabled(rel, displayDir, settingsEntries),
				})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return out, nil
}

// ---------------------------------------------------------------------------
// desktop-settings.json
// ---------------------------------------------------------------------------

// DesktopSettings is the desktop-only preference file. It is intentionally
// separate from pi's settings.json.
type DesktopSettings struct {
	Theme         string `json:"theme"`
	Language      string `json:"language"`
	ToolPreset    string `json:"toolPreset"`
	Codemode      bool   `json:"codemode"`
	MCPExposure   string `json:"mcpExposure"`
	MemlogEnabled bool   `json:"memlogEnabled"`
	MemlogDataDir string `json:"memlogDataDir,omitempty"`
	// MemlogExe optionally pins the memlog binary location. When empty the
	// executable is auto-detected (MEMLOG_EXE env, next to pi-desktop.exe,
	// or PATH).
	MemlogExe string `json:"memlogExe,omitempty"`
	// PrivacyRedact toggles the local privacy-redaction switch shown in the
	// composer settings. Persisted so the toggle survives restarts.
	PrivacyRedact bool `json:"privacyRedact"`
	// WorktreeEnabled toggles per-session Git worktree isolation in the UI.
	WorktreeEnabled bool `json:"worktreeEnabled"`
	// AuthModeIndex mirrors the composer auth-mode picker (0 = always allow).
	AuthModeIndex  int               `json:"authModeIndex"`
	Shortcuts      map[string]string `json:"shortcuts"`
	SparkleEnabled bool              `json:"sparkleEnabled"`
	AutoUpdate     bool              `json:"autoUpdate"`
}

// DefaultDesktopSettings returns the built-in default preferences.
func DefaultDesktopSettings() *DesktopSettings {
	return &DesktopSettings{
		Theme:          ThemeLight,
		Language:       LanguageChinese,
		ToolPreset:     ToolPresetDefault,
		Codemode:       true,
		MCPExposure:    ExposureCodemode,
		MemlogEnabled:  true,
		PrivacyRedact:  true,
		Shortcuts:      DefaultShortcuts(),
		SparkleEnabled: true,
		AutoUpdate:     true,
	}
}

func (d *DesktopSettings) UnmarshalJSON(data []byte) error {
	type wire struct {
		Theme           *string           `json:"theme"`
		Language        *string           `json:"language"`
		ToolPreset      *string           `json:"toolPreset"`
		Codemode        *bool             `json:"codemode"`
		CodemodeEnabled *bool             `json:"codemodeEnabled"`
		MCPExposure     *string           `json:"mcpExposure"`
		MemlogEnabled   *bool             `json:"memlogEnabled"`
		Memlog          *bool             `json:"memlog"`
		MemlogDataDir   *string           `json:"memlogDataDir"`
		MemlogExe       *string           `json:"memlogExe"`
		PrivacyRedact   *bool             `json:"privacyRedact"`
		WorktreeEnabled *bool             `json:"worktreeEnabled"`
		AuthModeIndex   *int              `json:"authModeIndex"`
		Shortcuts       map[string]string `json:"shortcuts"`
		SparkleEnabled  *bool             `json:"sparkleEnabled"`
		AutoUpdate      *bool             `json:"autoUpdate"`
	}
	var w wire
	if err := json.Unmarshal(data, &w); err != nil {
		return err
	}
	settings := DefaultDesktopSettings()
	if w.Theme != nil {
		settings.Theme = *w.Theme
	}
	if w.Language != nil {
		settings.Language = *w.Language
	}
	if w.ToolPreset != nil {
		settings.ToolPreset = *w.ToolPreset
	}
	if w.Codemode != nil {
		settings.Codemode = *w.Codemode
	} else if w.CodemodeEnabled != nil {
		settings.Codemode = *w.CodemodeEnabled
	}
	if w.MCPExposure != nil {
		settings.MCPExposure = *w.MCPExposure
	}
	if w.MemlogEnabled != nil {
		settings.MemlogEnabled = *w.MemlogEnabled
	} else if w.Memlog != nil {
		settings.MemlogEnabled = *w.Memlog
	}
	if w.MemlogDataDir != nil {
		settings.MemlogDataDir = *w.MemlogDataDir
	}
	if w.MemlogExe != nil {
		settings.MemlogExe = *w.MemlogExe
	}
	if w.PrivacyRedact != nil {
		settings.PrivacyRedact = *w.PrivacyRedact
	}
	if w.WorktreeEnabled != nil {
		settings.WorktreeEnabled = *w.WorktreeEnabled
	}
	if w.AuthModeIndex != nil {
		index := *w.AuthModeIndex
		if index < 0 {
			index = 0
		}
		settings.AuthModeIndex = index
	}
	if w.Shortcuts != nil {
		settings.Shortcuts = w.Shortcuts
	}
	if w.SparkleEnabled != nil {
		settings.SparkleEnabled = *w.SparkleEnabled
	}
	if w.AutoUpdate != nil {
		settings.AutoUpdate = *w.AutoUpdate
	}
	*d = *settings
	return nil
}

// Normalize repairs missing or invalid desktop preferences in place and keeps
// exactly the seven supported shortcut actions.
func (d *DesktopSettings) Normalize() {
	if d == nil {
		return
	}
	d.Theme = NormalizeTheme(d.Theme)
	d.Language = NormalizeLanguage(d.Language)
	d.ToolPreset = NormalizeToolPreset(d.ToolPreset)
	if mode, err := NormalizeMCPExposure(d.MCPExposure); err == nil {
		d.MCPExposure = mode
	} else {
		d.MCPExposure = ExposureCodemode
	}
	normalized := DefaultShortcuts()
	for id, keys := range d.Shortcuts {
		if _, ok := normalized[id]; !ok {
			continue
		}
		keys = strings.TrimSpace(keys)
		if keys != "" {
			normalized[id] = keys
		}
	}
	d.Shortcuts = normalized
}

// LoadDesktopSettings reads desktop-settings.json. Missing values fall back to
// defaults, so older or partially written files remain usable.
func (s *Store) LoadDesktopSettings() (*DesktopSettings, error) {
	lock := lockFor(s.DesktopSettingsPath())
	lock.Lock()
	defer lock.Unlock()
	return s.loadDesktopSettingsUnlocked()
}

func (s *Store) loadDesktopSettingsUnlocked() (*DesktopSettings, error) {
	data, err := readFileMaybe(s.DesktopSettingsPath())
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", s.DesktopSettingsPath(), err)
	}
	settings := DefaultDesktopSettings()
	if len(bytes.TrimSpace(data)) > 0 {
		if err := json.Unmarshal(data, settings); err != nil {
			return nil, fmt.Errorf("parse %s: %w", s.DesktopSettingsPath(), err)
		}
	}
	settings.Normalize()
	if strings.TrimSpace(settings.MemlogDataDir) == "" {
		settings.MemlogDataDir = s.MemlogDataDir()
	}
	return settings, nil
}

// SaveDesktopSettings writes desktop-settings.json atomically.
func (s *Store) SaveDesktopSettings(settings *DesktopSettings) error {
	lock := lockFor(s.DesktopSettingsPath())
	lock.Lock()
	defer lock.Unlock()
	return s.saveDesktopSettingsUnlocked(settings)
}

func (s *Store) saveDesktopSettingsUnlocked(settings *DesktopSettings) error {
	if settings == nil {
		return errors.New("desktop settings are nil")
	}
	settings.Normalize()
	if strings.TrimSpace(settings.MemlogDataDir) == "" {
		settings.MemlogDataDir = s.MemlogDataDir()
	}
	data, err := marshalJSONIndent(settings)
	if err != nil {
		return fmt.Errorf("encode %s: %w", s.DesktopSettingsPath(), err)
	}
	return writeFileAtomic(s.DesktopSettingsPath(), data)
}

// UpdateDesktopSettings loads, mutates, and saves the desktop preferences.
// When the effective MCP exposure changes, mcp.json is updated first; a
// failure there aborts the settings write so both files stay consistent.
func (s *Store) UpdateDesktopSettings(mutate func(*DesktopSettings) error) (*DesktopSettings, error) {
	lock := lockFor(s.DesktopSettingsPath())
	lock.Lock()
	defer lock.Unlock()
	settings, err := s.loadDesktopSettingsUnlocked()
	if err != nil {
		return nil, err
	}
	previousMCPExposure := settings.MCPExposure
	if mutate != nil {
		if err := mutate(settings); err != nil {
			return nil, err
		}
	}
	settings.Normalize()
	if settings.MCPExposure != previousMCPExposure {
		if err := s.SetMCPExposure(settings.MCPExposure); err != nil {
			return nil, fmt.Errorf("apply MCP exposure: %w", err)
		}
	}
	if err := s.saveDesktopSettingsUnlocked(settings); err != nil {
		if settings.MCPExposure != previousMCPExposure {
			if rollbackErr := s.SetMCPExposure(previousMCPExposure); rollbackErr != nil {
				return nil, fmt.Errorf("save desktop settings: %w (rollback MCP exposure: %v)", err, rollbackErr)
			}
		}
		return nil, err
	}
	return settings, nil
}

// ---------------------------------------------------------------------------
// trust.json (ProjectTrustStore)
// ---------------------------------------------------------------------------

// ProjectTrustStore persists project trust decisions in trust.json.
type ProjectTrustStore struct {
	Path string
}

// NewProjectTrustStore creates a trust store under agentDir.
func NewProjectTrustStore(agentDir string) *ProjectTrustStore {
	store := NewStore(agentDir)
	return &ProjectTrustStore{Path: store.TrustPath()}
}

func canonicalProjectPath(p string) (string, error) {
	if strings.TrimSpace(p) == "" {
		return "", errors.New("project path is required")
	}
	abs, err := filepath.Abs(expandTilde(p))
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		abs = resolved
	}
	return filepath.Clean(abs), nil
}

func (t *ProjectTrustStore) load() (map[string]json.RawMessage, error) {
	data, err := readFileMaybe(t.Path)
	if err != nil {
		return nil, err
	}
	return decodeJSONObject(data)
}

// Lookup returns a saved trust decision for cwd or one of its parents.
func (t *ProjectTrustStore) Lookup(cwd string) (trusted bool, found bool, err error) {
	target, err := canonicalProjectPath(cwd)
	if err != nil {
		return false, false, err
	}
	data, err := t.load()
	if err != nil {
		return false, false, err
	}
	for {
		for key, raw := range data {
			if !strings.EqualFold(filepath.Clean(key), target) {
				continue
			}
			var value *bool
			if err := json.Unmarshal(raw, &value); err != nil {
				continue
			}
			if value != nil {
				return *value, true, nil
			}
		}
		parent := filepath.Dir(target)
		if parent == target {
			break
		}
		target = parent
	}
	return false, false, nil
}

// Get is Lookup without the error return.
func (t *ProjectTrustStore) Get(cwd string) (trusted bool, found bool) {
	trusted, found, _ = t.Lookup(cwd)
	return trusted, found
}

// Set saves a trust decision for cwd.
func (t *ProjectTrustStore) Set(cwd string, trusted bool) error {
	target, err := canonicalProjectPath(cwd)
	if err != nil {
		return err
	}
	lock := lockFor(t.Path)
	lock.Lock()
	defer lock.Unlock()
	data, err := t.load()
	if err != nil {
		return fmt.Errorf("read %s: %w", t.Path, err)
	}
	for key := range data {
		if strings.EqualFold(filepath.Clean(key), target) && key != target {
			delete(data, key)
		}
	}
	data[target] = mustRawJSON(trusted)
	return writeJSONObject(t.Path, data)
}

// Remove deletes a saved trust decision for cwd.
func (t *ProjectTrustStore) Remove(cwd string) error {
	target, err := canonicalProjectPath(cwd)
	if err != nil {
		return err
	}
	lock := lockFor(t.Path)
	lock.Lock()
	defer lock.Unlock()
	data, err := t.load()
	if err != nil {
		return fmt.Errorf("read %s: %w", t.Path, err)
	}
	for key := range data {
		if strings.EqualFold(filepath.Clean(key), target) {
			delete(data, key)
		}
	}
	return writeJSONObject(t.Path, data)
}

// Entries returns a copy of every saved trust decision.
func (t *ProjectTrustStore) Entries() (map[string]bool, error) {
	data, err := t.load()
	if err != nil {
		return nil, err
	}
	out := make(map[string]bool, len(data))
	for key, raw := range data {
		var value *bool
		if err := json.Unmarshal(raw, &value); err != nil || value == nil {
			continue
		}
		out[key] = *value
	}
	return out, nil
}

// ProjectTrust returns the trust store for this configuration directory.
func (s *Store) ProjectTrust() *ProjectTrustStore {
	return &ProjectTrustStore{Path: s.TrustPath()}
}

func (s *Store) GetProjectTrust(cwd string) (bool, bool, error) {
	return s.ProjectTrust().Lookup(cwd)
}

func (s *Store) SetProjectTrust(cwd string, trusted bool) error {
	return s.ProjectTrust().Set(cwd, trusted)
}

// ---------------------------------------------------------------------------
// Package-level convenience API (uses the default agent directory)
// ---------------------------------------------------------------------------

func LoadModels() (*ModelsFile, error) {
	store, err := DefaultStore()
	if err != nil {
		return nil, err
	}
	return store.LoadModels()
}

func SaveModels(models *ModelsFile) error {
	store, err := DefaultStore()
	if err != nil {
		return err
	}
	return store.SaveModels(models)
}

func AddModel(provider string, model ModelConfig, providerDefaults ...ProviderConfig) error {
	store, err := DefaultStore()
	if err != nil {
		return err
	}
	return store.AddModel(provider, model, providerDefaults...)
}

func UpdateModel(provider, modelID string, model ModelConfig) error {
	store, err := DefaultStore()
	if err != nil {
		return err
	}
	return store.UpdateModel(provider, modelID, model)
}

func DeleteModel(provider, modelID string) error {
	store, err := DefaultStore()
	if err != nil {
		return err
	}
	return store.DeleteModel(provider, modelID)
}

func ListModels() ([]ModelInfo, error) {
	store, err := DefaultStore()
	if err != nil {
		return nil, err
	}
	return store.ListModels()
}

func LoadMCP() (*MCPConfig, error) {
	store, err := DefaultStore()
	if err != nil {
		return nil, err
	}
	return store.LoadMCP()
}

func SaveMCP(cfg *MCPConfig) error {
	store, err := DefaultStore()
	if err != nil {
		return err
	}
	return store.SaveMCP(cfg)
}

func SetMCPExposure(exposure string) error {
	store, err := DefaultStore()
	if err != nil {
		return err
	}
	return store.SetMCPExposure(exposure)
}

func ListMCPServers() ([]MCPServerInfo, error) {
	store, err := DefaultStore()
	if err != nil {
		return nil, err
	}
	return store.ListMCPServers()
}

func ListExtensions() ([]ExtensionInfo, error) {
	store, err := DefaultStore()
	if err != nil {
		return nil, err
	}
	return store.ListExtensions()
}

func ListSkills() ([]SkillInfo, error) {
	store, err := DefaultStore()
	if err != nil {
		return nil, err
	}
	return store.ListSkills()
}

func LoadDesktopSettings() (*DesktopSettings, error) {
	store, err := DefaultStore()
	if err != nil {
		return nil, err
	}
	return store.LoadDesktopSettings()
}

func SaveDesktopSettings(settings *DesktopSettings) error {
	store, err := DefaultStore()
	if err != nil {
		return err
	}
	return store.SaveDesktopSettings(settings)
}

func ApplyUnifiedMCPExposure(exposure string) error {
	store, err := DefaultStore()
	if err != nil {
		return err
	}
	return store.ApplyUnifiedMCPExposure(exposure)
}
