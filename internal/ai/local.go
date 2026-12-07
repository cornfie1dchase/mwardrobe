package ai

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"mwardrobe/internal/model"
	"mwardrobe/internal/store"
)

func generateLocal(
	req model.OutfitGenerateRequest,
	profile model.BodyProfile,
	mannequin model.MannequinModel,
	items []model.GarmentItem,
) []model.OutfitPlan {
	byID := make(map[string]model.GarmentItem, len(items))
	byCat := make(map[model.GarmentCategory][]model.GarmentItem)
	for _, it := range items {
		byID[it.ID] = it
		byCat[it.Category] = append(byCat[it.Category], it)
	}

	// Score and sort items inside each body category for the requested style & temperature.
	for cat, list := range byCat {
		slices.SortFunc(list, func(a, b model.GarmentItem) int {
			sa := scoreGarment(a, req, profile)
			sb := scoreGarment(b, req, profile)
			if sb != sa {
				return sb - sa
			}
			return strings.Compare(a.ID, b.ID)
		})
		byCat[cat] = list
	}

	lockedSlots := make(map[model.GarmentCategory]model.GarmentItem)
	for _, id := range req.LockedItemIDs {
		if it, ok := byID[id]; ok {
			lockedSlots[it.Category] = it
		}
	}

	needOuterwear := req.TemperatureRange == model.TempCold || req.TemperatureRange == model.TempCool
	allowOuterwear := req.TemperatureRange != model.TempHot

	variantLabels := []string{"主推平衡廓形", "层次感叠穿变奏", "轻盈色彩呼应"}
	now := time.Now().UTC().Format(time.RFC3339)

	plans := make([]model.OutfitPlan, 0, req.Count)
	seenSignatures := make(map[string]bool)

	for v := range req.Count {
		chosen := make([]model.GarmentItem, 0, 7)
		usedSlot := make(map[model.GarmentCategory]bool)

		addItem := func(it model.GarmentItem) {
			if usedSlot[it.Category] && it.Category != model.CategoryAccessory {
				return
			}
			usedSlot[it.Category] = true
			chosen = append(chosen, it)
		}

		// 1. Place locked items first so every variant obeys user pins.
		for _, id := range req.LockedItemIDs {
			if it, ok := byID[id]; ok {
				addItem(it)
			}
		}

		// 2. Core silhouette: either onepiece (if locked, or on variant 2 when available and no top/bottom locked)
		//    or top + bottom.
		useOnePiece := usedSlot[model.CategoryOnePiece]
		if !useOnePiece && !usedSlot[model.CategoryTop] && !usedSlot[model.CategoryBottom] && len(byCat[model.CategoryOnePiece]) > 0 {
			if len(byCat[model.CategoryTop]) == 0 || len(byCat[model.CategoryBottom]) == 0 || (v == 1 && !strings.Contains(req.Style, "街头")) {
				useOnePiece = true
			}
		}

		if useOnePiece {
			if !usedSlot[model.CategoryOnePiece] {
				if it, ok := pickBestHarmonious(byCat[model.CategoryOnePiece], chosen, v); ok {
					addItem(it)
				}
			}
		} else {
			if !usedSlot[model.CategoryTop] {
				if it, ok := pickBestHarmonious(byCat[model.CategoryTop], chosen, v); ok {
					addItem(it)
				}
			}
			if !usedSlot[model.CategoryBottom] {
				if it, ok := pickBestHarmonious(byCat[model.CategoryBottom], chosen, v); ok {
					addItem(it)
				}
			}
		}

		// 3. Outerwear according to weather or layered variant.
		if !usedSlot[model.CategoryOuterwear] && len(byCat[model.CategoryOuterwear]) > 0 {
			if needOuterwear || (allowOuterwear && (v == 0 || v == 2)) {
				if it, ok := pickBestHarmonious(byCat[model.CategoryOuterwear], chosen, v); ok {
					addItem(it)
				}
			}
		}

		// 4. Footwear.
		if !usedSlot[model.CategoryShoes] && len(byCat[model.CategoryShoes]) > 0 {
			if it, ok := pickBestHarmonious(byCat[model.CategoryShoes], chosen, v); ok {
				addItem(it)
			}
		}

		// 5. Bag / Headwear / Accessory finishing touches.
		if !usedSlot[model.CategoryBag] && len(byCat[model.CategoryBag]) > 0 {
			if it, ok := pickBestHarmonious(byCat[model.CategoryBag], chosen, v); ok {
				addItem(it)
			}
		}
		if !usedSlot[model.CategoryAccessory] && len(byCat[model.CategoryAccessory]) > 0 && (v == 0 || v == 1) {
			if it, ok := pickBestHarmonious(byCat[model.CategoryAccessory], chosen, v); ok {
				addItem(it)
			}
		}
		if !usedSlot[model.CategoryHeadwear] && len(byCat[model.CategoryHeadwear]) > 0 && (v == 1 || v == 2 || strings.Contains(req.Style, "休闲") || strings.Contains(req.Style, "街头") || strings.Contains(req.Style, "运动")) {
			if it, ok := pickBestHarmonious(byCat[model.CategoryHeadwear], chosen, v); ok {
				addItem(it)
			}
		}

		// Fallback if wardrobe has very few items in unusual categories.
		if len(chosen) == 0 && len(items) > 0 {
			addItem(items[v%len(items)])
		}

		ids := make([]string, len(chosen))
		for i, it := range chosen {
			ids[i] = it.ID
		}
		sigIDs := slices.Clone(ids)
		slices.Sort(sigIDs)
		sig := strings.Join(sigIDs, "|")
		if seenSignatures[sig] && len(plans) > 0 {
			continue
		}
		seenSignatures[sig] = true

		ordered, slots, palette := buildPaletteAndSlots(ids, req.LockedItemIDs, byID)
		harmony := evaluatePaletteHarmony(chosen)
		matchScore := min(98, max(76, 78+harmony/5+(len(ordered)*2)-v*2))

		label := variantLabels[v%len(variantLabels)]
		title := fmt.Sprintf("%s · %s", req.Style, label)
		rationale := buildLocalRationale(req, chosen, harmony)
		bodyAdvice := buildBodyFitAdvice(profile, chosen)
		tips := buildStylingTips(req, profile, chosen)

		plans = append(plans, model.OutfitPlan{
			ID:               newLookID(),
			Title:            title,
			Style:            req.Style,
			Occasion:         req.Occasion,
			TemperatureRange: req.TemperatureRange,
			MannequinID:      mannequin.ID,
			MannequinAngle:   req.MannequinAngle,
			ItemIDs:          ordered,
			Slots:            slots,
			Rationale:        rationale,
			BodyFitAdvice:    bodyAdvice,
			StylingTips:      tips,
			ColorPalette:     palette,
			MatchScore:       matchScore,
			EngineSource:     model.EngineLocalRules,
			ModelName:        "本地智能规则引擎",
			CreatedAt:        now,
			UpdatedAt:        now,
		})
	}
	return plans
}

