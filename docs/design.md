# MWardrobe — 个人衣橱与 AI 风格搭配多端应用设计文档

## 1. 产品定位与 MVP 范围

**MWardrobe** 是一款基于 [MyGo](https://mygo.run) 构建的本地优先（Local-First）、多端统一（macOS / Windows / Linux / iOS / Android）的个人衣橱与 AI 风格搭配应用。

### MVP 核心闭环
1. **分部位单品数字化入库**：按人体穿着部位（帽饰、外套、上装、下装、连体/连衣裙、鞋履、包袋、配饰）上传服装与鞋履照片，Go 后端自动校验格式、持久化原图并提取衣物主色调。
2. **个人体形与白模工作室**：录入身高、体重、肩宽、三围、腿长、鞋码、体型轮廓、肤色色调、风格偏好与避雷项；内置 12 组参考 [衣姿 PoseWear](https://posewear.pages.dev/) 的常用穿搭姿态白模（每组含正面、斜侧、侧面、俯拍、仰拍 5 个本地离线 WebP 视角及中英文 Prompt）与 5 套基础体型比例人台，同时支持上传自定义白模或个人全身参考照。
3. **AI 多风格智能搭配**：结合衣橱现有单品、个人体形特征、场景、温度与锁定单品，生成 1–3 套完整穿搭方案；支持 **OpenAI 兼容多模态大模型**（含 Vision 图片输入）与 **本地规则造型引擎**（无 API Key 或离线时立即可用）。
4. **可视化白模穿搭板与方案库**：提供「白模结构视图（含五视角切换）」与「杂志平铺视图」双模式预览，支持按部位微调替换单品并保存到穿搭库。

---

## 2. 技术架构与多端适配策略

### 2.1 为什么选择 MyGo + Web Frontend
| 维度 | MyGo Web Frontend + Go 后端 | 纯 Go Native UI |
| --- | --- | --- |
| 富媒体画廊与白模叠层画布 | CSS Grid / SVG 锚点 / 拖拽上传 / 响应式极成熟 | 需手写大量自定义绘制与图片裁切逻辑 |
| 多端覆盖 | 同一套 Go + React 前端运行于 macOS / Windows / Linux / iOS / Android | 同样支持，但移动端触摸与表单生态较新 |
| 体积与性能 | Go 无 cgo 单二进制 + 系统自带 WebView（WKWebView / WebView2 / WebKitGTK） | 略更轻量 |
| 类型安全 IPC | `mygo generate` 自动将 Go 结构体与服务生成为 `src/mygo.ts` | 直接调用 Go |

**结论**：MVP 采用 **Go 后端核心 + React/TypeScript/Vite 响应式前端**，充分利用 MyGo 的自动绑定生成、自定义媒体协议、系统原生文件选择器/移动端相册插件、以及系统钥匙串密钥存储。

### 2.2 分层架构
```
┌────────────────────────────────────────────────────────────────┐
│  WebView UI (React 19 + TypeScript + Vite)                     │
│  Desktop 隐藏标题栏+侧栏  |  Mobile 安全区+底栏                 │
│  [衣橱单品库]  [AI 搭配工作室]  [搭配方案库]  [体形与白模]  [设置] │
└────────────────────────────┬───────────────────────────────────┘
                             │ Type-safe IPC (`src/mygo.ts`)
                             │ Custom Protocol (`media://localhost/...`)
┌────────────────────────────▼───────────────────────────────────┐
│  MyGo Bound Services (`internal/service`)                      │
│  - WardrobeService  (单品 CRUD、选图/上传、演示数据导入)         │
│  - ProfileService   (体形档案、内置/自定义白模管理)              │
│  - OutfitService    (AI 搭配生成、方案保存/微调/收藏)            │
│  - SettingsService  (AI 提供商配置、Keychain 密钥、连接测试)     │
└──────────────┬─────────────────────────────┬───────────────────┘
               │                             │
┌──────────────▼──────────────┐  ┌───────────▼───────────────────┐
│  Local Store & Media        │  │  AI Stylist Engine            │
│  (`internal/store`)         │  │  (`internal/ai`)              │
│  - 原子落盘 JSON 数据仓库    │  │  - OpenAI 兼容 Chat/Vision API │
│  - PathUserData/media/*     │  │  - 结构化 JSON 输出解析校验    │
│  - Go 主色提取 & 缩略图编码  │  │  - 本地色彩/体型/温度规则回退   │
│  - 5 套内置 SVG 白模资产     │  │  - mygo.Secrets 系统密钥存储   │
└─────────────────────────────┘  └───────────────────────────────┘
```

### 2.3 多端差异处理
- **选图与拍照**：Go 服务优先调用 `mygo/plugins/imagepicker`（iOS/Android 原生相册与相机），桌面端遇到 `errors.ErrUnsupported` 自动无缝降级为 `mygo.Dialog.Open` 系统文件对话框；前端同时支持拖拽与 `<input type="file">`。
- **本地图片协议 URL**：自定义协议 `media://` 在 macOS/Linux 下为 `media://localhost/<path>`，Windows WebView2 下为 `http://media.localhost/<path>`，Android WebView 下为 `https://media.localhost/<path>`；由 Go 侧统一构造平台兼容的 `imageUrl` 返回前端。
- **数据存储演进**：MVP 采用零外部依赖的原子落盘仓储接口（`temp -> sync -> rename`）+ 本地 `media/` 文件目录，保证 `CGO_ENABLED=0` 跨平台零额外库依赖与毫秒级单测；仓储层已按接口隔离，后续扩展至多端云同步或海量单品检索时可直接接入 `mygo/plugins/sqlite`。

---

## 3. 核心数据模型（`internal/model`）

### 3.1 服装与鞋履单品 (`GarmentItem`)
| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `id` | `string` | UUID |
| `name` | `string` | 单品名称（如「法式落肩白衬衫」） |
| `category` | `GarmentCategory` | `headwear` / `outerwear` / `top` / `bottom` / `onepiece` / `shoes` / `bag` / `accessory` |
| `subCategory` | `string` | 细分品类（如「风衣」「乐福鞋」「直筒牛仔裤」） |
| `imagePath` | `string` | 相对媒体路径（`items/<uuid>.<ext>`） |
| `imageUrl` | `string` | 平台可直接渲染的协议 URL |
| `colorHex` | `string` | 主色 Hex（上传时 Go 端自动采样提取，可手改） |
| `colorName` | `string` | 主色中文描述（如「燕麦白」「海军蓝」） |
| `seasons` | `Season[]` | `spring` / `summer` / `autumn` / `winter` |
| `styles` | `string[]` | 风格标签（极简、通勤、复古、街头、休闲、轻奢、运动、法式） |
| `size` | `string` | 尺码（如 `M`、`42`、`均码`） |
| `brand` | `string` | 品牌（可选） |
| `fitNote` | `string` | 版型/面料/厚薄备注（供 AI 理解轮廓与垂坠感） |
| `favorite` | `bool` | 是否常穿收藏 |
| `isDemo` | `bool` | 是否为一键导入的演示示例单品 |

### 3.2 个人体形档案 (`BodyProfile`)
- `nickname`, `genderPresentation` (`female` / `male` / `unisex`)
- `heightCm`, `weightKg`, `shoulderCm`, `chestCm`, `waistCm`, `hipCm`, `inseamCm`, `shoeSizeEU`
- `bodyShape` (`hourglass` / `pear` / `apple` / `rectangle` / `inverted_triangle` / `balanced`)
- `skinTone` (`cool_fair` / `neutral` / `warm_medium` / `olive_tan` / `deep`)
- `preferredStyles`: `string[]`
- `avoidNotes`: `string`（避雷说明，如「避免过紧裤腿」「偏好拉高腰线」）
- `activeMannequinId`: `string`（当前默认白模或个人参考图 ID）

### 3.3 白模与参考模特 (`MannequinModel`)
- `id`, `name`, `kind` (`preset_mannequin` / `custom_mannequin` / `personal_photo`)
- `bodyShape`, `genderPresentation`, `description`
- `poseCode`, `poseCategory`（`站姿` / `坐姿` / `蹲姿` / `半身` / `体型人台`）, `poseLine`, `promptZh`, `promptEn`, `sourceCredit`
- `angles`: `MannequinAngle[]`（支持正面 `front` / 斜侧 `diag` / 侧面 `side` / 俯拍 `high` / 仰拍 `low` 五视角本地存储与切换）
- `imagePath`, `imageUrl`, `isBuiltin`
- `anchors`: 各穿着部位相对归一化坐标 `(x, y)`，用于穿搭画布的精准视觉连线布局。

### 3.4 搭配方案 (`OutfitPlan`)
- `id`, `title`, `style`, `occasion`, `temperatureRange`, `mannequinId`
- `itemIds`: `string[]`（关联衣橱中实际存在的单品 ID）
- `slots`: `map[GarmentCategory]string`（各部位槽位映射）
- `rationale`: `string`（整套风格与色彩搭配思路）
- `bodyFitAdvice`: `string`（针对当前个人体形的显瘦/比例/修饰建议）
- `stylingTips`: `string[]`（具体穿法细节，如塞衣角、挽袖口、袜色呼应）
- `colorPalette`: `string[]`（整套穿搭提取的色卡 Hex 列表）
- `matchScore`: `int`（0–100 综合契合度评分）
- `engineSource`: `"ai_llm"` | `"local_rules"`（透明标识生成引擎来源）
- `favorite`, `createdAt`, `updatedAt`

---

## 4. AI 搭配引擎设计（`internal/ai`）

1. **输入组装**：
   - 将 `BodyProfile`、选中 `MannequinModel`、用户请求（风格/场景/温度/额外提示词/锁定单品 ID）与整个衣橱的单品摘要清单编译为清晰的结构化上下文。
   - 当用户配置了支持视觉的多模态模型且开启「附带图片理解（Vision）」时，Go 侧自动将白模图与候选单品图缩放压缩为轻量 JPEG base64 随请求发送（控制最大数量与体积，避免 Token 暴涨）。
2. **输出约束**：
   - 强制要求模型返回纯 JSON（支持自动剥离 Markdown 代码块围栏），并校验所有返回的 `itemIds` 必须真实存在于用户衣橱中、且包含用户锁定的单品。
3. **本地智能规则引擎（零门槛回退）**：
   - 未配置 API Key 或用户主动选择「本地智能引擎」时，由纯 Go 规则引擎完成：
     - 温度分层筛选（寒冷/微凉优先含外套与秋冬单品；炎热排除厚重外套）
     - 槽位完整性组合（`onepiece` 或 `top + bottom`，加 `shoes`，按需补齐 `outerwear` / `bag` / `headwear` / `accessory`）
     - 色彩和谐度打分（中性色基调 + 同色系/邻近色/互补点缀评估）
     - 结合 `BodyProfile`（体型/身高/肤色）生成针对性的版型比例建议与穿法细节。

---

## 5. 视觉设计规范（Editorial Atelier）

- **设计隐喻**：私人造型工坊与极简时尚画册（高留白、精致发丝线、突出衣物实物照片与色彩本身，避免喧宾夺主的霓虹渐变或通用后台模板感）。
- **色彩系统**：
  - 浅色主画布 `#F7F5F0`（暖白宣纸底），卡片 `#FFFFFF`，辅助底色 `#EFECE4`，发丝边框 `#E3DED3`
  - 主文字 `#1A1917`，次文字 `#635F58`，弱提示 `#8F8A80`
  - 品牌强调色：陶土赤褐 `#B4533C`（悬浮 `#98422E`，浅底 `#F6EBE7`）；契合度/成功色：鼠尾草绿 `#3F6B54`
  - 深色模式：`#121110` / `#1B1A18` / `#24221F` / `#F2EFE9` / `#D97862`
- **字体层级**：
  - 标题 / 方案名：衬线编辑风（`Instrument Serif`, `Noto Serif SC`, `Songti SC`, Georgia）
  - 正文与控件：`Inter`, `PingFang SC`, `Hiragino Sans GB`, system-ui
  - 身材数值与评分：`SF Mono`, ui-monospace + `tabular-nums`
- **响应式断点**：
  - `≥ 900px`：固定左侧导航栏（兼容 macOS 隐藏标题栏交通灯安全高度 `--mygo-titlebar-controls-bottom`）+ 双栏/多列工作区
  - `< 900px`：顶部紧凑标题栏 + 底部 4-Tab 导航栏（含 `env(safe-area-inset-bottom)` 移动安全区适配），全交互控件触控高度 ≥ 40px。
