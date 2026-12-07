package ai

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"

	"mwardrobe/internal/model"
)

type chatRequest struct {
	Model          string        `json:"model"`
	Messages       []chatMessage `json:"messages"`
	Temperature    float64       `json:"temperature,omitempty"`
	ResponseFormat *respFormat   `json:"response_format,omitempty"`
}

type respFormat struct {
	Type string `json:"type"`
}

type chatMessage struct {
	Role    string `json:"role"`
	Content any    `json:"content"`
}

type contentPart struct {
	Type     string    `json:"type"`
	Text     string    `json:"text,omitempty"`
	ImageURL *imageURL `json:"image_url,omitempty"`
}

type imageURL struct {
	URL    string `json:"url"`
	Detail string `json:"detail,omitempty"`
}

type chatResponse struct {
	Model   string `json:"model"`
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

type llmOutfitPayload struct {
	Outfits []struct {
		Title         string   `json:"title"`
		Style         string   `json:"style"`
		ItemIDs       []string `json:"itemIds"`
		Rationale     string   `json:"rationale"`
		BodyFitAdvice string   `json:"bodyFitAdvice"`
		StylingTips   []string `json:"stylingTips"`
		MatchScore    int      `json:"matchScore"`
	} `json:"outfits"`
}

func chatCompletionsURL(endpoint string) string {
	ep := strings.TrimRight(strings.TrimSpace(endpoint), "/")
	if strings.HasSuffix(ep, "/chat/completions") {
		return ep
	}
	return ep + "/chat/completions"
}

// TestConnection verifies credentials and reachability against the configured OpenAI-compatible API.
func (e *Engine) TestConnection(ctx context.Context, cfg model.AIConfig, apiKey string) model.ConnectionTestResult {
	start := time.Now()
	if strings.TrimSpace(cfg.Endpoint) == "" || strings.TrimSpace(cfg.Model) == "" {
		return model.ConnectionTestResult{OK: false, Message: "请先填写 API Endpoint 和模型名称"}
	}
	if strings.TrimSpace(apiKey) == "" && !isLocalEndpoint(cfg.Endpoint) {
		return model.ConnectionTestResult{OK: false, Message: "请先填写 API Key"}
	}

	reqBody := chatRequest{
		Model: cfg.Model,
		Messages: []chatMessage{
			{Role: "user", Content: "Reply with OK"},
		},
		Temperature: 0,
	}
	raw, _ := json.Marshal(reqBody)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, chatCompletionsURL(cfg.Endpoint), bytes.NewReader(raw))
	if err != nil {
		return model.ConnectionTestResult{OK: false, Message: err.Error()}
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if apiKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+apiKey)
	}

	resp, err := e.Client.Do(httpReq)
	latency := time.Since(start).Milliseconds()
	if err != nil {
		return model.ConnectionTestResult{OK: false, LatencyMs: latency, Message: fmt.Sprintf("请求失败: %v", err)}
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	var parsed chatResponse
	_ = json.Unmarshal(bodyBytes, &parsed)

	if resp.StatusCode >= 300 {
		msg := fmt.Sprintf("HTTP %d", resp.StatusCode)
		if parsed.Error != nil && parsed.Error.Message != "" {
			msg += ": " + parsed.Error.Message
		} else if len(bodyBytes) > 0 {
			msg += ": " + strings.TrimSpace(string(bodyBytes[:min(len(bodyBytes), 200)]))
		}
		return model.ConnectionTestResult{OK: false, LatencyMs: latency, Message: msg}
	}
	usedModel := parsed.Model
	if usedModel == "" {
		usedModel = cfg.Model
	}
	return model.ConnectionTestResult{
		OK:        true,
		LatencyMs: latency,
		Model:     usedModel,
		Message:   fmt.Sprintf("连接成功（%s，耗时 %dms）", usedModel, latency),
	}
}

