package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"mwardrobe/internal/model"
)

type persistedState struct {
	Version    int                    `json:"version"`
	Items      []model.GarmentItem    `json:"items"`
	Profile    model.BodyProfile      `json:"profile"`
	Mannequins []model.MannequinModel `json:"mannequins"`
	Outfits    []model.OutfitPlan     `json:"outfits"`
	AIConfig   model.AIConfig         `json:"aiConfig"`
}

// Store manages local-first wardrobe persistence and media assets.
type Store struct {
	mu           sync.RWMutex
	dataDir      string
	mediaBaseURL string
	state        persistedState
}

// Open initializes or loads the wardrobe store at dataDir.
func Open(dataDir, mediaBaseURL string) (*Store, error) {
	if dataDir == "" {
		return nil, errors.New("dataDir is required")
	}
	if mediaBaseURL == "" {
		mediaBaseURL = DefaultMediaBaseURL()
	}
	if !strings.HasSuffix(mediaBaseURL, "/") {
		mediaBaseURL += "/"
	}
	if err := os.MkdirAll(filepath.Join(dataDir, "media", "items"), 0o755); err != nil {
		return nil, fmt.Errorf("create media dir: %w", err)
	}
	if err := os.MkdirAll(filepath.Join(dataDir, "media", "mannequins"), 0o755); err != nil {
		return nil, fmt.Errorf("create mannequins dir: %w", err)
	}

	s := &Store{
		dataDir:      dataDir,
		mediaBaseURL: mediaBaseURL,
		state:        defaultState(),
	}

	statePath := s.statePath()
	if raw, err := os.ReadFile(statePath); err == nil && len(raw) > 0 {
		var loaded persistedState
		if err := json.Unmarshal(raw, &loaded); err != nil {
			return nil, fmt.Errorf("parse state.json: %w", err)
		}
		if loaded.Version == 0 {
			loaded.Version = 1
		}
		if loaded.Profile.HeightCm == 0 {
			loaded.Profile = defaultProfile()
		}
		if loaded.AIConfig.Endpoint == "" {
			loaded.AIConfig = defaultAIConfig()
		}
		s.state = loaded
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("read state.json: %w", err)
	}

	if err := s.ensureBuiltinMannequins(); err != nil {
		return nil, fmt.Errorf("init builtin mannequins: %w", err)
	}
	if _, err := os.Stat(statePath); errors.Is(err, os.ErrNotExist) {
		if err := s.persistLocked(); err != nil {
			return nil, fmt.Errorf("write initial state: %w", err)
		}
	}
	return s, nil
}

func defaultProfile() model.BodyProfile {
	return model.BodyProfile{
		Nickname:           "我的形象",
		GenderPresentation: model.GenderUnisex,
		HeightCm:           168,
		WeightKg:           56,
		ShoulderCm:         40,
		ChestCm:            86,
		WaistCm:            66,
		HipCm:              92,
		InseamCm:           76,
		ShoeSizeEU:         38,
		BodyShape:          model.BodyShapeBalanced,
		SkinTone:           model.SkinToneNeutral,
		PreferredStyles:    []string{"极简", "通勤", "休闲"},
		AvoidNotes:         "",
		ActiveMannequinID:  "posewear-full-single-p015",
		UpdatedAt:          time.Now().UTC().Format(time.RFC3339),
	}
}

func defaultAIConfig() model.AIConfig {
	return model.AIConfig{
		Enabled:      false,
		ProviderName: "OpenAI Compatible",
		Endpoint:     "https://api.openai.com/v1",
		Model:        "gpt-4o-mini",
		UseVision:    true,
		Temperature:  0.7,
	}
}

func defaultState() persistedState {
	return persistedState{
		Version:    1,
		Items:      []model.GarmentItem{},
		Profile:    defaultProfile(),
		Mannequins: []model.MannequinModel{},
		Outfits:    []model.OutfitPlan{},
		AIConfig:   defaultAIConfig(),
	}
}

func (s *Store) DataDir() string  { return s.dataDir }
func (s *Store) MediaDir() string { return filepath.Join(s.dataDir, "media") }
func (s *Store) statePath() string {
	return filepath.Join(s.dataDir, "state.json")
}

