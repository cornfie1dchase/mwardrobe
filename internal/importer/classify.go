package importer

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"mwardrobe/internal/model"
)

// RawOrderItem represents a normalized order entry extracted from Taobao / e-commerce pages or JSON exports.
type RawOrderItem struct {
	OrderID   string   `json:"orderId,omitempty"`
	OrderDate string   `json:"orderDate,omitempty"`
	Title     string   `json:"title"`
	SKU       string   `json:"sku,omitempty"`
	Shop      string   `json:"shop,omitempty"`
	ImageURL  string   `json:"imageUrl"`
	Images    []string `json:"images,omitempty"`
	ItemURL   string   `json:"itemUrl,omitempty"`
	Price     string   `json:"price,omitempty"`
}

type categoryRule struct {
	category    model.GarmentCategory
	subCategory string
	keywords    []string
}

var apparelRules = []categoryRule{
	// Shoes
	{model.CategoryShoes, "乐福鞋", []string{"乐福鞋", "豆豆鞋", "莫卡辛"}},
	{model.CategoryShoes, "德训鞋", []string{"德训鞋"}},
	{model.CategoryShoes, "切尔西靴", []string{"切尔西靴", "马丁靴", "短靴", "雪地靴", "长筒靴", "骑士靴", "皮靴", "靴子"}},
	{model.CategoryShoes, "高跟鞋", []string{"高跟鞋", "玛丽珍", "猫跟", "单鞋", "芭蕾舞鞋"}},
	{model.CategoryShoes, "凉鞋", []string{"凉鞋", "拖鞋", "勃肯", "洞洞鞋", "穆勒鞋"}},
	{model.CategoryShoes, "帆布鞋", []string{"帆布鞋", "板鞋"}},
	{model.CategoryShoes, "运动鞋", []string{"运动鞋", "跑鞋", "老爹鞋", "球鞋", "休闲鞋", "小白鞋", "鞋", "sneaker", "boots", "loafer"}},

	// One-piece
	{model.CategoryOnePiece, "吊带裙", []string{"吊带裙", "吊带连衣裙"}},
	{model.CategoryOnePiece, "针织长裙", []string{"针织连衣裙", "针织长裙", "毛衣裙"}},
	{model.CategoryOnePiece, "连体裤", []string{"连体裤", "背带裤", "背带裙", "工装连体"}},
	{model.CategoryOnePiece, "两件套装", []string{"两件套", "三件套", "套装裙", "西装套装"}},
	{model.CategoryOnePiece, "连衣裙", []string{"连衣裙", "长裙", "茶歇裙", "法式裙", "衬衫裙", "礼服裙", "dress"}},

	// Outerwear
	{model.CategoryOuterwear, "羽绒服", []string{"羽绒服", "棉服", "棉衣", "派克服", "冲锋衣"}},
	{model.CategoryOuterwear, "羊毛大衣", []string{"大衣", "毛呢", "羊绒大衣", "双面呢", "呢子"}},
	{model.CategoryOuterwear, "风衣", []string{"风衣", "长款外套", "trench"}},
	{model.CategoryOuterwear, "西装外套", []string{"西装", "西服", "小香风", "blazer"}},
	{model.CategoryOuterwear, "皮衣", []string{"皮衣", "皮夹克", "机车服"}},
	{model.CategoryOuterwear, "针织开衫", []string{"开衫", "毛衣外套", "针织外套"}},
	{model.CategoryOuterwear, "夹克", []string{"夹克", "外套", "棒球服", "飞行员", "牛仔外套", "防晒衣", "马甲", "jacket", "coat"}},

	// Bottom
	{model.CategoryBottom, "牛仔裤", []string{"牛仔裤", "denim", "jeans"}},
	{model.CategoryBottom, "西裤", []string{"西裤", "西装裤", "烟管裤", "直筒西裤"}},
	{model.CategoryBottom, "阔腿裤", []string{"阔腿裤", "拖地裤", "垂感裤", "香蕉裤", "弯刀裤"}},
	{model.CategoryBottom, "工装裤", []string{"工装裤", "降落伞裤", "伞兵裤", "束脚裤"}},
	{model.CategoryBottom, "休闲短裤", []string{"短裤", "五分裤", "热裤", "百慕大"}},
	{model.CategoryBottom, "百褶裙", []string{"百褶裙", "格裙"}},
	{model.CategoryBottom, "半身裙", []string{"半身裙", "半裙", "伞裙", "包臀裙", "a字裙", "鱼尾裙", "短裙", "skirt"}},
	{model.CategoryBottom, "休闲裤", []string{"休闲裤", "卫裤", "运动裤", "直筒裤", "长裤", "裤子", "打底裤", "瑜伽裤", "pants", "trousers"}},

	// Top
	{model.CategoryTop, "衬衫", []string{"衬衫", "衬衣", "牛津纺", "shirt"}},
	{model.CategoryTop, "针织衫", []string{"针织衫", "毛衣", "羊绒衫", "羊毛衫", "打底毛衣", "sweater", "knit"}},
	{model.CategoryTop, "卫衣", []string{"卫衣", "连帽衫", "hoodie", "sweatshirt"}},
	{model.CategoryTop, "Polo衫", []string{"polo", "保罗衫", "翻领t"}},
	{model.CategoryTop, "高领打底", []string{"打底衫", "高领", "半高领", "秋衣", "保暖内衣"}},
	{model.CategoryTop, "背心", []string{"背心", "吊带", "抹胸", "小衫", "camisole", "tank"}},
	{model.CategoryTop, "T恤", []string{"t恤", "短袖", "长袖", "上衣", "体恤", "tee", "top", "blouse"}},

	// Headwear
	{model.CategoryHeadwear, "棒球帽", []string{"棒球帽", "鸭舌帽"}},
	{model.CategoryHeadwear, "渔夫帽", []string{"渔夫帽", "盆帽", "防晒帽", "遮阳帽", "草帽"}},
	{model.CategoryHeadwear, "贝雷帽", []string{"贝雷帽", "画家帽", "报童帽"}},
	{model.CategoryHeadwear, "针织冷帽", []string{"毛线帽", "冷帽", "针织帽", "瓜皮帽", "雷锋帽"}},
	{model.CategoryHeadwear, "墨镜", []string{"墨镜", "太阳镜", "眼镜框", "平光镜"}},
	{model.CategoryHeadwear, "发饰", []string{"发箍", "发夹", "抓夹", "头绳", "丝带发圈"}},

	// Bag
	{model.CategoryBag, "托特包", []string{"托特包", "通勤包", "大包", "帆布包", "tote"}},
	{model.CategoryBag, "腋下包", []string{"腋下包", "法棍包", "月牙包", "饺子包"}},
	{model.CategoryBag, "斜挎包", []string{"斜挎包", "单肩包", "链条包", "水桶包", "相机包", "马鞍包"}},
	{model.CategoryBag, "双肩包", []string{"双肩包", "书包", "背包", "backpack"}},
	{model.CategoryBag, "邮差包", []string{"邮差包", "公文包", "剑桥包"}},
	{model.CategoryBag, "手拿包", []string{"手拿包", "手提包", "波士顿包", "包袋", "女包", "男包", "包包"}},

	// Accessory
	{model.CategoryAccessory, "腰带", []string{"腰带", "皮带", "裤带", "belt"}},
	{model.CategoryAccessory, "围巾", []string{"围巾", "披肩", "丝巾", "围脖", "scarf"}},
	{model.CategoryAccessory, "腕表", []string{"手表", "腕表", "表带"}},
	{model.CategoryAccessory, "项链", []string{"项链", "锁骨链", "吊坠", "毛衣链"}},
	{model.CategoryAccessory, "耳饰", []string{"耳环", "耳钉", "耳夹", "耳骨夹"}},
	{model.CategoryAccessory, "袜子", []string{"袜子", "堆堆袜", "中筒袜", "船袜", "长筒袜", "连裤袜"}},
	{model.CategoryAccessory, "领带", []string{"领带", "领结", "胸针", "手链", "手镯", "戒指", "手套"}},
}