func scoreGarment(it model.GarmentItem, req model.OutfitGenerateRequest, profile model.BodyProfile) int {
	score := 50
	targetStyle := strings.ToLower(req.Style)
	for _, st := range it.Styles {
		sl := strings.ToLower(st)
		if strings.Contains(targetStyle, sl) || strings.Contains(sl, targetStyle) {
			score += 24
		}
		for _, pref := range profile.PreferredStyles {
			if strings.EqualFold(st, pref) {
				score += 5
			}
		}
	}
	if it.Favorite {
		score += 8
	}

	// Temperature / season fit.
	targetSeason := seasonForTemp(req.TemperatureRange)
	if slices.Contains(it.Seasons, targetSeason) {
		score += 18
	}
	if req.TemperatureRange == model.TempHot && it.Category == model.CategoryOuterwear {
		score -= 25
	}
	if req.CustomPrompt != "" {
		prompt := strings.ToLower(req.CustomPrompt)
		hay := strings.ToLower(it.Name + " " + it.SubCategory + " " + it.ColorName + " " + it.FitNote)
		for _, token := range strings.Fields(prompt) {
			if len(token) >= 2 && strings.Contains(hay, token) {
				score += 15
			}
		}
	}
	return score
}

func seasonForTemp(t model.TemperatureRange) model.Season {
	switch t {
	case model.TempCold:
		return model.SeasonWinter
	case model.TempCool:
		return model.SeasonAutumn
	case model.TempHot:
		return model.SeasonSummer
	default:
		return model.SeasonSpring
	}
}

