package service

import (
	"context"
	"errors"
	"path/filepath"
	"runtime"
	"strings"

	"mwardrobe/internal/ai"
	"mwardrobe/internal/model"
	"mwardrobe/internal/store"
)

const secretAIAPIKey = "ai-api-key"

// WardrobeService manages garments, footwear, photo uploads, AI tagging, cutout, and demo catalog actions.
type WardrobeService struct {
	Store   *store.Store
	Picker  ImagePicker
	Engine  *ai.Engine
	Secrets SecretStore
	Cutout  CutoutProvider
}

// ListItems returns wardrobe items matching the given filter.
func (s *WardrobeService) ListItems(filter model.GarmentFilter) []model.GarmentItem {
	return s.Store.ListItems(filter)
}

// GetItem fetches one wardrobe item by ID.
func (s *WardrobeService) GetItem(id string) (model.GarmentItem, error) {
	it, ok := s.Store.GetItem(id)
	if !ok {
		return model.GarmentItem{}, errors.New("未找到该单品")
	}
	return it, nil
}

// CreateItem saves a new garment or shoe record.
func (s *WardrobeService) CreateItem(in model.GarmentInput) (model.GarmentItem, error) {
	return s.Store.CreateItem(in)
}

// UpdateItem updates an existing garment or shoe record.
func (s *WardrobeService) UpdateItem(in model.GarmentInput) (model.GarmentItem, error) {
	return s.Store.UpdateItem(in)
}

// ToggleFavorite switches the favorite status of a wardrobe item.
func (s *WardrobeService) ToggleFavorite(id string) (model.GarmentItem, error) {
	return s.Store.ToggleItemFavorite(id)
}

// DeleteItem deletes a wardrobe item by ID.
func (s *WardrobeService) DeleteItem(id string) error {
	return s.Store.DeleteItem(id)
}

// UploadImageBase64 stores a garment or shoe image uploaded from the webview and extracts its dominant color.
func (s *WardrobeService) UploadImageBase64(filename string, base64Data string) (model.UploadedMedia, error) {
	return s.Store.SaveImageBase64("items", filename, base64Data)
}

// ImportImagePath imports a local image file path (for desktop drag-and-drop via MyGo onFileDrop).
func (s *WardrobeService) ImportImagePath(filePath string) (model.UploadedMedia, error) {
	return s.Store.SaveImageFromPath("items", filePath)
}

// PickImage opens the native photo library (mobile) or OS file dialog (desktop) and imports the selected image.
func (s *WardrobeService) PickImage(ctx context.Context) (model.UploadedMedia, error) {
	if s.Picker == nil {
		return model.UploadedMedia{}, errors.New("当前环境不支持原生文件对话框，请使用拖拽或点击上传")
	}
	path, err := s.Picker.PickImage(ctx, "选择服装或鞋履照片")
	if err != nil {
		return model.UploadedMedia{}, err
	}
	if path == "" {
		return model.UploadedMedia{}, nil
	}
	return s.Store.SaveImageFromPath("items", path)
}

// LoadDemoWardrobe imports clearly labeled demo garments across all body categories for instant preview.
func (s *WardrobeService) LoadDemoWardrobe() ([]model.GarmentItem, error) {
	return s.Store.LoadDemoWardrobe()
}

// ClearDemoWardrobe removes only demo items while keeping user-uploaded garments intact.
func (s *WardrobeService) ClearDemoWardrobe() error {
	return s.Store.ClearDemoWardrobe()
}

// CutoutImage removes the background from an already uploaded garment image using macOS Vision.
func (s *WardrobeService) CutoutImage(imagePath string) (model.UploadedMedia, error) {
	return runCutoutOnStoredImage(s.Store, s.Cutout, imagePath)
}

// AnalyzeImage invokes the configured vision AI model to automatically infer garment metadata from an uploaded photo.
func (s *WardrobeService) AnalyzeImage(ctx context.Context, imagePath string, hintTitle string) (model.GarmentAnalysisResult, error) {
	if s.Engine == nil {
		return model.GarmentAnalysisResult{}, errors.New("AI 引擎尚未初始化")
	}
	cfg := s.Store.GetAIConfig()
	var apiKey string
	if s.Secrets != nil {
		apiKey, _ = s.Secrets.Get(secretAIAPIKey)
	}
	fullPath := filepath.Join(s.Store.MediaDir(), filepath.FromSlash(imagePath))
	return s.Engine.AnalyzeGarmentImage(ctx, fullPath, hintTitle, cfg, apiKey)
}

// ProfileService manages the personal body measurements profile and mannequin / reference models.
type ProfileService struct {
	Store  *store.Store
	Picker ImagePicker
}

// GetProfile returns the user's current body profile.
func (s *ProfileService) GetProfile() model.BodyProfile {
	return s.Store.GetProfile()
}

