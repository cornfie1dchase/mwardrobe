package store

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"mwardrobe/internal/model"
)

type presetMannequinSpec struct {
	model   model.MannequinModel
	svgBody string
}

func defaultAnchors() map[model.GarmentCategory]model.AnchorPoint {
	return map[model.GarmentCategory]model.AnchorPoint{
		model.CategoryHeadwear:  {X: 0.50, Y: 0.08},
		model.CategoryOuterwear: {X: 0.30, Y: 0.32},
		model.CategoryTop:       {X: 0.68, Y: 0.32},
		model.CategoryOnePiece:  {X: 0.50, Y: 0.44},
		model.CategoryBottom:    {X: 0.50, Y: 0.61},
		model.CategoryBag:       {X: 0.76, Y: 0.53},
		model.CategoryAccessory: {X: 0.25, Y: 0.50},
		model.CategoryShoes:     {X: 0.50, Y: 0.90},
	}
}

func builtinMannequinSpecs() []presetMannequinSpec {
	now := "2026-01-01T00:00:00Z"
	return []presetMannequinSpec{
		{
			model: model.MannequinModel{
				ID:                 "preset-female-standard",
				Name:               "女性标准立姿白模",
				Kind:               model.MannequinKindPreset,
				BodyShape:          model.BodyShapeHourglass,
				GenderPresentation: model.GenderFemale,
				Description:        "匀称沙漏比例正面工作室粘土白模，适合展示腰线层次与连衣裙/通勤套装。",
				PoseCategory:       "体型人台",
				PoseLine:           "基础体型",
				ImagePath:          "mannequins/preset-female-standard.svg",
				IsBuiltin:          true,
				Anchors:            defaultAnchors(),
				CreatedAt:          now,
			},
			svgBody: renderMannequinSVG("女性标准立姿", "166cm · 沙漏比例", 54, 42, 31, 48, 43, false),
		},
		{
			model: model.MannequinModel{
				ID:                 "preset-female-pear",
				Name:               "女性梨型比例白模",
				Kind:               model.MannequinKindPreset,
				BodyShape:          model.BodyShapePear,
				GenderPresentation: model.GenderFemale,
				Description:        "窄肩丰臀的梨型白模，便于观察上装廓形拓展与高腰直筒下装平衡效果。",
				PoseCategory:       "体型人台",
				PoseLine:           "基础体型",
				ImagePath:          "mannequins/preset-female-pear.svg",
				IsBuiltin:          true,
				Anchors:            defaultAnchors(),
				CreatedAt:          now,
			},
			svgBody: renderMannequinSVG("女性梨型比例", "163cm · 窄肩梨型", 48, 39, 30, 56, 48, false),
		},
		{
			model: model.MannequinModel{
				ID:                 "preset-male-standard",
				Name:               "男性标准立姿白模",
				Kind:               model.MannequinKindPreset,
				BodyShape:          model.BodyShapeInvertedTriangle,
				GenderPresentation: model.GenderMale,
				Description:        "宽肩直腰的男装标准工作室白模，适合西装、夹克、工装裤与球鞋比例参考。",
				PoseCategory:       "体型人台",
				PoseLine:           "基础体型",
				ImagePath:          "mannequins/preset-male-standard.svg",
				IsBuiltin:          true,
				Anchors:            defaultAnchors(),
				CreatedAt:          now,
			},
			svgBody: renderMannequinSVG("男性标准立姿", "178cm · 倒三角比例", 66, 54, 44, 48, 44, false),
		},
		{
			model: model.MannequinModel{
				ID:                 "preset-unisex-editorial",
				Name:               "无性别极简人台白模",
				Kind:               model.MannequinKindPreset,
				BodyShape:          model.BodyShapeRectangle,
				GenderPresentation: model.GenderUnisex,
				Description:        "中性修长直筒轮廓白模，适合 Oversize、极简叠穿与街头风比例实验。",
				PoseCategory:       "体型人台",
				PoseLine:           "基础体型",
				ImagePath:          "mannequins/preset-unisex-editorial.svg",
				IsBuiltin:          true,
				Anchors:            defaultAnchors(),
				CreatedAt:          now,
			},
			svgBody: renderMannequinSVG("无性别极简白模", "172cm · 修长直筒", 58, 46, 42, 47, 42, false),
		},
		{
			model: model.MannequinModel{
				ID:                 "preset-studio-dressform",
				Name:               "裁剪人台白模（无头雕塑款）",
				Kind:               model.MannequinKindPreset,
				BodyShape:          model.BodyShapeBalanced,
				GenderPresentation: model.GenderUnisex,
				Description:        "服装工坊经典亚麻白模人台，带肩线与腰线标尺，专注面料与配色结构。",
				PoseCategory:       "体型人台",
				PoseLine:           "基础体型",
				ImagePath:          "mannequins/preset-studio-dressform.svg",
				IsBuiltin:          true,
				Anchors:            defaultAnchors(),
				CreatedAt:          now,
			},
			svgBody: renderMannequinSVG("工坊裁剪人台", "STUDIO FORM · 1:1", 56, 45, 34, 49, 44, true),
		},
	}
}

