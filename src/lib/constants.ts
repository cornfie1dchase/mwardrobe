export interface CategoryMeta {
  id: string;
  label: string;
  shortLabel: string;
  bodyZone: string;
  subCategories: string[];
}

export const GARMENT_CATEGORIES: CategoryMeta[] = [
  {
    id: "headwear",
    label: "帽饰 / 头部",
    shortLabel: "帽饰",
    bodyZone: "头部",
    subCategories: ["棒球帽", "渔夫帽", "贝雷帽", "针织冷帽", "墨镜", "发饰"],
  },
  {
    id: "outerwear",
    label: "外套 / 大衣",
    shortLabel: "外套",
    bodyZone: "外层",
    subCategories: ["风衣", "西装外套", "羊毛大衣", "夹克", "针织开衫", "羽绒服", "皮衣"],
  },
  {
    id: "top",
    label: "上装 / 内搭",
    shortLabel: "上装",
    bodyZone: "上身",
    subCategories: ["衬衫", "T恤", "针织衫", "卫衣", "高领打底", "Polo衫", "背心"],
  },
  {
    id: "bottom",
    label: "下装 / 裤裙",
    shortLabel: "下装",
    bodyZone: "下身",
    subCategories: ["牛仔裤", "西裤", "阔腿裤", "半身裙", "工装裤", "休闲短裤", "百褶裙"],
  },
  {
    id: "onepiece",
    label: "连体 / 连衣裙",
    shortLabel: "连衣裙",
    bodyZone: "全身",
    subCategories: ["连衣裙", "吊带裙", "连体裤", "针织长裙", "两件套装"],
  },
  {
    id: "shoes",
    label: "鞋履 / 足部",
    shortLabel: "鞋履",
    bodyZone: "足部",
    subCategories: ["乐福鞋", "运动鞋", "德训鞋", "短靴", "切尔西靴", "高跟鞋", "凉鞋", "帆布鞋"],
  },
  {
    id: "bag",
    label: "包袋 / 手袋",
    shortLabel: "包袋",
    bodyZone: "随身",
    subCategories: ["托特包", "腋下包", "斜挎包", "双肩包", "邮差包", "手拿包"],
  },
  {
    id: "accessory",
    label: "配饰 / 细节",
    shortLabel: "配饰",
    bodyZone: "点缀",
    subCategories: ["腰带", "围巾", "腕表", "项链", "耳饰", "袜子", "领带"],
  },
];

export const CATEGORY_MAP: Record<string, CategoryMeta> = Object.fromEntries(
  GARMENT_CATEGORIES.map((c) => [c.id, c]),
);

export const SEASONS = [
  { id: "spring", label: "春" },
  { id: "summer", label: "夏" },
  { id: "autumn", label: "秋" },
  { id: "winter", label: "冬" },
];

export const STYLE_TAGS = [
  "极简",
  "通勤",
  "法式",
  "复古",
  "休闲",
  "街头",
  "轻奢",
  "商务正式",
  "运动",
  "日系叠穿",
];

export const OCCASIONS = [
  "日常通勤",
  "周末约会",
  "城市漫步",
  "正式会议",
  "差旅出行",
  "聚会晚宴",
  "户外休闲",
];

export const TEMPERATURE_OPTIONS = [
  { id: "cold", label: "寒冷", range: "< 10°C" },
  { id: "cool", label: "微凉", range: "10 – 18°C" },
  { id: "mild", label: "舒适", range: "18 – 25°C" },
  { id: "hot", label: "炎热", range: "> 25°C" },
];

export const BODY_SHAPES = [
  { id: "hourglass", label: "沙漏型", desc: "肩臀接近、腰线纤细明显" },
  { id: "pear", label: "梨型", desc: "肩窄腰细、胯部与大腿较丰满" },
  { id: "inverted_triangle", label: "倒三角型", desc: "肩线宽阔、下身修长偏窄" },
  { id: "rectangle", label: "矩形直筒", desc: "肩腰臀宽度接近、线条利落" },
  { id: "apple", label: "苹果型", desc: "上身丰满、四肢纤细" },
  { id: "balanced", label: "匀称标准", desc: "上下比例协调自然" },
];

export const SKIN_TONES = [
  { id: "cool_fair", label: "冷白皮", hex: "#F6E4DE" },
  { id: "neutral", label: "自然中性", hex: "#EAD2BE" },
  { id: "warm_medium", label: "暖黄皮", hex: "#DFBE9B" },
  { id: "olive_tan", label: "小麦健康", hex: "#C29973" },
  { id: "deep", label: "深邃古铜", hex: "#8B6043" },
];

export const GENDER_OPTIONS = [
  { id: "female", label: "女装比例" },
  { id: "male", label: "男装比例" },
  { id: "unisex", label: "无性别混搭" },
];

export const AI_PROVIDER_PRESETS = [
  {
    name: "OpenAI (GPT-4o)",
    endpoint: "https://api.openai.com/v1",
    model: "gpt-4o-mini",
    useVision: true,
  },
  {
    name: "DeepSeek",
    endpoint: "https://api.deepseek.com/v1",
    model: "deepseek-chat",
    useVision: false,
  },
  {
    name: "通义千问 (DashScope)",
    endpoint: "https://dashscope.aliyuncs.com/compatible-mode/v1",
    model: "qwen-vl-plus",
    useVision: true,
  },
  {
    name: "SiliconFlow 硅基流动",
    endpoint: "https://api.siliconflow.cn/v1",
    model: "Qwen/Qwen2.5-VL-72B-Instruct",
    useVision: true,
  },
  {
    name: "本地 Ollama",
    endpoint: "http://127.0.0.1:11434/v1",
    model: "qwen2.5:7b",
    useVision: false,
  },
];
