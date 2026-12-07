package ai

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"mwardrobe/internal/model"
)

// Engine coordinates external OpenAI-compatible multimodal AI styling and local rule-based fallback.
type Engine struct {
	Client *http.Client
}

// NewEngine creates an AI styling engine with the given HTTP client (or a sensible default).
func NewEngine(client *http.Client) *Engine {
	if client == nil {
		client = &http.Client{Timeout: 60 * time.Second}
	}
	return &Engine{Client: client}
}

func newLookID() string {
	var b [6]byte
	_, _ = rand.Read(b[:])
	return "look-" + hex.EncodeToString(b[:])
}

// Generate creates 1..3 outfit plans from the user's wardrobe, body profile, and styling brief.
func (e *Engine) Generate(
	ctx context.Context,
	req model.OutfitGenerateRequest,
	profile model.BodyProfile,
	mannequin model.MannequinModel,
	items []model.GarmentItem,
	cfg model.AIConfig,
	apiKey string,
	mediaDir string,
) (model.OutfitGenerateResult, error) {
	if len(items) == 0 {
		return model.OutfitGenerateResult{}, errors.New("衣橱里还没有单品，请先上传衣服或鞋子（或加载演示衣橱）")
	}
	if req.Count <= 0 {
		req.Count = 3
	}
	if req.Count > 3 {
		req.Count = 3
	}
	if strings.TrimSpace(req.Style) == "" {
		if len(profile.PreferredStyles) > 0 {
			req.Style = profile.PreferredStyles[0]
		} else {
			req.Style = "极简通勤"
		}
	}
	if strings.TrimSpace(req.Occasion) == "" {
		req.Occasion = "日常通勤"
	}
	if req.TemperatureRange == "" {
		req.TemperatureRange = model.TempMild
	}

	canUseRemote := !req.ForceLocal && cfg.Enabled && strings.TrimSpace(cfg.Endpoint) != "" && strings.TrimSpace(cfg.Model) != "" &&
		(strings.TrimSpace(apiKey) != "" || isLocalEndpoint(cfg.Endpoint))

	if canUseRemote {
		outfits, err := e.generateOpenAI(ctx, req, profile, mannequin, items, cfg, apiKey, mediaDir)
		if err == nil && len(outfits) > 0 {
			return model.OutfitGenerateResult{
				Outfits:      outfits,
				EngineSource: model.EngineAILLM,
				ModelName:    cfg.Model,
			}, nil
		}
		if !req.AllowFallback {
			return model.OutfitGenerateResult{}, fmt.Errorf("AI 模型生成失败: %w", err)
		}
		localOutfits := generateLocal(req, profile, mannequin, items)
		return model.OutfitGenerateResult{
			Outfits:        localOutfits,
			EngineSource:   model.EngineLocalRules,
			ModelName:      "本地智能规则引擎",
			FallbackReason: fmt.Sprintf("外部 AI 调用失败（%v），已自动回退至本地智能搭配引擎", err),
		}, nil
	}

	localOutfits := generateLocal(req, profile, mannequin, items)
	reason := ""
	if !req.ForceLocal && !cfg.Enabled {
		reason = "尚未启用外部大模型，当前使用本地智能搭配引擎（可在「设置」中配置 OpenAI / DeepSeek / 通义千问 / Ollama 等 API 升级多模态 AI 搭配）"
	} else if !req.ForceLocal && cfg.Enabled && strings.TrimSpace(apiKey) == "" && !isLocalEndpoint(cfg.Endpoint) {
		reason = "已启用外部 AI 但尚未填写 API Key，当前使用本地智能搭配引擎"
	}
	return model.OutfitGenerateResult{
		Outfits:        localOutfits,
		EngineSource:   model.EngineLocalRules,
		ModelName:      "本地智能规则引擎",
		FallbackReason: reason,
	}, nil
}

func isLocalEndpoint(endpoint string) bool {
	lower := strings.ToLower(endpoint)
	return strings.Contains(lower, "localhost") || strings.Contains(lower, "127.0.0.1") || strings.Contains(lower, "::1")
}

// buildPaletteAndSlots normalizes item IDs against the real wardrobe and derives slots + palette.
func buildPaletteAndSlots(itemIDs []string, lockedIDs []string, byID map[string]model.GarmentItem) ([]string, map[model.GarmentCategory]string, []string) {
	seen := make(map[string]bool)
	ordered := make([]string, 0, len(itemIDs)+len(lockedIDs))
	slots := make(map[model.GarmentCategory]string)

	add := func(id string) {
		if seen[id] {
			return
		}
		it, ok := byID[id]
		if !ok {
			return
		}
		// Keep one garment per slot unless it's accessory
		if _, occupied := slots[it.Category]; occupied && it.Category != model.CategoryAccessory {
			return
		}
		seen[id] = true
		ordered = append(ordered, id)
		slots[it.Category] = id
	}

	for _, id := range lockedIDs {
		add(id)
	}
	for _, id := range itemIDs {
		add(id)
	}

	palette := make([]string, 0, len(ordered))
	for _, id := range ordered {
		if it, ok := byID[id]; ok && it.ColorHex != "" && !slices.Contains(palette, it.ColorHex) {
			palette = append(palette, it.ColorHex)
		}
	}
	return ordered, slots, palette
}
