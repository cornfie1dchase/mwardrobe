package model

// GarmentCategory represents the body-part slot a garment or footwear belongs to.
type GarmentCategory string

const (
	CategoryHeadwear  GarmentCategory = "headwear"
	CategoryOuterwear GarmentCategory = "outerwear"
	CategoryTop       GarmentCategory = "top"
	CategoryBottom    GarmentCategory = "bottom"
	CategoryOnePiece  GarmentCategory = "onepiece"
	CategoryShoes     GarmentCategory = "shoes"
	CategoryBag       GarmentCategory = "bag"
	CategoryAccessory GarmentCategory = "accessory"
)

// Season represents seasonal suitability for a garment.
type Season string

const (
	SeasonSpring Season = "spring"
	SeasonSummer Season = "summer"
	SeasonAutumn Season = "autumn"
	SeasonWinter Season = "winter"
)

// GenderPresentation controls styling language and default mannequin proportions.
type GenderPresentation string

const (
	GenderFemale GenderPresentation = "female"
	GenderMale   GenderPresentation = "male"
	GenderUnisex GenderPresentation = "unisex"
)

// BodyShape represents silhouette categories for fit recommendations.
type BodyShape string

const (
	BodyShapeHourglass        BodyShape = "hourglass"
	BodyShapePear             BodyShape = "pear"
	BodyShapeApple            BodyShape = "apple"
	BodyShapeRectangle        BodyShape = "rectangle"
	BodyShapeInvertedTriangle BodyShape = "inverted_triangle"
	BodyShapeBalanced         BodyShape = "balanced"
)

// SkinTone represents undertone and depth for color pairing advice.
type SkinTone string

const (
	SkinToneCoolFair   SkinTone = "cool_fair"
	SkinToneNeutral    SkinTone = "neutral"
	SkinToneWarmMedium SkinTone = "warm_medium"
	SkinToneOliveTan   SkinTone = "olive_tan"
	SkinToneDeep       SkinTone = "deep"
)

// MannequinKind distinguishes built-in white models from user uploads.
type MannequinKind string

const (
	MannequinKindPreset         MannequinKind = "preset_mannequin"
	MannequinKindCustomModel    MannequinKind = "custom_mannequin"
	MannequinKindPersonalPhoto  MannequinKind = "personal_photo"
)

// TemperatureRange describes target weather conditions for outfit generation.
type TemperatureRange string

const (
	TempCold TemperatureRange = "cold" // < 10°C
	TempCool TemperatureRange = "cool" // 10 - 18°C
	TempMild TemperatureRange = "mild" // 18 - 25°C
	TempHot  TemperatureRange = "hot"  // > 25°C
)

// EngineSource tells the UI whether an outfit came from an external LLM or local rules.
type EngineSource string

const (
	EngineAILLM      EngineSource = "ai_llm"
	EngineLocalRules EngineSource = "local_rules"
)

// AnchorPoint is a normalized [0,1] body coordinate on a mannequin image.
type AnchorPoint struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// GarmentItem is a clothing, footwear, or accessory item in the user's wardrobe.
type GarmentItem struct {
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	Category    GarmentCategory `json:"category"`
	SubCategory string          `json:"subCategory"`
	ImagePath   string          `json:"imagePath"`
	ImageURL    string          `json:"imageUrl"`
	ColorHex    string          `json:"colorHex"`
	ColorName   string          `json:"colorName"`
	Seasons     []Season        `json:"seasons"`
	Styles      []string        `json:"styles"`
	Size        string          `json:"size,omitempty"`
	Brand       string          `json:"brand,omitempty"`
	FitNote     string          `json:"fitNote,omitempty"`
	Favorite    bool            `json:"favorite"`
	IsDemo      bool            `json:"isDemo,omitempty"`
	CreatedAt   string          `json:"createdAt"`
	UpdatedAt   string          `json:"updatedAt"`
}

