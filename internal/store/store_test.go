package store

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"testing"

	"mwardrobe/internal/model"
)

func makeTestPNG(t *testing.T, c color.RGBA) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 80, 80))
	for y := range 80 {
		for x := range 80 {
			img.SetRGBA(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}

func TestStoreLifecycleAndColorExtraction(t *testing.T) {
	dir := t.TempDir()
	st, err := Open(dir, "media://localhost/")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	// Builtin mannequins (12 PoseWear multi-angle poses + 5 proportion dressforms) should be seeded automatically.
	mannequins := st.ListMannequins()
	if len(mannequins) < 17 {
		t.Fatalf("expected >=17 builtin mannequins, got %d", len(mannequins))
	}
	posewearCount := 0
	for _, m := range mannequins {
		if m.PoseCode != "" {
			posewearCount++
			if len(m.Angles) != 5 {
				t.Errorf("pose %s (%s) expected 5 angles, got %d", m.ID, m.PoseCode, len(m.Angles))
			}
			for _, a := range m.Angles {
				if a.ImageURL == "" {
					t.Errorf("pose %s angle %s missing hydrated ImageURL", m.ID, a.Key)
				}
			}
		}
	}
	if posewearCount != 12 {
		t.Fatalf("expected 12 PoseWear poses, got %d", posewearCount)
	}
	if err := st.DeleteMannequin(mannequins[0].ID); err == nil {
		t.Fatalf("expected error deleting builtin mannequin")
	}

	// Upload a terracotta-colored garment photo and verify color extraction.
	uploaded, err := st.SaveImageBase64("items", "coat.png", makeTestPNG(t, color.RGBA{R: 180, G: 83, B: 60, A: 255}))
	if err != nil {
		t.Fatalf("SaveImageBase64: %v", err)
	}
	if uploaded.ColorHex != "#B4533C" {
		t.Errorf("expected extracted hex #B4533C, got %s", uploaded.ColorHex)
	}
	if uploaded.Width != 80 || uploaded.Height != 80 {
		t.Errorf("unexpected dimensions %dx%d", uploaded.Width, uploaded.Height)
	}

	item, err := st.CreateItem(model.GarmentInput{
		Name:        "陶土色羊毛大衣",
		Category:    model.CategoryOuterwear,
		SubCategory: "大衣",
		ImagePath:   uploaded.ImagePath,
		ColorHex:    uploaded.ColorHex,
		ColorName:   uploaded.ColorName,
		Seasons:     []model.Season{model.SeasonAutumn, model.SeasonWinter},
		Styles:      []string{"极简", "通勤"},
	})
	if err != nil {
		t.Fatalf("CreateItem: %v", err)
	}

	// Reload from disk to verify atomic persistence.
	st2, err := Open(dir, "media://localhost/")
	if err != nil {
		t.Fatalf("Reopen: %v", err)
	}
	got := st2.ListItems(model.GarmentFilter{Category: model.CategoryOuterwear})
	if len(got) != 1 || got[0].ID != item.ID {
		t.Fatalf("expected persisted outerwear item, got %+v", got)
	}

	// Demo wardrobe load & clear should not delete user items.
	if _, err := st2.LoadDemoWardrobe(); err != nil {
		t.Fatalf("LoadDemoWardrobe: %v", err)
	}
	if len(st2.ListItems(model.GarmentFilter{})) < 10 {
		t.Fatalf("expected demo items loaded")
	}
	if err := st2.ClearDemoWardrobe(); err != nil {
		t.Fatalf("ClearDemoWardrobe: %v", err)
	}
	after := st2.ListItems(model.GarmentFilter{})
	if len(after) != 1 || after[0].ID != item.ID {
		t.Fatalf("expected only user item after clearing demo, got %d items", len(after))
	}
}