func pickBestHarmonious(pool []model.GarmentItem, existing []model.GarmentItem, variant int) (model.GarmentItem, bool) {
	if len(pool) == 0 {
		return model.GarmentItem{}, false
	}
	if len(pool) == 1 {
		return pool[0], true
	}

	type scored struct {
		item  model.GarmentItem
		score int
	}
	ranked := make([]scored, 0, len(pool))
	for idx, cand := range pool {
		s := (len(pool) - idx) * 6
		for _, ex := range existing {
			s += colorPairScore(cand.ColorHex, ex.ColorHex)
		}
		ranked = append(ranked, scored{item: cand, score: s})
	}
	slices.SortFunc(ranked, func(a, b scored) int {
		if b.score != a.score {
			return b.score - a.score
		}
		return strings.Compare(a.item.ID, b.item.ID)
	})
	pickIdx := variant % min(len(ranked), 3)
	return ranked[pickIdx].item, true
}

func parseHexRGB(hexStr string) (float64, float64, float64, bool) {
	s := strings.TrimPrefix(strings.TrimSpace(hexStr), "#")
	if len(s) != 6 {
		return 0, 0, 0, false
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return 0, 0, 0, false
	}
	return float64((v >> 16) & 0xFF), float64((v >> 8) & 0xFF), float64(v & 0xFF), true
}

func colorPairScore(hexA, hexB string) int {
	r1, g1, b1, ok1 := parseHexRGB(hexA)
	r2, g2, b2, ok2 := parseHexRGB(hexB)
	if !ok1 || !ok2 {
		return 8
	}
	h1, s1, l1 := store.RGBToHSL(r1, g1, b1)
	h2, s2, l2 := store.RGBToHSL(r2, g2, b2)

	// Neutrals (low saturation or very dark/light) pair effortlessly with almost anything.
	neutral1 := s1 < 0.16 || l1 < 0.16 || l1 > 0.88
	neutral2 := s2 < 0.16 || l2 < 0.16 || l2 > 0.88
	if neutral1 || neutral2 {
		// Subtle contrast in lightness looks crisper than muddy identical grays.
		if math.Abs(l1-l2) >= 0.18 {
			return 18
		}
		return 14
	}

	diff := math.Abs(h1 - h2)
	if diff > 180 {
		diff = 360 - diff
	}
	switch {
	case diff <= 28: // monochromatic / tonal
		return 16
	case diff <= 65: // analogous
		return 14
	case diff >= 145: // complementary accent
		return 12
	default:
		return 5
	}
}

func evaluatePaletteHarmony(items []model.GarmentItem) int {
	if len(items) < 2 {
		return 75
	}
	total, pairs := 0, 0
	for i := range items {
		for j := i + 1; j < len(items); j++ {
			total += colorPairScore(items[i].ColorHex, items[j].ColorHex)
			pairs++
		}
	}
	if pairs == 0 {
		return 75
	}
	avg := float64(total) / float64(pairs) // 5..18
	return min(100, max(55, int(math.Round(avg/18.0*100))))
}

func buildLocalRationale(req model.OutfitGenerateRequest, chosen []model.GarmentItem, harmony int) string {
	names := make([]string, 0, len(chosen))
	colors := make([]string, 0, len(chosen))
	for _, it := range chosen {
		names = append(names, it.Name)
		if it.ColorName != "" && !slices.Contains(colors, it.ColorName) {
			colors = append(colors, it.ColorName)
		}
	}
	colorText := strings.Join(colors, " × ")
	return fmt.Sprintf("围绕「%s」与%s（%s）构建的整套搭配，由 %s 组成。整体以 %s 为色彩主轴（色彩和谐度 %d/100），兼顾视觉层次与日常实穿度。",
		req.Style, req.Occasion, tempLabel(req.TemperatureRange), strings.Join(names, "、"), colorText, harmony)
}