var nonApparelBlocklist = []string{
	"手机壳", "数据线", "充电器", "充电宝", "耳机", "键盘", "鼠标", "钢化膜",
	"洗衣液", "洗发水", "沐浴露", "牙膏", "纸巾", "抽纸", "垃圾袋", "湿巾",
	"零食", "咖啡", "茶叶", "牛奶", "面包", "饼干", "水果", "猫粮", "狗粮",
	"面膜", "口红", "防晒霜", "精华", "洗面奶", "护手霜", "香水",
	"收纳箱", "衣架", "拖把", "水杯", "保温杯", "台灯", "插座", "电池",
	"书本", "绘本", "笔记本", "圆珠笔", "玩具", "盲盒", "手办",
}

var knownColors = []struct {
	name string
	hex  string
}{
	{"米白", "#F3EFE6"}, {"奶白", "#F7F4EC"}, {"象牙白", "#F5F2E9"}, {"白色", "#F5F5F5"}, {"白", "#F5F5F5"},
	{"炭黑", "#202124"}, {"黑色", "#18181B"}, {"黑", "#18181B"},
	{"深灰", "#4B4E54"}, {"炭灰", "#3F4248"}, {"浅灰", "#B9BDC4"}, {"麻灰", "#9CA0A8"}, {"灰色", "#7C8088"}, {"灰", "#7C8088"},
	{"燕麦", "#DDD4C4"}, {"卡其", "#C4B196"}, {"杏色", "#E6D3B8"}, {"米色", "#E7DEC8"}, {"驼色", "#B68E63"},
	{"焦糖", "#9B5E36"}, {"咖啡", "#6B4A35"}, {"棕色", "#7A5238"}, {"咖色", "#6F4E37"}, {"美拉德", "#7C4D32"},
	{"藏青", "#26344B"}, {"藏蓝", "#24344D"}, {"雾霾蓝", "#7B93AB"}, {"牛仔蓝", "#4F6E91"}, {"天蓝", "#7BAAD6"}, {"蓝色", "#3B669C"}, {"蓝", "#3B669C"},
	{"酒红", "#6F2232"}, {"勃艮第", "#6A1E2E"}, {"枣红", "#7A2832"}, {"红色", "#B83333"}, {"红", "#B83333"},
	{"豆沙粉", "#C98D91"}, {"浅粉", "#ECC6CE"}, {"粉色", "#DF9AA8"}, {"粉", "#DF9AA8"},
	{"军绿", "#56634A"}, {"橄榄绿", "#636B46"}, {"墨绿", "#24473A"}, {"牛油果绿", "#8DA675"}, {"绿色", "#4E7A5B"}, {"绿", "#4E7A5B"},
	{"鹅黄", "#EBD688"}, {"姜黄", "#C99A3B"}, {"黄色", "#DFB94C"},
	{"香芋紫", "#B19EC7"}, {"紫色", "#7A5B9A"},
	{"银色", "#C8CCD2"}, {"金色", "#D1AE6C"},
}

