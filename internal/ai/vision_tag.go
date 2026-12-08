package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"

	"mwardrobe/internal/model"
)

type garmentAnalysisPayload struct {
	Name        string   `json:"name"`
	Category    string   `json:"category"`
	SubCategory string   `json:"subCategory"`
	ColorName   string   `json:"colorName"`
	Seasons     []string `json:"seasons"`
	Styles      []string `json:"styles"`
	Brand       string   `json:"brand"`
	FitNote     string   `json:"fitNote"`
}

// AnalyzeGarmentImage uses a configured vision-capable LLM to infer garment metadata from a local image file.
func (e *Engine) AnalyzeGarmentImage(
	ctx context.Context,
	fullImagePath string,
	hintTitle string,
	cfg model.AIConfig,
	apiKey string,
) (model.GarmentAnalysisResult, error) {
	if !cfg.Enabled || strings.TrimSpace(cfg.Endpoint) == "" || strings.TrimSpace(cfg.Model) == "" {
		return model.GarmentAnalysisResult{}, errors.New("请先在「设置与 AI 模型」中启用并配置 AI 模型")
	}
	if strings.TrimSpace(apiKey) == "" && !isLocalEndpoint(cfg.Endpoint) {
		return model.GarmentAnalysisResult{}, errors.New("当前 AI 提供商缺少 API Key")
	}
	dataURL, ok := encodeVisionThumbnail(fullImagePath)
	if !ok {
		return model.GarmentAnalysisResult{}, errors.New("无法读取该单品图片（仅支持 PNG/JPG/WebP）")
	}

	sysPrompt := `你是一位专业时尚买手与数字衣橱整理师。请仔细观察用户上传的服装/鞋履/配饰图片，输出结构化中文标签 JSON。
严格约束：
1. category 只能是以下 8 个枚举之一：headwear, outerwear, top, bottom, onepiece, shoes, bag, accessory
2. seasons 数组元素只能是以下 4 个枚举之一：spring, summer, autumn, winter
3. styles 最多选 3 个（优先使用：极简、通勤、法式、复古、休闲、街头、轻奢、商务正式、运动、日系叠穿）
4. name 简短优雅，不超过 16 个字（例如「燕麦色羊绒圆领针织衫」）
5. 仅返回合法 JSON，不要附带额外解释：
{
  "name": "单品名称",
  "category": "top",
  "subCategory": "针织衫",
  "colorName": "燕麦色",
  "seasons": ["spring", "autumn"],
  "styles": ["极简", "通勤"],
  "brand": "",
  "fitNote": "简短版型/材质描述（20字以内）"
}`

	userText := "请识别这张单品照片并输出衣橱标签 JSON。"
	if strings.TrimSpace(hintTitle) != "" {
		userText += "\n参考标题/文件名：" + strings.TrimSpace(hintTitle)
	}

	parts := []contentPart{
		{Type: "text", Text: userText},
		{Type: "image_url", ImageURL: &imageURL{URL: dataURL, Detail: "low"}},
	}

	payload := chatRequest{
		Model: cfg.Model,
		Messages: []chatMessage{
			{Role: "system", Content: sysPrompt},
			{Role: "user", Content: parts},
		},
		Temperature:    0.2,
		ResponseFormat: &respFormat{Type: "json_object"},
	}

	raw, err := json.Marshal(payload)
	if err != nil {
		return model.GarmentAnalysisResult{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, chatCompletionsURL(cfg.Endpoint), bytes.NewReader(raw))
	if err != nil {
		return model.GarmentAnalysisResult{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	if strings.TrimSpace(apiKey) != "" {
		req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(apiKey))
	}

	resp, err := e.Client.Do(req)
	if err != nil {
		return model.GarmentAnalysisResult{}, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return model.GarmentAnalysisResult{}, err
	}
	var parsed chatResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return model.GarmentAnalysisResult{}, fmt.Errorf("解析 AI 识图响应失败: %w", err)
	}
	if resp.StatusCode >= 300 {
		if parsed.Error != nil && parsed.Error.Message != "" {
			return model.GarmentAnalysisResult{}, errors.New(parsed.Error.Message)
		}
		return model.GarmentAnalysisResult{}, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	if len(parsed.Choices) == 0 {
		return model.GarmentAnalysisResult{}, errors.New("AI 未返回识别结果")
	}

	jsonStr := extractJSONObject(parsed.Choices[0].Message.Content)
	var out garmentAnalysisPayload
	if err := json.Unmarshal([]byte(jsonStr), &out); err != nil {
		return model.GarmentAnalysisResult{}, fmt.Errorf("解析单品标签 JSON 失败: %w", err)
	}

	cat := normalizeGarmentCategory(out.Category)
	seasons := normalizeSeasons(out.Seasons)
	if len(seasons) == 0 {
		seasons = []model.Season{model.SeasonSpring, model.SeasonAutumn}
	}
	name := strings.TrimSpace(out.Name)
	if name == "" {
		name = strings.TrimSuffix(filepath.Base(fullImagePath), filepath.Ext(fullImagePath))
	}
	return model.GarmentAnalysisResult{
		Name:        name,
		Category:    cat,
		SubCategory: strings.TrimSpace(out.SubCategory),
		ColorName:   strings.TrimSpace(out.ColorName),
		Seasons:     seasons,
		Styles:      out.Styles,
		Brand:       strings.TrimSpace(out.Brand),
		FitNote:     strings.TrimSpace(out.FitNote),
		ModelName:   firstNonEmpty(parsed.Model, cfg.Model),
	}, nil
}

func normalizeGarmentCategory(raw string) model.GarmentCategory {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "headwear":
		return model.CategoryHeadwear
	case "outerwear":
		return model.CategoryOuterwear
	case "top":
		return model.CategoryTop
	case "bottom":
		return model.CategoryBottom
	case "onepiece":
		return model.CategoryOnePiece
	case "shoes":
		return model.CategoryShoes
	case "bag":
		return model.CategoryBag
	case "accessory":
		return model.CategoryAccessory
	default:
		return model.CategoryTop
	}
}

func normalizeSeasons(raw []string) []model.Season {
	seen := map[model.Season]bool{}
	var out []model.Season
	for _, s := range raw {
		var season model.Season
		switch strings.ToLower(strings.TrimSpace(s)) {
		case "spring", "春":
			season = model.SeasonSpring
		case "summer", "夏":
			season = model.SeasonSummer
		case "autumn", "fall", "秋":
			season = model.SeasonAutumn
		case "winter", "冬":
			season = model.SeasonWinter
		default:
			continue
		}
		if !seen[season] {
			seen[season] = true
			out = append(out, season)
		}
	}
	return out
}