func buildBodyFitAdvice(p model.BodyProfile, chosen []model.GarmentItem) string {
	var shapeTip string
	switch p.BodyShape {
	case model.BodyShapePear:
		shapeTip = "针对梨型身材，建议将视觉重心放在上半身领口与肩线层次，下半身保持利落垂坠的直筒/微阔轮廓以自然弱化胯宽。"
	case model.BodyShapeHourglass:
		shapeTip = "针对沙漏型身材，突出自然腰线是关键；外套敞穿并配合高腰下装或腰带收束，可最大化展现比例优势。"
	case model.BodyShapeInvertedTriangle:
		shapeTip = "针对倒三角身材，上装保持干净柔和的肩线，通过下装垂感廓形与鞋履量感平衡上下身视觉宽度。"
	case model.BodyShapeApple:
		shapeTip = "针对苹果型身材，建议采用纵向开襟线条（如 V 领或敞穿外套）拉长中段视觉，下装选择利落线条露出脚踝更显轻盈。"
	case model.BodyShapeRectangle:
		shapeTip = "针对矩形直筒身材，通过内外叠穿制造结构层次，并利用塞衣角或腰带刻意划出高腰分割点，增强立体比例。"
	default:
		shapeTip = "针对匀称比例身材，可在保持三七分高腰比例的基础上，通过不同面料肌理（挺括外套 × 柔软内搭）提升高级感。"
	}

	heightNote := ""
	if p.HeightCm > 0 && p.HeightCm < 163 {
		heightNote = fmt.Sprintf("结合 %.0fcm 身高，建议鞋履与下装保持顺色或露出脚踝，进一步拉长腿部线条。", p.HeightCm)
	} else if p.HeightCm >= 175 {
		heightNote = fmt.Sprintf("结合 %.0fcm 高挑身高，可放心驾驭中长款外套与垂坠阔腿版型，强化松弛气场。", p.HeightCm)
	}

	skinNote := fmt.Sprintf("肤色属%s，本套色调对面部气色友好。", skinToneLabel(p.SkinTone))
	if len(chosen) > 0 && strings.TrimSpace(p.AvoidNotes) != "" {
		skinNote += fmt.Sprintf(" 已留意您的个人偏好/避雷（%s）。", p.AvoidNotes)
	}
	return strings.TrimSpace(shapeTip + " " + heightNote + " " + skinNote)
}

func buildStylingTips(req model.OutfitGenerateRequest, p model.BodyProfile, chosen []model.GarmentItem) []string {
	tips := []string{}
	hasOuter := false
	hasTop := false
	hasAcc := false
	for _, it := range chosen {
		if it.Category == model.CategoryOuterwear {
			hasOuter = true
		}
		if it.Category == model.CategoryTop {
			hasTop = true
		}
		if it.Category == model.CategoryAccessory || it.Category == model.CategoryBag {
			hasAcc = true
		}
	}
	if hasTop {
		tips = append(tips, "上装下摆可采用「前塞后放」或全塞穿法，明确腰线位置，立刻优化上下身比例。")
	}
	if hasOuter {
		tips = append(tips, "室内外温差较大时可将外套敞穿并微微挽起袖口露出内搭手腕，增强透气层次感。")
	} else if req.TemperatureRange == model.TempMild {
		tips = append(tips, "微暖天气可备一件针织披肩或轻薄衬衫系于肩部，兼顾早晚温差与造型感。")
	}
	if hasAcc {
		tips = append(tips, "包袋或腰带与鞋履保持材质或冷暖色调呼应，是让整套造型显得「用心不费力」的关键。")
	} else {
		tips = append(tips, fmt.Sprintf("适配 %s 场合时，可补充一枚金属质感腕表或低饱和袜色作为收尾细节。", req.Occasion))
	}
	if p.ShoeSizeEU > 0 {
		tips = append(tips, fmt.Sprintf("裤脚长度建议落在鞋面第一孔上方（适配 EU %.0f 鞋型），避免堆积显拖沓。", p.ShoeSizeEU))
	}
	if len(tips) > 3 {
		return tips[:3]
	}
	return tips
}

func bodyShapeLabel(s model.BodyShape) string {
	switch s {
	case model.BodyShapeHourglass:
		return "沙漏型"
	case model.BodyShapePear:
		return "梨型"
	case model.BodyShapeApple:
		return "苹果型"
	case model.BodyShapeRectangle:
		return "矩形直筒型"
	case model.BodyShapeInvertedTriangle:
		return "倒三角型"
	default:
		return "匀称标准型"
	}
}

func skinToneLabel(s model.SkinTone) string {
	switch s {
	case model.SkinToneCoolFair:
		return "冷白皮"
	case model.SkinToneWarmMedium:
		return "暖黄皮"
	case model.SkinToneOliveTan:
		return "小麦健康肤色"
	case model.SkinToneDeep:
		return "深邃古铜肤色"
	default:
		return "自然中性肤色"
	}
}

func tempLabel(t model.TemperatureRange) string {
	switch t {
	case model.TempCold:
		return "寒冷 (<10°C)"
	case model.TempCool:
		return "微凉 (10-18°C)"
	case model.TempHot:
		return "炎热 (>25°C)"
	default:
		return "舒适温和 (18-25°C)"
	}
}