// SaveProfile persists updated body measurements and styling preferences.
func (s *ProfileService) SaveProfile(in model.BodyProfile) (model.BodyProfile, error) {
	return s.Store.SaveProfile(in)
}

// ListMannequins returns built-in white models plus user-uploaded mannequins and full-body photos.
func (s *ProfileService) ListMannequins() []model.MannequinModel {
	return s.Store.ListMannequins()
}

// SetActiveMannequin selects the default white model or reference photo for styling previews.
func (s *ProfileService) SetActiveMannequin(id string) (model.BodyProfile, error) {
	return s.Store.SetActiveMannequin(id)
}

// UploadMannequinBase64 saves a custom white model or personal full-body photo.
func (s *ProfileService) UploadMannequinBase64(in model.MannequinUploadInput) (model.MannequinModel, error) {
	uploaded, err := s.Store.SaveImageBase64("mannequins", in.Filename, in.Base64Data)
	if err != nil {
		return model.MannequinModel{}, err
	}
	return s.Store.AddMannequin(in.Name, in.Kind, in.BodyShape, in.GenderPresentation, in.Description, uploaded.ImagePath)
}

// PickMannequinImage opens the native picker and registers the chosen image as a custom mannequin or body photo.
func (s *ProfileService) PickMannequinImage(ctx context.Context, name string, kind model.MannequinKind, shape model.BodyShape, gender model.GenderPresentation, description string) (model.MannequinModel, error) {
	if s.Picker == nil {
		return model.MannequinModel{}, errors.New("当前环境不支持原生文件对话框，请使用图片上传按钮")
	}
	path, err := s.Picker.PickImage(ctx, "选择白模或个人全身参考照")
	if err != nil {
		return model.MannequinModel{}, err
	}
	if path == "" {
		return model.MannequinModel{}, nil
	}
	uploaded, err := s.Store.SaveImageFromPath("mannequins", path)
	if err != nil {
		return model.MannequinModel{}, err
	}
	return s.Store.AddMannequin(name, kind, shape, gender, description, uploaded.ImagePath)
}

// DeleteMannequin removes a user-uploaded mannequin (built-in models cannot be deleted).
func (s *ProfileService) DeleteMannequin(id string) error {
	return s.Store.DeleteMannequin(id)
}

// OutfitService generates AI outfits and manages saved lookbook plans.
type OutfitService struct {
	Store   *store.Store
	Engine  *ai.Engine
	Secrets SecretStore
}

// GenerateOutfits invokes the configured multimodal AI model (or local smart rules engine) to create outfits.
func (s *OutfitService) GenerateOutfits(ctx context.Context, req model.OutfitGenerateRequest) (model.OutfitGenerateResult, error) {
	profile := s.Store.GetProfile()
	mannequin, _ := s.Store.GetMannequin(req.MannequinID)
	items := s.Store.ListItems(model.GarmentFilter{})
	cfg := s.Store.GetAIConfig()
	apiKey, _ := s.Secrets.Get(secretAIAPIKey)
	return s.Engine.Generate(ctx, req, profile, mannequin, items, cfg, apiKey, s.Store.MediaDir())
}

// ListOutfits returns all saved lookbook outfits.
func (s *OutfitService) ListOutfits() []model.OutfitPlan {
	return s.Store.ListOutfits()
}

// SaveOutfit saves or updates an outfit plan in the user's lookbook.
func (s *OutfitService) SaveOutfit(plan model.OutfitPlan) (model.OutfitPlan, error) {
	return s.Store.SaveOutfit(plan)
}

// ToggleFavorite flips the favorite mark on a saved outfit.
func (s *OutfitService) ToggleFavorite(id string) (model.OutfitPlan, error) {
	return s.Store.ToggleOutfitFavorite(id)
}

// DeleteOutfit removes a saved outfit by ID.
func (s *OutfitService) DeleteOutfit(id string) error {
	return s.Store.DeleteOutfit(id)
}

// SettingsService manages AI provider settings, keychain credentials, and application diagnostics.
type SettingsService struct {
	Store   *store.Store
	Engine  *ai.Engine
	Secrets SecretStore
	Cutout  CutoutProvider
	AppName string
	Version string
}

// GetAIConfig returns the current AI configuration with a masked API key status.
func (s *SettingsService) GetAIConfig() model.AIConfig {
	cfg := s.Store.GetAIConfig()
	key, _ := s.Secrets.Get(secretAIAPIKey)
	cfg.HasAPIKey = strings.TrimSpace(key) != ""
	cfg.KeyMasked = maskSecret(key)
	cfg.SecretStore = s.Secrets.BackendName()
	return cfg
}

