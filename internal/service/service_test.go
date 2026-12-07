package service

import (
	"context"
	"testing"

	"mwardrobe/internal/ai"
	"mwardrobe/internal/model"
	"mwardrobe/internal/store"
)

func TestEndToEndServicesFlow(t *testing.T) {
	st, err := store.Open(t.TempDir(), "/media/")
	if err != nil {
		t.Fatal(err)
	}
	secrets := NewMemorySecretStore()
	engine := ai.NewEngine(nil)

	wardrobe := &WardrobeService{Store: st}
	profile := &ProfileService{Store: st}
	outfit := &OutfitService{Store: st, Engine: engine, Secrets: secrets}
	settings := &SettingsService{Store: st, Engine: engine, Secrets: secrets, AppName: "MWardrobe", Version: "0.1.0"}

	if _, err := wardrobe.LoadDemoWardrobe(); err != nil {
		t.Fatalf("LoadDemoWardrobe: %v", err)
	}

	p := profile.GetProfile()
	p.HeightCm = 170
	p.WeightKg = 58
	p.BodyShape = model.BodyShapeHourglass
	if _, err := profile.SaveProfile(p); err != nil {
		t.Fatalf("SaveProfile: %v", err)
	}

	gen, err := outfit.GenerateOutfits(context.Background(), model.OutfitGenerateRequest{
		Style:            "极简",
		Occasion:         "日常通勤",
		TemperatureRange: model.TempMild,
		Count:            2,
		AllowFallback:    true,
	})
	if err != nil {
		t.Fatalf("GenerateOutfits: %v", err)
	}
	if len(gen.Outfits) == 0 {
		t.Fatalf("expected outfits generated")
	}

	saved, err := outfit.SaveOutfit(gen.Outfits[0])
	if err != nil {
		t.Fatalf("SaveOutfit: %v", err)
	}
	if len(outfit.ListOutfits()) != 1 || outfit.ListOutfits()[0].ID != saved.ID {
		t.Fatalf("expected saved outfit listed")
	}

	cfg, err := settings.SaveAIConfig(model.AIConfigUpdate{
		Enabled:      true,
		ProviderName: "DeepSeek",
		Endpoint:     "https://api.deepseek.com/v1",
		Model:        "deepseek-chat",
		APIKey:       "sk-1234567890abcdef",
		Temperature:  0.7,
	})
	if err != nil {
		t.Fatalf("SaveAIConfig: %v", err)
	}
	if !cfg.HasAPIKey || cfg.KeyMasked == "" {
		t.Fatalf("expected masked api key, got %+v", cfg)
	}
	if !settings.GetAppStatus().AIReady {
		t.Fatalf("expected AIReady=true after saving valid config + key")
	}
}