// MediaURL converts a relative media path to a platform-appropriate WebView URL.
func (s *Store) MediaURL(relPath string) string {
	relPath = strings.TrimPrefix(filepath.ToSlash(relPath), "/")
	if relPath == "" {
		return ""
	}
	return s.mediaBaseURL + relPath
}

func (s *Store) persistLocked() error {
	raw, err := json.MarshalIndent(s.state, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(s.statePath(), raw, 0o600)
}

func (s *Store) hydrateItem(it model.GarmentItem) model.GarmentItem {
	it.ImageURL = s.MediaURL(it.ImagePath)
	if it.Seasons == nil {
		it.Seasons = []model.Season{}
	}
	if it.Styles == nil {
		it.Styles = []string{}
	}
	return it
}

func (s *Store) hydrateItemsLocked(items []model.GarmentItem) []model.GarmentItem {
	out := make([]model.GarmentItem, len(items))
	for i, it := range items {
		out[i] = s.hydrateItem(it)
	}
	return out
}

func (s *Store) hydrateMannequin(m model.MannequinModel) model.MannequinModel {
	m.ImageURL = s.MediaURL(m.ImagePath)
	if len(m.Angles) > 0 {
		angles := make([]model.MannequinAngle, len(m.Angles))
		for i, a := range m.Angles {
			a.ImageURL = s.MediaURL(a.ImagePath)
			angles[i] = a
		}
		m.Angles = angles
	}
	if len(m.Anchors) == 0 {
		m.Anchors = defaultAnchors()
	}
	return m
}

// ListItems returns wardrobe items matching filter, newest first.
func (s *Store) ListItems(filter model.GarmentFilter) []model.GarmentItem {
	s.mu.RLock()
	defer s.mu.RUnlock()

	q := strings.ToLower(strings.TrimSpace(filter.Query))
	out := make([]model.GarmentItem, 0, len(s.state.Items))
	for _, it := range s.state.Items {
		if filter.Category != "" && it.Category != filter.Category {
			continue
		}
		if filter.FavoriteOnly && !it.Favorite {
			continue
		}
		if filter.Season != "" && !slices.Contains(it.Seasons, filter.Season) {
			continue
		}
		if filter.Style != "" && !slices.Contains(it.Styles, filter.Style) {
			continue
		}
		if q != "" {
			hay := strings.ToLower(it.Name + " " + it.SubCategory + " " + it.ColorName + " " + it.Brand + " " + it.FitNote + " " + strings.Join(it.Styles, " "))
			if !strings.Contains(hay, q) {
				continue
			}
		}
		out = append(out, s.hydrateItem(it))
	}
	slices.SortFunc(out, func(a, b model.GarmentItem) int {
		return strings.Compare(b.CreatedAt, a.CreatedAt)
	})
	return out
}

// GetItem returns a single garment by ID.
func (s *Store) GetItem(id string) (model.GarmentItem, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, it := range s.state.Items {
		if it.ID == id {
			return s.hydrateItem(it), true
		}
	}
	return model.GarmentItem{}, false
}

// CreateItem persists a new wardrobe item.
func (s *Store) CreateItem(in model.GarmentInput) (model.GarmentItem, error) {
	if strings.TrimSpace(in.Name) == "" {
		return model.GarmentItem{}, errors.New("单品名称不能为空")
	}
	if in.Category == "" {
		return model.GarmentItem{}, errors.New("请选择服装或鞋履所属部位")
	}
	if strings.TrimSpace(in.ImagePath) == "" {
		return model.GarmentItem{}, errors.New("请先上传单品照片")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UTC().Format(time.RFC3339)
	seasons := slices.Clone(in.Seasons)
	if len(seasons) == 0 {
		seasons = []model.Season{model.SeasonSpring, model.SeasonAutumn}
	}
	colorHex := strings.TrimSpace(in.ColorHex)
	if colorHex == "" {
		colorHex = "#8C857B"
	}
	colorName := strings.TrimSpace(in.ColorName)
	if colorName == "" {
		colorName = "中性色"
	}
	item := model.GarmentItem{
		ID:          newID("item"),
		Name:        strings.TrimSpace(in.Name),
		Category:    in.Category,
		SubCategory: strings.TrimSpace(in.SubCategory),
		ImagePath:   filepath.ToSlash(in.ImagePath),
		ColorHex:    colorHex,
		ColorName:   colorName,
		Seasons:     seasons,
		Styles:      slices.Clone(in.Styles),
		Size:        strings.TrimSpace(in.Size),
		Brand:       strings.TrimSpace(in.Brand),
		FitNote:     strings.TrimSpace(in.FitNote),
		Favorite:    in.Favorite,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	s.state.Items = append(s.state.Items, item)
	if err := s.persistLocked(); err != nil {
		return model.GarmentItem{}, err
	}
	return s.hydrateItem(item), nil
}

// UpdateItem updates an existing wardrobe item.
func (s *Store) UpdateItem(in model.GarmentInput) (model.GarmentItem, error) {
	if in.ID == "" {
		return model.GarmentItem{}, errors.New("missing item id")
	}
	if strings.TrimSpace(in.Name) == "" {
		return model.GarmentItem{}, errors.New("单品名称不能为空")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	for i, cur := range s.state.Items {
		if cur.ID != in.ID {
			continue
		}
		cur.Name = strings.TrimSpace(in.Name)
		if in.Category != "" {
			cur.Category = in.Category
		}
		cur.SubCategory = strings.TrimSpace(in.SubCategory)
		if strings.TrimSpace(in.ImagePath) != "" {
			cur.ImagePath = filepath.ToSlash(in.ImagePath)
		}
		if strings.TrimSpace(in.ColorHex) != "" {
			cur.ColorHex = strings.TrimSpace(in.ColorHex)
		}
		if strings.TrimSpace(in.ColorName) != "" {
			cur.ColorName = strings.TrimSpace(in.ColorName)
		}
		if len(in.Seasons) > 0 {
			cur.Seasons = slices.Clone(in.Seasons)
		}
		cur.Styles = slices.Clone(in.Styles)
		cur.Size = strings.TrimSpace(in.Size)
		cur.Brand = strings.TrimSpace(in.Brand)
		cur.FitNote = strings.TrimSpace(in.FitNote)
		cur.Favorite = in.Favorite
		cur.UpdatedAt = time.Now().UTC().Format(time.RFC3339)

		s.state.Items[i] = cur
		if err := s.persistLocked(); err != nil {
			return model.GarmentItem{}, err
		}
		return s.hydrateItem(cur), nil
	}
	return model.GarmentItem{}, fmt.Errorf("item %s not found", in.ID)
}

// ToggleItemFavorite flips the favorite flag on a garment.
func (s *Store) ToggleItemFavorite(id string) (model.GarmentItem, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, cur := range s.state.Items {
		if cur.ID != id {
			continue
		}
		cur.Favorite = !cur.Favorite
		cur.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
		s.state.Items[i] = cur
		if err := s.persistLocked(); err != nil {
			return model.GarmentItem{}, err
		}
		return s.hydrateItem(cur), nil
	}
	return model.GarmentItem{}, fmt.Errorf("item %s not found", id)
}

// DeleteItem removes a garment and cleans up its non-demo media file if unused.
func (s *Store) DeleteItem(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	idx := -1
	var removed model.GarmentItem
	for i, cur := range s.state.Items {
		if cur.ID == id {
			idx = i
			removed = cur
			break
		}
	}
	if idx < 0 {
		return fmt.Errorf("item %s not found", id)
	}
	s.state.Items = slices.Delete(s.state.Items, idx, idx+1)
	if err := s.persistLocked(); err != nil {
		return err
	}
	if !removed.IsDemo && removed.ImagePath != "" {
		_ = os.Remove(filepath.Join(s.MediaDir(), filepath.FromSlash(removed.ImagePath)))
	}
	return nil
}

// GetProfile returns the user's body profile.
func (s *Store) GetProfile() model.BodyProfile {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p := s.state.Profile
	if p.PreferredStyles == nil {
		p.PreferredStyles = []string{}
	}
	return p
}

// SaveProfile updates the user's body measurements & styling preferences.
func (s *Store) SaveProfile(in model.BodyProfile) (model.BodyProfile, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if in.HeightCm < 100 || in.HeightCm > 240 {
		return model.BodyProfile{}, errors.New("身高范围应在 100 - 240 cm 之间")
	}
	if in.WeightKg < 25 || in.WeightKg > 220 {
		return model.BodyProfile{}, errors.New("体重范围应在 25 - 220 kg 之间")
	}
	if strings.TrimSpace(in.Nickname) == "" {
		in.Nickname = "我的形象"
	}
	if in.ActiveMannequinID == "" {
		in.ActiveMannequinID = s.state.Profile.ActiveMannequinID
	}
	in.PreferredStyles = slices.Clone(in.PreferredStyles)
	in.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	s.state.Profile = in
	if err := s.persistLocked(); err != nil {
		return model.BodyProfile{}, err
	}
	return in, nil
}

// ListMannequins returns all built-in and user-uploaded mannequins / reference photos.
func (s *Store) ListMannequins() []model.MannequinModel {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]model.MannequinModel, len(s.state.Mannequins))
	for i, m := range s.state.Mannequins {
		out[i] = s.hydrateMannequin(m)
	}
	return out
}

// GetMannequin returns a mannequin by ID, falling back to the active or first available mannequin.
func (s *Store) GetMannequin(id string) (model.MannequinModel, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if id == "" {
		id = s.state.Profile.ActiveMannequinID
	}
	for _, m := range s.state.Mannequins {
		if m.ID == id {
			return s.hydrateMannequin(m), true
		}
	}
	if len(s.state.Mannequins) > 0 {
		return s.hydrateMannequin(s.state.Mannequins[0]), true
	}
	return model.MannequinModel{}, false
}

// AddMannequin stores a user-uploaded white model or personal full-body photo.
func (s *Store) AddMannequin(name string, kind model.MannequinKind, shape model.BodyShape, gender model.GenderPresentation, desc, imagePath string) (model.MannequinModel, error) {
	if strings.TrimSpace(name) == "" {
		name = "自定义白模参考"
	}
	if kind == "" {
		kind = model.MannequinKindCustomModel
	}
	if shape == "" {
		shape = s.GetProfile().BodyShape
	}
	if gender == "" {
		gender = s.GetProfile().GenderPresentation
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	m := model.MannequinModel{
		ID:                 newID("model"),
		Name:               strings.TrimSpace(name),
		Kind:               kind,
		BodyShape:          shape,
		GenderPresentation: gender,
		Description:        strings.TrimSpace(desc),
		ImagePath:          filepath.ToSlash(imagePath),
		IsBuiltin:          false,
		Anchors:            defaultAnchors(),
		CreatedAt:          time.Now().UTC().Format(time.RFC3339),
	}
	s.state.Mannequins = append(s.state.Mannequins, m)
	s.state.Profile.ActiveMannequinID = m.ID
	if err := s.persistLocked(); err != nil {
		return model.MannequinModel{}, err
	}
	return s.hydrateMannequin(m), nil
}

// SetActiveMannequin selects the active mannequin / full-body photo for styling preview.
func (s *Store) SetActiveMannequin(id string) (model.BodyProfile, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	found := false
	for _, m := range s.state.Mannequins {
		if m.ID == id {
			found = true
			break
		}
	}
	if !found {
		return model.BodyProfile{}, fmt.Errorf("mannequin %s not found", id)
	}
	s.state.Profile.ActiveMannequinID = id
	s.state.Profile.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	if err := s.persistLocked(); err != nil {
		return model.BodyProfile{}, err
	}
	return s.state.Profile, nil
}

// DeleteMannequin removes a user-uploaded mannequin (built-in presets are protected).
func (s *Store) DeleteMannequin(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	idx := -1
	var removed model.MannequinModel
	for i, m := range s.state.Mannequins {
		if m.ID == id {
			if m.IsBuiltin {
				return errors.New("内置白模不可删除")
			}
			idx = i
			removed = m
			break
		}
	}
	if idx < 0 {
		return fmt.Errorf("mannequin %s not found", id)
	}
	s.state.Mannequins = slices.Delete(s.state.Mannequins, idx, idx+1)
	if s.state.Profile.ActiveMannequinID == id && len(s.state.Mannequins) > 0 {
		s.state.Profile.ActiveMannequinID = s.state.Mannequins[0].ID
	}
	if err := s.persistLocked(); err != nil {
		return err
	}
	if removed.ImagePath != "" {
		_ = os.Remove(filepath.Join(s.MediaDir(), filepath.FromSlash(removed.ImagePath)))
	}
	return nil
}

// ListOutfits returns saved outfits, newest first.
func (s *Store) ListOutfits() []model.OutfitPlan {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]model.OutfitPlan, len(s.state.Outfits))
	for i, o := range s.state.Outfits {
		o.Saved = true
		if o.ItemIDs == nil {
			o.ItemIDs = []string{}
		}
		if o.StylingTips == nil {
			o.StylingTips = []string{}
		}
		if o.ColorPalette == nil {
			o.ColorPalette = []string{}
		}
		if o.Slots == nil {
			o.Slots = map[model.GarmentCategory]string{}
		}
		out[i] = o
	}
	slices.SortFunc(out, func(a, b model.OutfitPlan) int {
		return strings.Compare(b.UpdatedAt, a.UpdatedAt)
	})
	return out
}

// SaveOutfit saves or updates an outfit plan in the user's lookbook.
func (s *Store) SaveOutfit(plan model.OutfitPlan) (model.OutfitPlan, error) {
	if strings.TrimSpace(plan.Title) == "" {
		return model.OutfitPlan{}, errors.New("搭配方案名称不能为空")
	}
	if len(plan.ItemIDs) == 0 {
		return model.OutfitPlan{}, errors.New("搭配方案至少包含一件单品")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UTC().Format(time.RFC3339)
	plan.Saved = true
	plan.UpdatedAt = now
	if plan.ID == "" {
		plan.ID = newID("look")
	}
	if plan.CreatedAt == "" {
		plan.CreatedAt = now
	}
	if plan.MannequinID == "" {
		plan.MannequinID = s.state.Profile.ActiveMannequinID
	}

	updated := false
	for i, cur := range s.state.Outfits {
		if cur.ID == plan.ID {
			plan.CreatedAt = cur.CreatedAt
			s.state.Outfits[i] = plan
			updated = true
			break
		}
	}
	if !updated {
		s.state.Outfits = append(s.state.Outfits, plan)
	}
	if err := s.persistLocked(); err != nil {
		return model.OutfitPlan{}, err
	}
	return plan, nil
}

// ToggleOutfitFavorite flips the favorite flag on a saved outfit.
func (s *Store) ToggleOutfitFavorite(id string) (model.OutfitPlan, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, cur := range s.state.Outfits {
		if cur.ID != id {
			continue
		}
		cur.Favorite = !cur.Favorite
		cur.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
		s.state.Outfits[i] = cur
		if err := s.persistLocked(); err != nil {
			return model.OutfitPlan{}, err
		}
		return cur, nil
	}
	return model.OutfitPlan{}, fmt.Errorf("outfit %s not found", id)
}

// DeleteOutfit removes a saved outfit by ID.
func (s *Store) DeleteOutfit(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, cur := range s.state.Outfits {
		if cur.ID == id {
			s.state.Outfits = slices.Delete(s.state.Outfits, i, i+1)
			return s.persistLocked()
		}
	}
	return fmt.Errorf("outfit %s not found", id)
}

// GetAIConfig returns persisted non-secret AI settings.
func (s *Store) GetAIConfig() model.AIConfig {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.state.AIConfig
}

// SaveAIConfig persists non-secret AI settings.
func (s *Store) SaveAIConfig(cfg model.AIConfig) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state.AIConfig = cfg
	return s.persistLocked()
}

// Counts returns summary counts for AppStatus.
func (s *Store) Counts() (items, demoItems, mannequins, outfits int) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, it := range s.state.Items {
		items++
		if it.IsDemo {
			demoItems++
		}
	}
	return items, demoItems, len(s.state.Mannequins), len(s.state.Outfits)
}

// ExportJSON returns a pretty-printed JSON snapshot of the user's wardrobe data (no secrets).
func (s *Store) ExportJSON() (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	raw, err := json.MarshalIndent(s.state, "", "  ")
	if err != nil {
		return "", err
	}
	return string(raw), nil
}