// GarmentInput is used when creating or updating a wardrobe item.
type GarmentInput struct {
	ID          string          `json:"id,omitempty"`
	Name        string          `json:"name"`
	Category    GarmentCategory `json:"category"`
	SubCategory string          `json:"subCategory"`
	ImagePath   string          `json:"imagePath"`
	ColorHex    string          `json:"colorHex"`
	ColorName   string          `json:"colorName"`
	Seasons     []Season        `json:"seasons"`
	Styles      []string        `json:"styles"`
	Size        string          `json:"size,omitempty"`
	Brand       string          `json:"brand,omitempty"`
	FitNote     string          `json:"fitNote,omitempty"`
	Favorite    bool            `json:"favorite"`
}

// GarmentFilter filters listed garments.
type GarmentFilter struct {
	Category     GarmentCategory `json:"category,omitempty"`
	Season       Season          `json:"season,omitempty"`
	Style        string          `json:"style,omitempty"`
	Query        string          `json:"query,omitempty"`
	FavoriteOnly bool            `json:"favoriteOnly,omitempty"`
}

// UploadedMedia describes an image saved to local storage along with extracted color metadata.
type UploadedMedia struct {
	ImagePath string `json:"imagePath"`
	ImageURL  string `json:"imageUrl"`
	ColorHex  string `json:"colorHex"`
	ColorName string `json:"colorName"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
}

// BodyProfile stores personal measurements, silhouette, and styling preferences.
type BodyProfile struct {
	Nickname           string             `json:"nickname"`
	GenderPresentation GenderPresentation `json:"genderPresentation"`
	HeightCm           float64            `json:"heightCm"`
	WeightKg           float64            `json:"weightKg"`
	ShoulderCm         float64            `json:"shoulderCm"`
	ChestCm            float64            `json:"chestCm"`
	WaistCm            float64            `json:"waistCm"`
	HipCm              float64            `json:"hipCm"`
	InseamCm           float64            `json:"inseamCm"`
	ShoeSizeEU         float64            `json:"shoeSizeEU"`
	BodyShape          BodyShape          `json:"bodyShape"`
	SkinTone           SkinTone           `json:"skinTone"`
	PreferredStyles    []string           `json:"preferredStyles"`
	AvoidNotes         string             `json:"avoidNotes"`
	ActiveMannequinID  string             `json:"activeMannequinId"`
	UpdatedAt          string             `json:"updatedAt"`
}

// MannequinAngle represents one camera viewpoint of a pose mannequin (front/diag/side/high/low).
type MannequinAngle struct {
	Key       string `json:"key"`
	LabelZh   string `json:"labelZh"`
	LabelEn   string `json:"labelEn"`
	ImagePath string `json:"imagePath"`
	ImageURL  string `json:"imageUrl"`
}

// MannequinModel represents a built-in white model, PoseWear multi-angle pose, custom 3D/clay render, or user full-body photo.
type MannequinModel struct {
	ID                 string                           `json:"id"`
	Name               string                           `json:"name"`
	Kind               MannequinKind                    `json:"kind"`
	BodyShape          BodyShape                        `json:"bodyShape"`
	GenderPresentation GenderPresentation               `json:"genderPresentation"`
	Description        string                           `json:"description"`
	PoseCode           string                           `json:"poseCode,omitempty"`
	PoseCategory       string                           `json:"poseCategory,omitempty"`
	PoseLine           string                           `json:"poseLine,omitempty"`
	PromptZh           string                           `json:"promptZh,omitempty"`
	PromptEn           string                           `json:"promptEn,omitempty"`
	SourceCredit       string                           `json:"sourceCredit,omitempty"`
	Angles             []MannequinAngle                 `json:"angles,omitempty"`
	ImagePath          string                           `json:"imagePath"`
	ImageURL           string                           `json:"imageUrl"`
	IsBuiltin          bool                             `json:"isBuiltin"`
	Anchors            map[GarmentCategory]AnchorPoint  `json:"anchors"`
	CreatedAt          string                           `json:"createdAt"`
}

// MannequinUploadInput uploads a custom white model or personal full-body reference photo.
type MannequinUploadInput struct {
	Name               string             `json:"name"`
	Kind               MannequinKind      `json:"kind"`
	BodyShape          BodyShape          `json:"bodyShape"`
	GenderPresentation GenderPresentation `json:"genderPresentation"`
	Description        string             `json:"description"`
	Filename           string             `json:"filename"`
	Base64Data         string             `json:"base64Data"`
}

// OutfitGenerateRequest captures the user's styling brief for AI generation.
type OutfitGenerateRequest struct {
	Style            string           `json:"style"`
	Occasion         string           `json:"occasion"`
	TemperatureRange TemperatureRange `json:"temperatureRange"`
	CustomPrompt     string           `json:"customPrompt,omitempty"`
	LockedItemIDs    []string         `json:"lockedItemIds,omitempty"`
	MannequinID      string           `json:"mannequinId,omitempty"`
	MannequinAngle   string           `json:"mannequinAngle,omitempty"`
	Count            int              `json:"count"`
	ForceLocal       bool             `json:"forceLocal,omitempty"`
	AllowFallback    bool             `json:"allowFallback"`
}

// OutfitPlan represents a complete multi-slot outfit recommendation or saved look.
type OutfitPlan struct {
	ID               string                     `json:"id"`
	Title            string                     `json:"title"`
	Style            string                     `json:"style"`
	Occasion         string                     `json:"occasion"`
	TemperatureRange TemperatureRange           `json:"temperatureRange"`
	MannequinID      string                     `json:"mannequinId"`
	MannequinAngle   string                     `json:"mannequinAngle,omitempty"`
	ItemIDs          []string                   `json:"itemIds"`
	Slots            map[GarmentCategory]string `json:"slots"`
	Rationale        string                     `json:"rationale"`
	BodyFitAdvice    string                     `json:"bodyFitAdvice"`
	StylingTips      []string                   `json:"stylingTips"`
	ColorPalette     []string                   `json:"colorPalette"`
	MatchScore       int                        `json:"matchScore"`
	EngineSource     EngineSource               `json:"engineSource"`
	ModelName        string                     `json:"modelName,omitempty"`
	Favorite         bool                       `json:"favorite"`
	Saved            bool                       `json:"saved"`
	CreatedAt        string                     `json:"createdAt"`
	UpdatedAt        string                     `json:"updatedAt"`
}

// OutfitGenerateResult wraps generated looks along with engine diagnostics.
type OutfitGenerateResult struct {
	Outfits        []OutfitPlan `json:"outfits"`
	EngineSource   EngineSource `json:"engineSource"`
	ModelName      string       `json:"modelName,omitempty"`
	FallbackReason string       `json:"fallbackReason,omitempty"`
}

// AIConfig stores non-secret external AI provider configuration.
type AIConfig struct {
	Enabled      bool    `json:"enabled"`
	ProviderName string  `json:"providerName"`
	Endpoint     string  `json:"endpoint"`
	Model        string  `json:"model"`
	UseVision    bool    `json:"useVision"`
	Temperature  float64 `json:"temperature"`
	HasAPIKey    bool    `json:"hasApiKey"`
	KeyMasked    string  `json:"keyMasked,omitempty"`
	SecretStore  string  `json:"secretStore"`
}

// AIConfigUpdate updates provider settings and optionally replaces/clears the stored API key.
type AIConfigUpdate struct {
	Enabled      bool    `json:"enabled"`
	ProviderName string  `json:"providerName"`
	Endpoint     string  `json:"endpoint"`
	Model        string  `json:"model"`
	UseVision    bool    `json:"useVision"`
	Temperature  float64 `json:"temperature"`
	APIKey       string  `json:"apiKey,omitempty"`
	ClearAPIKey  bool    `json:"clearApiKey,omitempty"`
}

// ConnectionTestResult reports the outcome of testing the configured AI endpoint.
type ConnectionTestResult struct {
	OK        bool   `json:"ok"`
	LatencyMs int64  `json:"latencyMs"`
	Message   string `json:"message"`
	Model     string `json:"model,omitempty"`
}

// AppStatus summarizes runtime and wardrobe metrics for the dashboard and settings view.
type AppStatus struct {
	AppName        string `json:"appName"`
	Version        string `json:"version"`
	Platform       string `json:"platform"`
	Arch           string `json:"arch"`
	DataDir        string `json:"dataDir"`
	ItemCount      int    `json:"itemCount"`
	DemoItemCount  int    `json:"demoItemCount"`
	MannequinCount int    `json:"mannequinCount"`
	SavedLookCount int    `json:"savedLookCount"`
	AIReady        bool   `json:"aiReady"`
	CutoutReady    bool   `json:"cutoutReady"`
}

// AIModelOption describes a model returned by a provider's /models endpoint.
type AIModelOption struct {
	ID             string `json:"id"`
	Label          string `json:"label"`
	OwnedBy        string `json:"ownedBy,omitempty"`
	SupportsVision bool   `json:"supportsVision"`
}

// DiscoveredAIProvider represents a local AI gateway, runtime, or environment variable detected on this machine.
type DiscoveredAIProvider struct {
	ID              string          `json:"id"`
	Kind            string          `json:"kind"` // magpie | ollama | lmstudio | env
	Name            string          `json:"name"`
	Description     string          `json:"description"`
	Endpoint        string          `json:"endpoint"`
	RequiresKey     bool            `json:"requiresKey"`
	EnvVar          string          `json:"envVar,omitempty"`
	KeyMasked       string          `json:"keyMasked,omitempty"`
	RecommendedModel string         `json:"recommendedModel,omitempty"`
	UseVision       bool            `json:"useVision"`
	Version         string          `json:"version,omitempty"`
	Models          []AIModelOption `json:"models,omitempty"`
}

// GarmentAnalysisResult holds AI-inferred metadata for an uploaded garment image.
type GarmentAnalysisResult struct {
	Name        string          `json:"name"`
	Category    GarmentCategory `json:"category"`
	SubCategory string          `json:"subCategory"`
	ColorName   string          `json:"colorName,omitempty"`
	Seasons     []Season        `json:"seasons"`
	Styles      []string        `json:"styles"`
	Brand       string          `json:"brand,omitempty"`
	FitNote     string          `json:"fitNote,omitempty"`
	ModelName   string          `json:"modelName,omitempty"`
}

// ImportCandidate represents a parsed clothing/footwear item ready for user review before saving to the wardrobe.
type ImportCandidate struct {
	ID                 string          `json:"id"`
	Source             string          `json:"source"` // taobao_window | taobao_json | product_url | batch_image
	SourceURL          string          `json:"sourceUrl,omitempty"`
	OrderID            string          `json:"orderId,omitempty"`
	OrderDate          string          `json:"orderDate,omitempty"`
	Name               string          `json:"name"`
	RawTitle           string          `json:"rawTitle,omitempty"`
	Category           GarmentCategory `json:"category"`
	SubCategory        string          `json:"subCategory"`
	ImageURL           string          `json:"imageUrl"`
	ImagePath          string          `json:"imagePath,omitempty"`
	CandidateImageURLs []string        `json:"candidateImageUrls,omitempty"`
	ColorHex           string          `json:"colorHex,omitempty"`
	ColorName          string          `json:"colorName,omitempty"`
	Seasons            []Season        `json:"seasons"`
	Styles             []string        `json:"styles"`
	Size               string          `json:"size,omitempty"`
	Brand              string          `json:"brand,omitempty"`
	FitNote            string          `json:"fitNote,omitempty"`
	IsApparel          bool            `json:"isApparel"`
	Selected           bool            `json:"selected"`
}

// ImportBatchRequest saves multiple reviewed import candidates into the wardrobe.
type ImportBatchRequest struct {
	Items      []ImportCandidate `json:"items"`
	AutoCutout bool              `json:"autoCutout,omitempty"`
}

// ImportBatchResult reports the outcome of a batch import.
type ImportBatchResult struct {
	Created []GarmentItem `json:"created"`
	Failed  []string      `json:"failed,omitempty"`
}

// TaobaoWindowState describes the current state of the embedded Taobao order login window.
type TaobaoWindowState struct {
	Supported bool   `json:"supported"`
	Open      bool   `json:"open"`
	URL       string `json:"url,omitempty"`
	Message   string `json:"message,omitempty"`
}
