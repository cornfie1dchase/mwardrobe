package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"mwardrobe/internal/model"
)

type magpieGatewayInfo struct {
	Addr    string `json:"addr"`
	PID     int    `json:"pid"`
	Serves  string `json:"serves"`
	Version string `json:"version"`
}

type openAIModelsResp struct {
	Data []struct {
		ID          string `json:"id"`
		DisplayName string `json:"display_name"`
		MagpieLabel string `json:"magpie_label"`
		OwnedBy     string `json:"owned_by"`
		Modalities  *struct {
			Input []string `json:"input"`
		} `json:"modalities"`
	} `json:"data"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

type ollamaTagsResp struct {
	Models []struct {
		Name    string `json:"name"`
		Details struct {
			Family   string   `json:"family"`
			Families []string `json:"families"`
		} `json:"details"`
	} `json:"models"`
}

// DiscoverLocalProviders scans local AI gateways (Magpie, Ollama, LM Studio) and common env vars.
func (e *Engine) DiscoverLocalProviders(ctx context.Context) []model.DiscoveredAIProvider {
	probeClient := &http.Client{Timeout: 2500 * time.Millisecond}
	var found []model.DiscoveredAIProvider

	if mp, ok := discoverMagpie(ctx, probeClient); ok {
		found = append(found, mp)
	}
	if ol, ok := discoverOllama(ctx, probeClient); ok {
		found = append(found, ol)
	}
	if lm, ok := discoverLMStudio(ctx, probeClient); ok {
		found = append(found, lm)
	}
	found = append(found, discoverEnvProviders()...)
	return found
}

// FetchModels queries GET {endpoint}/models on any OpenAI-compatible provider.
func (e *Engine) FetchModels(ctx context.Context, endpoint, apiKey string) ([]model.AIModelOption, error) {
	ep := strings.TrimRight(strings.TrimSpace(endpoint), "/")
	if ep == "" {
		return nil, errors.New("请先填写 API Endpoint")
	}
	ep = strings.TrimSuffix(ep, "/chat/completions")
	modelsURL := ep + "/models"

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, modelsURL, nil)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(apiKey) != "" {
		req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(apiKey))
	}

	client := e.Client
	if client == nil {
		client = &http.Client{Timeout: 12 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("拉取模型列表失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	var parsed openAIModelsResp
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, fmt.Errorf("解析模型列表失败: %w", err)
	}
	if resp.StatusCode >= 300 {
		if parsed.Error != nil && parsed.Error.Message != "" {
			return nil, errors.New(parsed.Error.Message)
		}
		return nil, fmt.Errorf("HTTP %d: 无法拉取模型列表", resp.StatusCode)
	}

	out := make([]model.AIModelOption, 0, len(parsed.Data))
	seen := make(map[string]bool, len(parsed.Data))
	for _, m := range parsed.Data {
		id := strings.TrimSpace(m.ID)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		label := strings.TrimSpace(m.MagpieLabel)
		if label == "" {
			label = strings.TrimSpace(m.DisplayName)
		}
		if label == "" {
			label = id
		}
		vision := supportsVisionFromMeta(id, m.Modalities)
		out = append(out, model.AIModelOption{
			ID:             id,
			Label:          label,
			OwnedBy:        m.OwnedBy,
			SupportsVision: vision,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].SupportsVision != out[j].SupportsVision {
			return out[i].SupportsVision
		}
		return strings.ToLower(out[i].Label) < strings.ToLower(out[j].Label)
	})
	return out, nil
}

func discoverMagpie(ctx context.Context, client *http.Client) (model.DiscoveredAIProvider, bool) {
	home, _ := os.UserHomeDir()
	var ports []string
	var version string

	configPaths := []string{
		filepath.Join(home, ".config", "magpie", "gateway.json"),
		filepath.Join(home, "Library", "Application Support", "magpie", "gateway.json"),
	}
	for _, p := range configPaths {
		raw, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		var info magpieGatewayInfo
		if json.Unmarshal(raw, &info) == nil {
			if port := extractPort(info.Addr); port != "" {
				ports = append(ports, port)
			}
			if info.Version != "" {
				version = info.Version
			}
		}
	}
	ports = append(ports, "3425")

	tried := map[string]bool{}
	for _, port := range ports {
		if port == "" || tried[port] {
			continue
		}
		tried[port] = true
		endpoint := fmt.Sprintf("http://127.0.0.1:%s/v1", port)
		models, err := (&Engine{Client: client}).FetchModels(ctx, endpoint, "")
		if err != nil || len(models) == 0 {
			continue
		}
		rec := pickRecommendedModel(models)
		desc := fmt.Sprintf("已检测到本机 Magpie 网关（%d 个可用模型，免填 API Key）", len(models))
		if version != "" {
			desc = fmt.Sprintf("已检测到本机 Magpie v%s（%d 个可用模型，免填 API Key）", version, len(models))
		}
		return model.DiscoveredAIProvider{
			ID:               "magpie",
			Kind:             "magpie",
			Name:             "Magpie 本地网关",
			Description:      desc,
			Endpoint:         endpoint,
			RequiresKey:      false,
			RecommendedModel: rec.ID,
			UseVision:        rec.SupportsVision,
			Version:          version,
			Models:           models,
		}, true
	}
	return model.DiscoveredAIProvider{}, false
}

func discoverOllama(ctx context.Context, client *http.Client) (model.DiscoveredAIProvider, bool) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://127.0.0.1:11434/api/tags", nil)
	if err != nil {
		return model.DiscoveredAIProvider{}, false
	}
	resp, err := client.Do(req)
	if err != nil {
		return model.DiscoveredAIProvider{}, false
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return model.DiscoveredAIProvider{}, false
	}
	var parsed ollamaTagsResp
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&parsed); err != nil || len(parsed.Models) == 0 {
		return model.DiscoveredAIProvider{}, false
	}
	models := make([]model.AIModelOption, 0, len(parsed.Models))
	for _, m := range parsed.Models {
		if strings.TrimSpace(m.Name) == "" {
			continue
		}
		vision := guessVisionByName(m.Name)
		for _, fam := range m.Details.Families {
			if strings.Contains(strings.ToLower(fam), "clip") || strings.Contains(strings.ToLower(fam), "vision") {
				vision = true
			}
		}
		models = append(models, model.AIModelOption{
			ID:             m.Name,
			Label:          m.Name,
			OwnedBy:        "ollama",
			SupportsVision: vision,
		})
	}
	if len(models) == 0 {
		return model.DiscoveredAIProvider{}, false
	}
	rec := pickRecommendedModel(models)
	return model.DiscoveredAIProvider{
		ID:               "ollama",
		Kind:             "ollama",
		Name:             "本地 Ollama",
		Description:      fmt.Sprintf("已检测到本机 Ollama（%d 个已安装模型，完全离线）", len(models)),
		Endpoint:         "http://127.0.0.1:11434/v1",
		RequiresKey:      false,
		RecommendedModel: rec.ID,
		UseVision:        rec.SupportsVision,
		Models:           models,
	}, true
}

func discoverLMStudio(ctx context.Context, client *http.Client) (model.DiscoveredAIProvider, bool) {
	endpoint := "http://127.0.0.1:1234/v1"
	models, err := (&Engine{Client: client}).FetchModels(ctx, endpoint, "")
	if err != nil || len(models) == 0 {
		return model.DiscoveredAIProvider{}, false
	}
	rec := pickRecommendedModel(models)
	return model.DiscoveredAIProvider{
		ID:               "lmstudio",
		Kind:             "lmstudio",
		Name:             "LM Studio",
		Description:      fmt.Sprintf("已检测到本机 LM Studio（%d 个已加载模型）", len(models)),
		Endpoint:         endpoint,
		RequiresKey:      false,
		RecommendedModel: rec.ID,
		UseVision:        rec.SupportsVision,
		Models:           models,
	}, true
}

type envProviderSpec struct {
	id        string
	envVar    string
	name      string
	endpoint  string
	model     string
	useVision bool
}

var knownEnvSpecs = []envProviderSpec{
	{id: "env-openai", envVar: "OPENAI_API_KEY", name: "OpenAI (环境变量)", endpoint: "https://api.openai.com/v1", model: "gpt-4o-mini", useVision: true},
	{id: "env-dashscope", envVar: "DASHSCOPE_API_KEY", name: "通义千问 DashScope (环境变量)", endpoint: "https://dashscope.aliyuncs.com/compatible-mode/v1", model: "qwen-vl-plus", useVision: true},
	{id: "env-deepseek", envVar: "DEEPSEEK_API_KEY", name: "DeepSeek (环境变量)", endpoint: "https://api.deepseek.com/v1", model: "deepseek-chat", useVision: false},
	{id: "env-openrouter", envVar: "OPENROUTER_API_KEY", name: "OpenRouter (环境变量)", endpoint: "https://openrouter.ai/api/v1", model: "openai/gpt-4o-mini", useVision: true},
	{id: "env-siliconflow", envVar: "SILICONFLOW_API_KEY", name: "SiliconFlow (环境变量)", endpoint: "https://api.siliconflow.cn/v1", model: "Qwen/Qwen2.5-VL-72B-Instruct", useVision: true},
}

func discoverEnvProviders() []model.DiscoveredAIProvider {
	var out []model.DiscoveredAIProvider
	for _, spec := range knownEnvSpecs {
		val := strings.TrimSpace(os.Getenv(spec.envVar))
		if val == "" {
			continue
		}
		out = append(out, model.DiscoveredAIProvider{
			ID:               spec.id,
			Kind:             "env",
			Name:             spec.name,
			Description:      fmt.Sprintf("已检测到本机环境变量 %s（点击一键导入至系统钥匙串）", spec.envVar),
			Endpoint:         spec.endpoint,
			RequiresKey:      true,
			EnvVar:           spec.envVar,
			KeyMasked:        maskKeyBrief(val),
			RecommendedModel: spec.model,
			UseVision:        spec.useVision,
		})
	}
	return out
}

// ResolveKnownEnvSecret returns the value of an allowlisted AI provider env var.
func ResolveKnownEnvSecret(envVar string) (string, bool) {
	for _, spec := range knownEnvSpecs {
		if spec.envVar == envVar {
			val := strings.TrimSpace(os.Getenv(spec.envVar))
			return val, val != ""
		}
	}
	return "", false
}

func extractPort(addr string) string {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return ""
	}
	if _, port, err := net.SplitHostPort(addr); err == nil && port != "" {
		return port
	}
	if idx := strings.LastIndex(addr, ":"); idx >= 0 && idx+1 < len(addr) {
		return addr[idx+1:]
	}
	return ""
}

func supportsVisionFromMeta(modelID string, mod *struct {
	Input []string `json:"input"`
}) bool {
	if mod != nil {
		for _, in := range mod.Input {
			if strings.EqualFold(in, "image") || strings.EqualFold(in, "vision") {
				return true
			}
		}
		if len(mod.Input) > 0 {
			return false
		}
	}
	return guessVisionByName(modelID)
}

func guessVisionByName(id string) bool {
	low := strings.ToLower(id)
	visionHints := []string{
		"gpt-4o", "gpt-4.1", "gpt-5", "claude", "gemini", "vl", "vision", "llava",
		"minicpm-v", "pixtral", "qwen2.5-vl", "qwen3-vl", "glm-4v", "doubao-vision",
	}
	for _, h := range visionHints {
		if strings.Contains(low, h) {
			return true
		}
	}
	return false
}

func pickRecommendedModel(models []model.AIModelOption) model.AIModelOption {
	if len(models) == 0 {
		return model.AIModelOption{}
	}
	preferred := []string{"gemini", "gpt-4o", "claude", "qwen-vl", "qwen2.5-vl", "vision"}
	for _, p := range preferred {
		for _, m := range models {
			if m.SupportsVision && strings.Contains(strings.ToLower(m.ID), p) {
				return m
			}
		}
	}
	for _, m := range models {
		if m.SupportsVision {
			return m
		}
	}
	return models[0]
}

func maskKeyBrief(s string) string {
	if len(s) <= 8 {
		return "••••"
	}
	return s[:4] + "••••" + s[len(s)-4:]
}
