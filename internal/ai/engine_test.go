package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"mwardrobe/internal/model"
	"mwardrobe/internal/store"
)

func TestLocalStylistRespectsLocksAndTemperature(t *testing.T) {
	st, err := store.Open(t.TempDir(), "/media/")
	if err != nil {
		t.Fatal(err)
	}
	items, err := st.LoadDemoWardrobe()
	if err != nil {
		t.Fatal(err)
	}
	profile := st.GetProfile()
	profile.BodyShape = model.BodyShapePear
	mannequin, _ := st.GetMannequin("")

	engine := NewEngine(nil)
	lockedID := "demo-shoes-loafers"
	res, err := engine.Generate(context.Background(), model.OutfitGenerateRequest{
		Style:            "通勤",
		Occasion:         "日常通勤",
		TemperatureRange: model.TempCool,
		LockedItemIDs:    []string{lockedID},
		Count:            3,
		AllowFallback:    true,
	}, profile, mannequin, items, model.AIConfig{Enabled: false}, "", st.MediaDir())
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if res.EngineSource != model.EngineLocalRules {
		t.Fatalf("expected local_rules, got %s", res.EngineSource)
	}
	if len(res.Outfits) < 2 {
		t.Fatalf("expected multiple outfits, got %d", len(res.Outfits))
	}
	for _, look := range res.Outfits {
		if !slices.Contains(look.ItemIDs, lockedID) {
			t.Errorf("outfit %q missing locked item %s: %v", look.Title, lockedID, look.ItemIDs)
		}
		if look.BodyFitAdvice == "" || look.Rationale == "" {
			t.Errorf("outfit %q missing advice or rationale", look.Title)
		}
	}
}

func TestOpenAIProviderParsesAndFiltersHallucinatedIDs(t *testing.T) {
	st, err := store.Open(t.TempDir(), "/media/")
	if err != nil {
		t.Fatal(err)
	}
	items, err := st.LoadDemoWardrobe()
	if err != nil {
		t.Fatal(err)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"model": "mock-vision-v1",
			"choices": []map[string]any{
				{
					"message": map[string]any{
						"content": "```json\n{\"outfits\":[{\"title\":\"松弛法式通勤\",\"style\":\"法式通勤\",\"itemIds\":[\"demo-top-shirt\",\"demo-bottom-denim\",\"demo-shoes-loafers\",\"hallucinated-999\"],\"rationale\":\"白衬衫与丹宁蓝对比清爽\",\"bodyFitAdvice\":\"高腰直筒修饰比例\",\"stylingTips\":[\"袖口微卷\"],\"matchScore\":95}]}\n```",
					},
				},
			},
		})
	}))
	defer srv.Close()

	engine := NewEngine(srv.Client())
	mannequin, _ := st.GetMannequin("")
	res, err := engine.Generate(context.Background(), model.OutfitGenerateRequest{
		Style:            "法式通勤",
		Occasion:         "约会",
		TemperatureRange: model.TempMild,
		Count:            1,
		AllowFallback:    false,
	}, st.GetProfile(), mannequin, items, model.AIConfig{
		Enabled:   true,
		Endpoint:  srv.URL,
		Model:     "mock-vision-v1",
		UseVision: false,
	}, "sk-test", st.MediaDir())
	if err != nil {
		t.Fatalf("Generate OpenAI: %v", err)
	}
	if res.EngineSource != model.EngineAILLM {
		t.Fatalf("expected ai_llm, got %s", res.EngineSource)
	}
	if len(res.Outfits) != 1 {
		t.Fatalf("expected 1 outfit, got %d", len(res.Outfits))
	}
	if slices.Contains(res.Outfits[0].ItemIDs, "hallucinated-999") {
		t.Fatalf("hallucinated item ID should have been filtered out")
	}
	if len(res.Outfits[0].ItemIDs) != 3 {
		t.Fatalf("expected 3 valid items, got %v", res.Outfits[0].ItemIDs)
	}
}