// renderMannequinSVG creates a refined editorial clay-white architectural mannequin SVG.
func renderMannequinSVG(_, _ string, shoulderHalf, chestHalf, waistHalf, hipHalf, thighOuter int, dressForm bool) string {
	cx := 180
	// Coordinates tuned for 360x640 portrait studio frame
	headBlock := fmt.Sprintf(`
    <ellipse cx="%d" cy="84" rx="22" ry="28" fill="url(#clay)" stroke="#C9C2B6" stroke-width="1.2"/>
    <path d="M%d 109 L%d 136 L%d 136 L%d 109 Z" fill="url(#clay)" stroke="#C9C2B6" stroke-width="1.1"/>
	`, cx, cx-10, cx-12, cx+12, cx+10)
	if dressForm {
		headBlock = fmt.Sprintf(`
    <rect x="%d" y="102" width="24" height="12" rx="6" fill="#D4CCC0" stroke="#B7AEA0" stroke-width="1.2"/>
    <rect x="%d" y="114" width="18" height="22" rx="4" fill="url(#clay)" stroke="#C9C2B6" stroke-width="1.1"/>
		`, cx-12, cx-9)
	}

	torsoPath := fmt.Sprintf(
		"M %d 136 C %d 136 %d 144 %d 158 C %d 188 %d 215 %d 242 C %d 265 %d 282 %d 304 C %d 324 %d 344 %d 360 L %d 360 C %d 344 %d 324 %d 304 C %d 282 %d 265 %d 242 C %d 215 %d 188 %d 158 C %d 144 %d 136 %d 136 Z",
		cx-14,
		cx-shoulderHalf/2, cx-shoulderHalf, cx-shoulderHalf,
		cx-shoulderHalf, cx-chestHalf-4, cx-chestHalf,
		cx-chestHalf, cx-waistHalf-2, cx-waistHalf,
		cx-waistHalf, cx-hipHalf-2, cx-hipHalf,
		cx+hipHalf,
		cx+hipHalf+2, cx+waistHalf, cx+waistHalf,
		cx+waistHalf+2, cx+chestHalf, cx+chestHalf,
		cx+chestHalf+4, cx+shoulderHalf, cx+shoulderHalf,
		cx+shoulderHalf, cx+shoulderHalf/2, cx+14,
	)

	armsBlock := ""
	if !dressForm {
		armsBlock = fmt.Sprintf(`
    <path d="M %d 156 C %d 182 %d 238 %d 314 C %d 326 %d 334 %d 332 C %d 330 %d 322 %d 312 C %d 248 %d 202 %d 174 Z" fill="url(#clay)" stroke="#C9C2B6" stroke-width="1.1"/>
    <path d="M %d 156 C %d 182 %d 238 %d 314 C %d 326 %d 334 %d 332 C %d 330 %d 322 %d 312 C %d 248 %d 202 %d 174 Z" fill="url(#clay)" stroke="#C9C2B6" stroke-width="1.1"/>
		`,
			cx-shoulderHalf+2, cx-shoulderHalf-14, cx-shoulderHalf-20, cx-shoulderHalf-24,
			cx-shoulderHalf-26, cx-shoulderHalf-14, cx-shoulderHalf-10,
			cx-shoulderHalf-6, cx-shoulderHalf-4, cx-shoulderHalf-8,
			cx-shoulderHalf-4, cx-shoulderHalf+4, cx-chestHalf-2,

			cx+shoulderHalf-2, cx+shoulderHalf+14, cx+shoulderHalf+20, cx+shoulderHalf+24,
			cx+shoulderHalf+26, cx+shoulderHalf+14, cx+shoulderHalf+10,
			cx+shoulderHalf+6, cx+shoulderHalf+4, cx+shoulderHalf+8,
			cx+shoulderHalf+4, cx+shoulderHalf-4, cx+chestHalf+2,
		)
	}

	legsBlock := fmt.Sprintf(`
    <path d="M %d 354 L %d 472 L %d 562 C %d 574 %d 578 %d 578 C %d 578 %d 574 %d 562 L %d 468 L %d 366 Z" fill="url(#clay)" stroke="#C9C2B6" stroke-width="1.1"/>
    <path d="M %d 354 L %d 472 L %d 562 C %d 574 %d 578 %d 578 C %d 578 %d 574 %d 562 L %d 468 L %d 366 Z" fill="url(#clay)" stroke="#C9C2B6" stroke-width="1.1"/>
	`,
		cx-thighOuter, cx-32, cx-28, cx-30, cx-18, cx-16, cx-10, cx-10, cx-14, cx-14, cx-4,
		cx+thighOuter, cx+32, cx+28, cx+30, cx+18, cx+16, cx+10, cx+10, cx+14, cx+14, cx+4,
	)

	if dressForm {
		legsBlock = fmt.Sprintf(`
    <line x1="%d" y1="360" x2="%d" y2="554" stroke="#B7AEA0" stroke-width="5" stroke-linecap="round"/>
    <ellipse cx="%d" cy="560" rx="48" ry="11" fill="#E4DED2" stroke="#BDB4A5" stroke-width="1.4"/>
		`, cx, cx, cx)
	}

	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 360 640" width="360" height="640">
  <defs>
    <linearGradient id="studioBg" x1="0" y1="0" x2="0" y2="1">
      <stop offset="0%%" stop-color="#F6F3EC"/>
      <stop offset="100%%" stop-color="#ECE7DC"/>
    </linearGradient>
    <linearGradient id="clay" x1="0" y1="0" x2="1" y2="0.2">
      <stop offset="0%%" stop-color="#FFFFFF"/>
      <stop offset="52%%" stop-color="#F1ECE3"/>
      <stop offset="100%%" stop-color="#DDD5C8"/>
    </linearGradient>
    <radialGradient id="floorShadow" cx="50%%" cy="50%%" r="50%%">
      <stop offset="0%%" stop-color="#B8AFA0" stop-opacity="0.34"/>
      <stop offset="100%%" stop-color="#B8AFA0" stop-opacity="0"/>
    </radialGradient>
  </defs>
  <rect width="360" height="640" fill="url(#studioBg)"/>
  <!-- Architectural atelier proportion grid -->
  <g stroke="#DFD8CA" stroke-width="0.8" stroke-dasharray="3 5">
    <line x1="180" y1="34" x2="180" y2="594"/>
    <line x1="48" y1="154" x2="312" y2="154"/>
    <line x1="48" y1="304" x2="312" y2="304"/>
    <line x1="48" y1="360" x2="312" y2="360"/>
    <line x1="48" y1="578" x2="312" y2="578"/>
  </g>
  <ellipse cx="180" cy="582" rx="74" ry="14" fill="url(#floorShadow)"/>
  <g>
    %s
    %s
    <path d="%s" fill="url(#clay)" stroke="#C9C2B6" stroke-width="1.2"/>
    %s
  </g>
  <!-- Subtle tailoring princess & waist reference lines -->
  <g stroke="#C6BDB0" stroke-width="0.9" fill="none" opacity="0.72">
    <line x1="%d" y1="304" x2="%d" y2="304" stroke-dasharray="4 3"/>
    <line x1="180" y1="138" x2="180" y2="356" stroke-dasharray="2 4"/>
  </g>
</svg>`, headBlock, armsBlock, torsoPath, legsBlock, cx-waistHalf+2, cx+waistHalf-2)
}

func (s *Store) ensureBuiltinMannequins() error {
	dir := filepath.Join(s.MediaDir(), "mannequins")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	existing := make(map[string]int, len(s.state.Mannequins))
	for i, m := range s.state.Mannequins {
		existing[m.ID] = i
	}
	poseChanged, err := s.ensurePoseWearMannequins(existing)
	if err != nil {
		return err
	}
	changed := poseChanged
	for _, spec := range builtinMannequinSpecs() {
		full := filepath.Join(s.MediaDir(), filepath.FromSlash(spec.model.ImagePath))
		if err := writeFileAtomic(full, []byte(spec.svgBody), 0o644); err != nil {
			return err
		}
		if idx, ok := existing[spec.model.ID]; ok {
			if s.state.Mannequins[idx].PoseCategory == "" {
				s.state.Mannequins[idx].PoseCategory = spec.model.PoseCategory
				s.state.Mannequins[idx].PoseLine = spec.model.PoseLine
				changed = true
			}
		} else {
			existing[spec.model.ID] = len(s.state.Mannequins)
			s.state.Mannequins = append(s.state.Mannequins, spec.model)
			changed = true
		}
	}
	if s.state.Profile.ActiveMannequinID == "" && len(s.state.Mannequins) > 0 {
		s.state.Profile.ActiveMannequinID = s.state.Mannequins[0].ID
		changed = true
	}
	if changed {
		return s.persistLocked()
	}
	return nil
}

type demoGarmentSpec struct {
	id          string
	name        string
	category    model.GarmentCategory
	subCategory string
	colorHex    string
	colorName   string
	seasons     []model.Season
	styles      []string
	size        string
	brand       string
	fitNote     string
	shapeSVG    string
}

func demoGarmentSpecs() []demoGarmentSpec {
	return []demoGarmentSpec{
		{
			id: "demo-top-shirt", name: "法式垂感白衬衫", category: model.CategoryTop, subCategory: "衬衫",
			colorHex: "#F4F1EA", colorName: "象牙白",
			seasons: []model.Season{model.SeasonSpring, model.SeasonSummer, model.SeasonAutumn},
			styles:  []string{"极简", "通勤", "法式"}, size: "M", brand: "演示示例", fitNote: "微落肩宽松版型，可单穿或做叠穿内搭",
			shapeSVG: `<path d="M125 90 L165 72 L180 96 L195 72 L235 90 L282 142 L252 178 L228 152 L228 334 L132 334 L132 152 L108 178 L78 142 Z" fill="#F6F3EC" stroke="#CCC5B8" stroke-width="2.5"/><line x1="180" y1="96" x2="180" y2="334" stroke="#D8D1C4" stroke-width="2"/><circle cx="180" cy="145" r="3" fill="#B8B0A2"/><circle cx="180" cy="195" r="3" fill="#B8B0A2"/><circle cx="180" cy="245" r="3" fill="#B8B0A2"/>`,
		},
		{
			id: "demo-top-knit", name: "燕麦色羊绒圆领针织衫", category: model.CategoryTop, subCategory: "针织衫",
			colorHex: "#D9CEBD", colorName: "燕麦米",
			seasons: []model.Season{model.SeasonSpring, model.SeasonAutumn, model.SeasonWinter},
			styles:  []string{"极简", "休闲", "复古"}, size: "M", brand: "演示示例", fitNote: "柔软微廓形，修饰肩颈线条",
			shapeSVG: `<path d="M120 96 C145 112 215 112 240 96 L286 146 L256 184 L232 156 L232 328 L128 328 L128 156 L104 184 L74 146 Z" fill="#DDD2C1" stroke="#B6AA97" stroke-width="2.5"/><path d="M138 102 C160 120 200 120 222 102" fill="none" stroke="#AFA28E" stroke-width="5" stroke-linecap="round"/><rect x="128" y="308" width="104" height="20" fill="#CFC3B0" stroke="#B6AA97" stroke-width="1.5"/>`,
		},
		{
			id: "demo-outer-trench", name: "卡其长款双排扣风衣", category: model.CategoryOuterwear, subCategory: "风衣",
			colorHex: "#B89B74", colorName: "卡其棕",
			seasons: []model.Season{model.SeasonSpring, model.SeasonAutumn},
			styles:  []string{"通勤", "极简", "复古", "法式"}, size: "M", brand: "演示示例", fitNote: "过膝 H 型剪裁，配腰带可拉高腰线",
			shapeSVG: `<path d="M120 74 L162 62 L180 112 L198 62 L240 74 L292 146 L262 184 L240 158 L254 374 L106 374 L120 158 L98 184 L68 146 Z" fill="#C4A882" stroke="#967B56" stroke-width="2.5"/><path d="M148 68 L178 136 L142 132 Z M212 68 L182 136 L218 132 Z" fill="#B59770" stroke="#967B56" stroke-width="1.5"/><rect x="116" y="218" width="128" height="14" rx="3" fill="#A68860" stroke="#856B49" stroke-width="1.5"/><circle cx="160" cy="176" r="4" fill="#634E34"/><circle cx="200" cy="176" r="4" fill="#634E34"/><circle cx="160" cy="256" r="4" fill="#634E34"/><circle cx="200" cy="256" r="4" fill="#634E34"/>`,
		},
		{
			id: "demo-outer-blazer", name: "炭灰羊毛廓形西装", category: model.CategoryOuterwear, subCategory: "西装外套",
			colorHex: "#44474D", colorName: "炭黑色",
			seasons: []model.Season{model.SeasonSpring, model.SeasonAutumn, model.SeasonWinter},
			styles:  []string{"通勤", "商务正式", "极简", "轻奢"}, size: "M", brand: "演示示例", fitNote: "微垫肩收腰结构，显干练利落",
			shapeSVG: `<path d="M116 84 L160 68 L180 132 L200 68 L244 84 L288 152 L258 184 L236 160 L240 342 L120 342 L124 160 L102 184 L72 152 Z" fill="#464950" stroke="#2D2F34" stroke-width="2.5"/><path d="M156 72 L180 162 L144 136 Z M204 72 L180 162 L216 136 Z" fill="#373A40" stroke="#23252A" stroke-width="1.5"/><line x1="180" y1="162" x2="180" y2="342" stroke="#2D2F34" stroke-width="2"/><circle cx="174" cy="226" r="4.5" fill="#1F2024"/>`,
		},
		{
			id: "demo-bottom-denim", name: "复古深蓝高腰直筒牛仔裤", category: model.CategoryBottom, subCategory: "牛仔裤",
			colorHex: "#31496B", colorName: "丹宁蓝",
			seasons: []model.Season{model.SeasonSpring, model.SeasonSummer, model.SeasonAutumn, model.SeasonWinter},
			styles:  []string{"休闲", "复古", "街头", "法式"}, size: "27", brand: "演示示例", fitNote: "高腰九分直筒，修饰胯宽与腿型",
			shapeSVG: `<path d="M122 86 L238 86 L248 364 L196 364 L180 198 L164 364 L112 364 Z" fill="#355074" stroke="#223650" stroke-width="2.5"/><line x1="122" y1="108" x2="238" y2="108" stroke="#4D6C94" stroke-width="2"/><line x1="180" y1="108" x2="180" y2="176" stroke="#4D6C94" stroke-width="2"/>`,
		},
		{
			id: "demo-bottom-trousers", name: "垂坠羊毛黑色阔腿西裤", category: model.CategoryBottom, subCategory: "西裤",
			colorHex: "#242426", colorName: "曜石黑",
			seasons: []model.Season{model.SeasonSpring, model.SeasonAutumn, model.SeasonWinter},
			styles:  []string{"通勤", "极简", "商务正式", "轻奢"}, size: "M", brand: "演示示例", fitNote: "前中压褶垂坠面料，拉长下身比例",
			shapeSVG: `<path d="M124 84 L236 84 L256 366 L194 366 L180 194 L166 366 L104 366 Z" fill="#252528" stroke="#141416" stroke-width="2.5"/><line x1="146" y1="104" x2="136" y2="360" stroke="#3D3D42" stroke-width="1.6"/><line x1="214" y1="104" x2="224" y2="360" stroke="#3D3D42" stroke-width="1.6"/>`,
		},
		{
			id: "demo-onepiece-dress", name: "鼠尾草绿真丝收腰连衣裙", category: model.CategoryOnePiece, subCategory: "连衣裙",
			colorHex: "#7A9180", colorName: "鼠尾草绿",
			seasons: []model.Season{model.SeasonSpring, model.SeasonSummer, model.SeasonAutumn},
			styles:  []string{"法式", "轻奢", "约会轻奢", "极简"}, size: "M", brand: "演示示例", fitNote: "V 领高腰 A 字裙摆，显瘦显高",
			shapeSVG: `<path d="M142 78 L180 132 L218 78 L236 106 L216 196 L272 368 L88 368 L144 196 L124 106 Z" fill="#829A88" stroke="#5D7363" stroke-width="2.5"/><line x1="144" y1="196" x2="216" y2="196" stroke="#5D7363" stroke-width="2"/>`,
		},
		{
			id: "demo-shoes-loafers", name: "亮面牛皮黑色乐福鞋", category: model.CategoryShoes, subCategory: "乐福鞋",
			colorHex: "#201F1E", colorName: "曜石黑",
			seasons: []model.Season{model.SeasonSpring, model.SeasonAutumn, model.SeasonWinter},
			styles:  []string{"通勤", "复古", "极简", "商务正式", "法式"}, size: "38", brand: "演示示例", fitNote: "微方头厚底 2.5cm，百搭显脚瘦",
			shapeSVG: `<path d="M74 252 C78 212 128 206 168 206 L216 206 C252 206 286 226 288 260 L288 282 L72 282 Z" fill="#232221" stroke="#111010" stroke-width="2.5"/><rect x="72" y="274" width="216" height="16" rx="4" fill="#3A3836"/><path d="M150 206 L196 206 L192 224 L154 224 Z" fill="#464340"/>`,
		},
		{
			id: "demo-shoes-sneakers", name: "复古米白翻毛皮德训鞋", category: model.CategoryShoes, subCategory: "运动鞋",
			colorHex: "#EAE5DA", colorName: "象牙白",
			seasons: []model.Season{model.SeasonSpring, model.SeasonSummer, model.SeasonAutumn},
			styles:  []string{"休闲", "街头", "复古", "运动"}, size: "38", brand: "演示示例", fitNote: "生胶低帮轻盈版型，通勤步履轻松",
			shapeSVG: `<path d="M68 248 C76 210 120 198 164 198 L210 210 C252 216 288 232 292 266 L68 266 Z" fill="#EFEBE1" stroke="#BEB6A6" stroke-width="2.5"/><path d="M138 220 L182 220 L172 246 L128 246 Z" fill="#D5CEC0"/><rect x="66" y="264" width="228" height="20" rx="6" fill="#C49C6E" stroke="#9B774D" stroke-width="2"/>`,
		},
		{
			id: "demo-bag-tote", name: "焦糖棕植鞣皮托特包", category: model.CategoryBag, subCategory: "托特包",
			colorHex: "#8C5432", colorName: "焦糖棕",
			seasons: []model.Season{model.SeasonSpring, model.SeasonSummer, model.SeasonAutumn, model.SeasonWinter},
			styles:  []string{"通勤", "复古", "法式", "轻奢"}, size: "均码", brand: "演示示例", fitNote: "可装 14 寸电脑，挺括有型",
			shapeSVG: `<path d="M132 164 C132 96 228 96 228 164" fill="none" stroke="#784426" stroke-width="10" stroke-linecap="round"/><path d="M90 162 L270 162 L252 346 L108 346 Z" fill="#965A36" stroke="#6E3E22" stroke-width="2.5"/><line x1="100" y1="202" x2="260" y2="202" stroke="#7A4628" stroke-width="2"/>`,
		},
		{
			id: "demo-head-cap", name: "深海军蓝刺绣棒球帽", category: model.CategoryHeadwear, subCategory: "鸭舌帽",
			colorHex: "#243652", colorName: "海军蓝",
			seasons: []model.Season{model.SeasonSpring, model.SeasonSummer, model.SeasonAutumn},
			styles:  []string{"休闲", "街头", "运动"}, size: "均码", brand: "演示示例", fitNote: "加长帽檐修饰脸型，点缀松弛感",
			shapeSVG: `<path d="M96 238 C96 156 244 156 244 238 Z" fill="#2A3E5E" stroke="#1A2940" stroke-width="2.5"/><path d="M92 238 C160 226 244 232 296 254 C252 266 154 260 92 238 Z" fill="#1F314D" stroke="#152236" stroke-width="2"/><circle cx="170" cy="176" r="5" fill="#1A2940"/>`,
		},
		{
			id: "demo-acc-belt", name: "酒红金扣极简皮腰带", category: model.CategoryAccessory, subCategory: "腰带",
			colorHex: "#6F2B34", colorName: "酒红色",
			seasons: []model.Season{model.SeasonSpring, model.SeasonSummer, model.SeasonAutumn, model.SeasonWinter},
			styles:  []string{"通勤", "复古", "法式", "轻奢"}, size: "均码", brand: "演示示例", fitNote: "用于明示高腰线，提升复古质感",
			shapeSVG: `<ellipse cx="180" cy="216" rx="108" ry="62" fill="none" stroke="#762E38" stroke-width="22"/><rect x="156" y="256" width="48" height="36" rx="6" fill="none" stroke="#C5A059" stroke-width="7"/>`,
		},
	}
}

func renderDemoGarmentSVG(spec demoGarmentSpec) string {
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 360 440" width="360" height="440">
  <defs>
    <linearGradient id="cardBg" x1="0" y1="0" x2="0" y2="1">
      <stop offset="0%%" stop-color="#FAF8F4"/>
      <stop offset="100%%" stop-color="#F0ECE3"/>
    </linearGradient>
  </defs>
  <rect width="360" height="440" fill="url(#cardBg)"/>
  <g>%s</g>
  <rect x="20" y="394" width="12" height="12" rx="6" fill="%s" stroke="#C8C0B2" stroke-width="1"/>
  <text x="40" y="404" fill="#7C756A" font-family="system-ui, -apple-system, sans-serif" font-size="11">演示示例 · %s</text>
</svg>`, spec.shapeSVG, spec.colorHex, spec.subCategory)
}