var (
	taobaoThumbSuffixRe = regexp.MustCompile(`(?i)(_\d+x\d+(?:q\d+)?(?:\.(?:jpg|jpeg|png|webp))?(?:_\.webp)?|_sum\.jpg|_b\.jpg)$`)
	sizeTokenRe         = regexp.MustCompile(`(?i)(?:^|[\s/;；,，:：(\[【])((?:XXS|XS|S|M|L|XL|2XL|XXL|3XL|XXXL|4XL|均码|F码|FREE|One\s?Size|[234][0-9](?:\.5)?码?|[1][5-9][05]/[0-9]{2,3}[A-Z]?))(?:$|[\s/;；,，)\]】])`)
	promoNoiseRe        = regexp.MustCompile(`【[^】]*】|\[[^\]]*\]|(?:包邮|现货|新款|202[0-9]|春季|夏季|秋季|冬季|春夏|秋冬|韩版|显瘦|百搭|网红|同款|热卖|清仓|官方正品|旗舰店|专柜)`)
	multiSpaceRe        = regexp.MustCompile(`\s+`)
)

// NormalizeImageURL upgrades Taobao/Tmall thumbnail URLs to high-resolution original product/SKU images.
func NormalizeImageURL(raw string) string {
	u := strings.TrimSpace(raw)
	if u == "" {
		return ""
	}
	if strings.HasPrefix(u, "//") {
		u = "https:" + u
	}
	// Strip Taobao/Tmall CDN thumbnail size suffix such as _80x80.jpg, _200x200q90.jpg_.webp
	if strings.Contains(u, "alicdn.com") || strings.Contains(u, "tbcdn.cn") || strings.Contains(u, "taobao.com") {
		u = taobaoThumbSuffixRe.ReplaceAllString(u, "")
		u = strings.TrimSuffix(u, "_.webp")
	}
	return u
}