// SaveAIConfig persists AI settings and stores any updated API key in the OS credential store.
func (s *SettingsService) SaveAIConfig(in model.AIConfigUpdate) (model.AIConfig, error) {
	if in.ClearAPIKey {
		if err := s.Secrets.Delete(secretAIAPIKey); err != nil {
			return model.AIConfig{}, err
		}
	} else if strings.TrimSpace(in.APIKey) != "" {
		if err := s.Secrets.Set(secretAIAPIKey, strings.TrimSpace(in.APIKey)); err != nil {
			return model.AIConfig{}, err
		}
	}

	temp := in.Temperature
	if temp < 0 || temp > 1.5 {
		temp = 0.7
	}
	cfg := model.AIConfig{
		Enabled:      in.Enabled,
		ProviderName: strings.TrimSpace(in.ProviderName),
		Endpoint:     strings.TrimSpace(in.Endpoint),
		Model:        strings.TrimSpace(in.Model),
		UseVision:    in.UseVision,
		Temperature:  temp,
	}
	if cfg.ProviderName == "" {
		cfg.ProviderName = "OpenAI Compatible"
	}
	if cfg.Endpoint == "" {
		cfg.Endpoint = "https://api.openai.com/v1"
	}
	if cfg.Model == "" {
		cfg.Model = "gpt-4o-mini"
	}
	if err := s.Store.SaveAIConfig(cfg); err != nil {
		return model.AIConfig{}, err
	}
	return s.GetAIConfig(), nil
}

// TestAIConnection sends a lightweight ping to the configured AI endpoint using either the draft or stored key.
func (s *SettingsService) TestAIConnection(ctx context.Context, in model.AIConfigUpdate) model.ConnectionTestResult {
	apiKey := strings.TrimSpace(in.APIKey)
	if apiKey == "" && !in.ClearAPIKey {
		apiKey, _ = s.Secrets.Get(secretAIAPIKey)
	}
	cfg := model.AIConfig{
		Enabled:  true,
		Endpoint: strings.TrimSpace(in.Endpoint),
		Model:    strings.TrimSpace(in.Model),
	}
	return s.Engine.TestConnection(ctx, cfg, apiKey)
}

// DiscoverLocalAI scans for local Magpie, Ollama, LM Studio gateways and known AI environment variables.
func (s *SettingsService) DiscoverLocalAI(ctx context.Context) []model.DiscoveredAIProvider {
	if s.Engine == nil {
		return nil
	}
	return s.Engine.DiscoverLocalProviders(ctx)
}

// FetchAIModels queries GET {endpoint}/models using either the provided draft API key or the stored secret.
func (s *SettingsService) FetchAIModels(ctx context.Context, endpoint string, draftAPIKey string) ([]model.AIModelOption, error) {
	if s.Engine == nil {
		return nil, errors.New("AI 引擎尚未初始化")
	}
	apiKey := strings.TrimSpace(draftAPIKey)
	if apiKey == "" {
		apiKey, _ = s.Secrets.Get(secretAIAPIKey)
	}
	return s.Engine.FetchModels(ctx, endpoint, apiKey)
}

// ApplyEnvProvider imports an allowlisted environment variable API key directly into the OS secret store and saves the config.
func (s *SettingsService) ApplyEnvProvider(envVar string, providerName string, endpoint string, modelID string, useVision bool) (model.AIConfig, error) {
	secretVal, ok := ai.ResolveKnownEnvSecret(envVar)
	if !ok {
		return model.AIConfig{}, errors.New("未找到该环境变量或不在支持列表中")
	}
	return s.SaveAIConfig(model.AIConfigUpdate{
		Enabled:      true,
		ProviderName: providerName,
		Endpoint:     endpoint,
		Model:        modelID,
		UseVision:    useVision,
		Temperature:  0.7,
		APIKey:       secretVal,
	})
}

// GetAppStatus returns runtime metadata and local wardrobe counts.
func (s *SettingsService) GetAppStatus() model.AppStatus {
	items, demoItems, mannequins, outfits := s.Store.Counts()
	cfg := s.GetAIConfig()
	cutoutReady := s.Cutout != nil && s.Cutout.Supported()
	return model.AppStatus{
		AppName:        s.AppName,
		Version:        s.Version,
		Platform:       runtime.GOOS,
		Arch:           runtime.GOARCH,
		DataDir:        s.Store.DataDir(),
		ItemCount:      items,
		DemoItemCount:  demoItems,
		MannequinCount: mannequins,
		SavedLookCount: outfits,
		AIReady:        cfg.Enabled && cfg.Endpoint != "" && cfg.Model != "" && (cfg.HasAPIKey || strings.Contains(cfg.Endpoint, "localhost") || strings.Contains(cfg.Endpoint, "127.0.0.1")),
		CutoutReady:    cutoutReady,
	}
}

// ExportBackupJSON returns a JSON export of all non-secret wardrobe data.
func (s *SettingsService) ExportBackupJSON() (string, error) {
	return s.Store.ExportJSON()
}