func (e *Engine) generateOpenAI(
	ctx context.Context,
	req model.OutfitGenerateRequest,
	profile model.BodyProfile,
	mannequin model.MannequinModel,
	items []model.GarmentItem,
	cfg model.AIConfig,
	apiKey string,
	mediaDir string,
) ([]model.OutfitPlan, error) {
	byID := make(map[string]model.GarmentItem, len(items))
	for _, it := range items {
		byID[it.ID] = it
	}

	sysPrompt := `你是一位拥有 15 年经验的私人形象顾问与时尚造型师。请严格根据用户的个人体形档案、白模/身材比例以及衣橱中真实存在的单品 ID，生成高质量、真实可穿的中文穿搭方案。
硬性约束：
1. itemIds 中的每个 ID 必须 100% 来自下方提供的衣橱单品列表，绝不编造不存在的 ID。
2. 如果用户指定了 lockedItemIds，每一套方案都必须包含所有锁定单品。
3. 每套方案优先覆盖完整穿着结构（上装+下装 或 连体/连衣裙，加鞋履，按温度补充外套/帽饰/包袋/配饰）。
4. 只返回合法 JSON，不要附带任何额外说明文字，结构如下：
{
  "outfits": [
    {
      "title": "不超过 14 字的杂志感穿搭标题",
      "style": "风格名",
      "itemIds": ["item-xxx", "..."],
      "rationale": "60-120 字的整体风格与色彩搭配思路",
      "bodyFitAdvice": "50-100 字的结合身高/体型/肤色的扬长避短建议",
      "stylingTips": ["穿法细节1", "穿法细节2", "穿法细节3"],
      "matchScore": 92
    }
  ]
}`

	textPrompt := buildUserPrompt(req, profile, mannequin, items)

	var userContent any = textPrompt
	if cfg.UseVision && mediaDir != "" {
		parts := []contentPart{{Type: "text", Text: textPrompt}}
		attached := 0
		mannequinImgPath := resolveMannequinAnglePath(mannequin, req.MannequinAngle)
		if dataURL, ok := encodeVisionThumbnail(filepath.Join(mediaDir, filepath.FromSlash(mannequinImgPath))); ok {
			angleLabel := resolveMannequinAngleLabel(mannequin, req.MannequinAngle)
			parts = append(parts,
				contentPart{Type: "text", Text: fmt.Sprintf("参考白模/姿态图（%s%s）：", mannequin.Name, angleLabel)},
				contentPart{Type: "image_url", ImageURL: &imageURL{URL: dataURL, Detail: "low"}},
			)
			attached++
		}
		// Attach locked items first, then representative raster garments up to 6 images total.
		candidates := make([]model.GarmentItem, 0, len(items))
		lockedSet := make(map[string]bool, len(req.LockedItemIDs))
		for _, id := range req.LockedItemIDs {
			lockedSet[id] = true
			if it, ok := byID[id]; ok {
				candidates = append(candidates, it)
			}
		}
		for _, it := range items {
			if !lockedSet[it.ID] {
				candidates = append(candidates, it)
			}
		}
		for _, it := range candidates {
			if attached >= 6 {
				break
			}
			if dataURL, ok := encodeVisionThumbnail(filepath.Join(mediaDir, filepath.FromSlash(it.ImagePath))); ok {
				parts = append(parts,
					contentPart{Type: "text", Text: fmt.Sprintf("单品图 [%s] %s (%s/%s)：", it.ID, it.Name, it.Category, it.ColorName)},
					contentPart{Type: "image_url", ImageURL: &imageURL{URL: dataURL, Detail: "low"}},
				)
				attached++
			}
		}
		if attached > 0 {
			userContent = parts
		}
	}

	temp := cfg.Temperature
	if temp <= 0 || temp > 1.5 {
		temp = 0.7
	}
	payload := chatRequest{
		Model: cfg.Model,
		Messages: []chatMessage{
			{Role: "system", Content: sysPrompt},
			{Role: "user", Content: userContent},
		},
		Temperature:    temp,
		ResponseFormat: &respFormat{Type: "json_object"},
	}

	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, chatCompletionsURL(cfg.Endpoint), bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if apiKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+apiKey)
	}

	resp, err := e.Client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	var parsed chatResponse
	if err := json.Unmarshal(bodyBytes, &parsed); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	if resp.StatusCode >= 300 {
		if parsed.Error != nil && parsed.Error.Message != "" {
			return nil, errors.New(parsed.Error.Message)
		}
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	if len(parsed.Choices) == 0 {
		return nil, errors.New("empty choices from AI provider")
	}

	jsonStr := extractJSONObject(parsed.Choices[0].Message.Content)
	var outPayload llmOutfitPayload
	if err := json.Unmarshal([]byte(jsonStr), &outPayload); err != nil {
		return nil, fmt.Errorf("parse AI outfit JSON: %w", err)
	}

	now := time.Now().UTC().Format(time.RFC3339)
	results := make([]model.OutfitPlan, 0, len(outPayload.Outfits))
	for i, o := range outPayload.Outfits {
		ordered, slots, palette := buildPaletteAndSlots(o.ItemIDs, req.LockedItemIDs, byID)
		if len(ordered) == 0 {
			continue
		}
		title := strings.TrimSpace(o.Title)
		if title == "" {
			title = fmt.Sprintf("%s · 方案 %d", req.Style, i+1)
		}
		score := o.MatchScore
		if score < 60 || score > 100 {
			score = 90
		}
		tips := o.StylingTips
		if len(tips) == 0 {
			tips = []string{"注意上下装色彩呼应，保持视觉重心协调"}
		}
		results = append(results, model.OutfitPlan{
			ID:               newLookID(),
			Title:            title,
			Style:            firstNonEmpty(o.Style, req.Style),
			Occasion:         req.Occasion,
			MannequinID:      mannequin.ID,
			MannequinAngle:   req.MannequinAngle,
			ItemIDs:          ordered,
			Slots:            slots,
			Rationale:        strings.TrimSpace(o.Rationale),
			BodyFitAdvice:    strings.TrimSpace(o.BodyFitAdvice),
			StylingTips:      tips,
			ColorPalette:     palette,
			MatchScore:       score,
			EngineSource:     model.EngineAILLM,
			ModelName:        firstNonEmpty(parsed.Model, cfg.Model),
			CreatedAt:        now,
			UpdatedAt:        now,
		})
	}
	if len(results) == 0 {
		return nil, errors.New("AI 返回的搭配未匹配到衣橱内有效单品 ID")
	}
	return results, nil
}