// ParseRawOrderItem converts a raw e-commerce order item into an ImportCandidate with apparel classification,
// SKU color/size extraction, brand detection, and season inference.
func ParseRawOrderItem(raw RawOrderItem, source string, idx int) model.ImportCandidate {
	title := strings.TrimSpace(raw.Title)
	sku := strings.TrimSpace(raw.SKU)
	combined := title + " " + sku

	cat, subCat, isApparel := ClassifyApparel(combined)
	colorName, colorHex := ExtractColor(sku)
	if colorName == "" {
		colorName, colorHex = ExtractColor(title)
	}
	if colorName == "" {
		colorName = "中性色"
		colorHex = "#8C857B"
	}

	size := ExtractSize(sku)
	if size == "" {
		size = ExtractSize(title)
	}

	seasons := InferSeasons(combined, raw.OrderDate)
	styles := InferStyles(combined)
	cleanName := CleanGarmentTitle(title, colorName, subCat)
	brand := CleanShopBrand(raw.Shop)

	mainImg := NormalizeImageURL(raw.ImageURL)
	candImgs := make([]string, 0, len(raw.Images)+1)
	seenImg := map[string]bool{}
	if mainImg != "" {
		candImgs = append(candImgs, mainImg)
		seenImg[mainImg] = true
	}
	for _, im := range raw.Images {
		nu := NormalizeImageURL(im)
		if nu != "" && !seenImg[nu] {
			seenImg[nu] = true
			candImgs = append(candImgs, nu)
		}
	}
	if mainImg == "" && len(candImgs) > 0 {
		mainImg = candImgs[0]
	}

	fitNote := ""
	if sku != "" {
		fitNote = "SKU: " + sku
	}

	return model.ImportCandidate{
		ID:                 fmt.Sprintf("cand-%d-%d", time.Now().UnixNano(), idx),
		Source:             source,
		SourceURL:          strings.TrimSpace(raw.ItemURL),
		OrderID:            strings.TrimSpace(raw.OrderID),
		OrderDate:          strings.TrimSpace(raw.OrderDate),
		Name:               cleanName,
		RawTitle:           title,
		Category:           cat,
		SubCategory:        subCat,
		ImageURL:           mainImg,
		CandidateImageURLs: candImgs,
		ColorHex:           colorHex,
		ColorName:          colorName,
		Seasons:            seasons,
		Styles:             styles,
		Size:               size,
		Brand:              brand,
		FitNote:            fitNote,
		IsApparel:          isApparel,
		Selected:           isApparel && mainImg != "",
	}
}

// ClassifyApparel maps a product title/SKU to one of the 8 wardrobe categories and indicates whether it is apparel.
func ClassifyApparel(text string) (model.GarmentCategory, string, bool) {
	low := strings.ToLower(strings.TrimSpace(text))
	if low == "" {
		return model.CategoryTop, "", false
	}
	for _, blocked := range nonApparelBlocklist {
		if strings.Contains(low, blocked) {
			return model.CategoryAccessory, "", false
		}
	}
	for _, rule := range apparelRules {
		for _, kw := range rule.keywords {
			if strings.Contains(low, strings.ToLower(kw)) {
				return rule.category, rule.subCategory, true
			}
		}
	}
	return model.CategoryTop, "", false
}

// ExtractColor finds the first recognized color name and hex code in a SKU or title string.
func ExtractColor(text string) (string, string) {
	for _, c := range knownColors {
		if strings.Contains(text, c.name) {
			return c.name, c.hex
		}
	}
	return "", ""
}

// ExtractSize extracts standard clothing or EU shoe sizes from SKU metadata.
func ExtractSize(text string) string {
	m := sizeTokenRe.FindStringSubmatch(" " + text + " ")
	if len(m) >= 2 {
		return strings.ToUpper(strings.TrimSpace(m[1]))
	}
	return ""
}