// LoadDemoWardrobe inserts curated demo items (marked IsDemo=true) if not already present.
func (s *Store) LoadDemoWardrobe() ([]model.GarmentItem, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	dir := filepath.Join(s.MediaDir(), "items")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}

	existing := make(map[string]bool, len(s.state.Items))
	for _, it := range s.state.Items {
		existing[it.ID] = true
	}

	now := time.Now().UTC().Format(time.RFC3339)
	for _, spec := range demoGarmentSpecs() {
		relPath := filepath.ToSlash(filepath.Join("items", spec.id+".svg"))
		fullPath := filepath.Join(s.MediaDir(), filepath.FromSlash(relPath))
		if _, err := os.Stat(fullPath); err != nil {
			if err := writeFileAtomic(fullPath, []byte(renderDemoGarmentSVG(spec)), 0o644); err != nil {
				return nil, err
			}
		}
		if existing[spec.id] {
			continue
		}
		s.state.Items = append(s.state.Items, model.GarmentItem{
			ID:          spec.id,
			Name:        spec.name,
			Category:    spec.category,
			SubCategory: spec.subCategory,
			ImagePath:   relPath,
			ColorHex:    spec.colorHex,
			ColorName:   spec.colorName,
			Seasons:     spec.seasons,
			Styles:      spec.styles,
			Size:        spec.size,
			Brand:       spec.brand,
			FitNote:     spec.fitNote,
			IsDemo:      true,
			CreatedAt:   now,
			UpdatedAt:   now,
		})
	}
	if err := s.persistLocked(); err != nil {
		return nil, err
	}
	return s.hydrateItemsLocked(s.state.Items), nil
}

// ClearDemoWardrobe removes only items tagged IsDemo=true.
func (s *Store) ClearDemoWardrobe() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	kept := make([]model.GarmentItem, 0, len(s.state.Items))
	for _, it := range s.state.Items {
		if it.IsDemo {
			continue
		}
		kept = append(kept, it)
	}
	s.state.Items = kept
	return s.persistLocked()
}