func buildUserPrompt(req model.OutfitGenerateRequest, profile model.BodyProfile, mannequin model.MannequinModel, items []model.GarmentItem) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## 个人体形档案\n")
	fmt.Fprintf(&b, "- 昵称: %s | 性别表达: %s | 身高: %.0fcm | 体重: %.1fkg\n", profile.Nickname, profile.GenderPresentation, profile.HeightCm, profile.WeightKg)
	fmt.Fprintf(&b, "- 围度: 肩宽 %.0fcm / 胸围 %.0fcm / 腰围 %.0fcm / 臀围 %.0fcm / 内腿长 %.0fcm / 鞋码 EU %.0f\n",
		profile.ShoulderCm, profile.ChestCm, profile.WaistCm, profile.HipCm, profile.InseamCm, profile.ShoeSizeEU)
	fmt.Fprintf(&b, "- 体型轮廓: %s | 肤色色调: %s\n", bodyShapeLabel(profile.BodyShape), skinToneLabel(profile.SkinTone))
	if len(profile.PreferredStyles) > 0 {
		fmt.Fprintf(&b, "- 偏好风格: %s\n", strings.Join(profile.PreferredStyles, "、"))
	}
	if strings.TrimSpace(profile.AvoidNotes) != "" {
		fmt.Fprintf(&b, "- 穿搭避雷: %s\n", profile.AvoidNotes)
	}
	angleInfo := resolveMannequinAngleLabel(mannequin, req.MannequinAngle)
	fmt.Fprintf(&b, "- 当前参考白模/姿态: %s%s (%s)\n", mannequin.Name, angleInfo, mannequin.Description)
	if mannequin.PromptEn != "" {
		fmt.Fprintf(&b, "- 姿态提示词参考: %s / %s\n", mannequin.PromptZh, mannequin.PromptEn)
	}
	fmt.Fprintf(&b, "\n")
	fmt.Fprintf(&b, "## 本次搭配需求\n")
	fmt.Fprintf(&b, "- 目标风格: %s\n- 适用场景: %s\n- 温度区间: %s\n- 生成套数: %d\n",
		req.Style, req.Occasion, tempLabel(req.TemperatureRange), req.Count)
	if len(req.LockedItemIDs) > 0 {
		fmt.Fprintf(&b, "- 必须包含的锁定单品 ID: %s\n", strings.Join(req.LockedItemIDs, ", "))
	}
	if strings.TrimSpace(req.CustomPrompt) != "" {
		fmt.Fprintf(&b, "- 额外要求: %s\n", req.CustomPrompt)
	}

	fmt.Fprintf(&b, "\n## 我的衣橱单品清单（仅允许从中挑选 ID）\n")
	for _, it := range items {
		seasons := make([]string, len(it.Seasons))
		for i, s := range it.Seasons {
			seasons[i] = string(s)
		}
		fmt.Fprintf(&b, "- ID=%s | 部位=%s | 名称=%s | 品类=%s | 颜色=%s(%s) | 季节=%s | 风格=%s | 备注=%s\n",
			it.ID, it.Category, it.Name, it.SubCategory, it.ColorName, it.ColorHex,
			strings.Join(seasons, "/"), strings.Join(it.Styles, "/"), it.FitNote)
	}
	return b.String()
}