// InferSeasons guesses suitable seasons from garment keywords and optional order date.
func InferSeasons(text string, orderDate string) []model.Season {
	low := strings.ToLower(text)
	seen := map[model.Season]bool{}
	var out []model.Season
	add := func(s model.Season) {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}

	if strings.Contains(low, "羽绒") || strings.Contains(low, "加绒") || strings.Contains(low, "毛呢") || strings.Contains(low, "大衣") || strings.Contains(low, "冬") || strings.Contains(low, "羊绒") {
		add(model.SeasonWinter)
		add(model.SeasonAutumn)
	}
	if strings.Contains(low, "短袖") || strings.Contains(low, "吊带") || strings.Contains(low, "凉鞋") || strings.Contains(low, "短裤") || strings.Contains(low, "防晒") || strings.Contains(low, "夏") || strings.Contains(low, "薄款") {
		add(model.SeasonSummer)
	}
	if strings.Contains(low, "春秋") || strings.Contains(low, "风衣") || strings.Contains(low, "西装") || strings.Contains(low, "针织") || strings.Contains(low, "衬衫") || strings.Contains(low, "卫衣") {
		add(model.SeasonSpring)
		add(model.SeasonAutumn)
	}
	if len(out) > 0 {
		return out
	}

	// Fallback: infer from order date month if present (YYYY-MM-DD)
	if len(orderDate) >= 7 {
		if t, err := time.Parse("2006-01", orderDate[:7]); err == nil {
			switch t.Month() {
			case time.March, time.April, time.May:
				return []model.Season{model.SeasonSpring, model.SeasonAutumn}
			case time.June, time.July, time.August:
				return []model.Season{model.SeasonSummer}
			case time.September, time.October, time.November:
				return []model.Season{model.SeasonAutumn, model.SeasonSpring}
			default:
				return []model.Season{model.SeasonWinter, model.SeasonAutumn}
			}
		}
	}
	return []model.Season{model.SeasonSpring, model.SeasonAutumn}
}

// InferStyles maps common e-commerce style terms to MWardrobe's style tags.
func InferStyles(text string) []string {
	pairs := []struct {
		tag string
		kws []string
	}{
		{"极简", []string{"极简", "基础", "纯色", "简约", "cleanfit"}},
		{"通勤", []string{"通勤", "职场", "气质", "ol", "西装", "衬衫"}},
		{"法式", []string{"法式", "茶歇", "浪漫", "小香风"}},
		{"复古", []string{"复古", "vintage", "港风", "美式", "做旧"}},
		{"休闲", []string{"休闲", "宽松", "慵懒", "日常", "卫衣", "牛仔"}},
		{"街头", []string{"街头", "潮牌", "工装", "hiphop", "oversize"}},
		{"轻奢", []string{"轻奢", "真丝", "羊绒", "桑蚕丝", "高定"}},
		{"商务正式", []string{"商务", "正装", "礼服", "西服"}},
		{"运动", []string{"运动", "跑步", "户外", "瑜伽", "健身", "冲锋衣"}},
		{"日系叠穿", []string{"日系", "叠穿", "文艺", "森系", "学院"}},
	}
	low := strings.ToLower(text)
	var out []string
	for _, p := range pairs {
		for _, kw := range p.kws {
			if strings.Contains(low, kw) {
				out = append(out, p.tag)
				break
			}
		}
		if len(out) >= 3 {
			break
		}
	}
	if len(out) == 0 {
		out = []string{"极简", "休闲"}
	}
	return out
}

// CleanGarmentTitle shortens noisy e-commerce titles into a clean wardrobe item name.
func CleanGarmentTitle(raw, colorName, subCat string) string {
	s := promoNoiseRe.ReplaceAllString(raw, " ")
	s = multiSpaceRe.ReplaceAllString(strings.TrimSpace(s), " ")
	runes := []rune(s)
	if len(runes) > 18 {
		s = strings.TrimSpace(string(runes[:18]))
	}
	if s == "" {
		if colorName != "" && subCat != "" {
			return colorName + subCat
		}
		if subCat != "" {
			return subCat
		}
		return "未命名单品"
	}
	return s
}

// CleanShopBrand normalizes store names by stripping common suffixes like "官方旗舰店".
func CleanShopBrand(shop string) string {
	s := strings.TrimSpace(shop)
	for _, suffix := range []string{"官方旗舰店", "旗舰店", "专卖店", "自营店", "官方店", "男装店", "女装店", "品牌店"} {
		s = strings.TrimSuffix(s, suffix)
	}
	return strings.TrimSpace(s)
}