func encodeVisionThumbnail(fullPath string) (string, bool) {
	ext := strings.ToLower(filepath.Ext(fullPath))
	if ext == ".svg" || ext == "" {
		return "", false
	}
	f, err := os.Open(fullPath)
	if err != nil {
		return "", false
	}
	defer f.Close()

	src, _, err := image.Decode(f)
	if err != nil {
		return "", false
	}
	sb := src.Bounds()
	w, h := sb.Dx(), sb.Dy()
	if w <= 0 || h <= 0 {
		return "", false
	}
	const maxDim = 384
	dstW, dstH := w, h
	if w > maxDim || h > maxDim {
		if w >= h {
			dstW = maxDim
			dstH = max(1, h*maxDim/w)
		} else {
			dstH = maxDim
			dstW = max(1, w*maxDim/h)
		}
	}
	dst := image.NewRGBA(image.Rect(0, 0, dstW, dstH))
	draw.BiLinear.Scale(dst, dst.Bounds(), src, sb, draw.Over, nil)

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, dst, &jpeg.Options{Quality: 78}); err != nil {
		return "", false
	}
	return "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(buf.Bytes()), true
}

func extractJSONObject(raw string) string {
	s := strings.TrimSpace(raw)
	if strings.HasPrefix(s, "```") {
		if idx := strings.Index(s, "\n"); idx >= 0 {
			s = s[idx+1:]
		}
		if end := strings.LastIndex(s, "```"); end >= 0 {
			s = s[:end]
		}
	}
	s = strings.TrimSpace(s)
	start := strings.Index(s, "{")
	end := strings.LastIndex(s, "}")
	if start >= 0 && end > start {
		return s[start : end+1]
	}
	return s
}

func firstNonEmpty(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return strings.TrimSpace(a)
	}
	return b
}

func resolveMannequinAnglePath(m model.MannequinModel, angleKey string) string {
	if angleKey != "" {
		for _, a := range m.Angles {
			if a.Key == angleKey && a.ImagePath != "" {
				return a.ImagePath
			}
		}
	}
	return m.ImagePath
}

func resolveMannequinAngleLabel(m model.MannequinModel, angleKey string) string {
	if angleKey != "" {
		for _, a := range m.Angles {
			if a.Key == angleKey {
				return fmt.Sprintf(" · %s(%s)", a.LabelZh, a.LabelEn)
			}
		}
	}
	return ""
}
