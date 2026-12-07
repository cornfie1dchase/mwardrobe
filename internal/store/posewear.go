package store

import (
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"mwardrobe/internal/model"
)

//go:embed assets/poses/*
var poseAssetsFS embed.FS

type poseCatalogEntry struct {
	ID           string `json:"id"`
	SourceID     string `json:"sourceId"`
	PoseCode     string `json:"poseCode"`
	Name         string `json:"name"`
	Line         string `json:"line"`
	PoseCategory string `json:"poseCategory"`
	PromptZh     string `json:"promptZh"`
	PromptEn     string `json:"promptEn"`
	Angles       []struct {
		Key     string `json:"key"`
		LabelZh string `json:"labelZh"`
		LabelEn string `json:"labelEn"`
		File    string `json:"file"`
	} `json:"angles"`
}

func (s *Store) ensurePoseWearMannequins(existing map[string]int) (bool, error) {
	raw, err := poseAssetsFS.ReadFile("assets/poses/catalog.json")
	if err != nil {
		return false, fmt.Errorf("read embedded pose catalog: %w", err)
	}
	var entries []poseCatalogEntry
	if err := json.Unmarshal(raw, &entries); err != nil {
		return false, fmt.Errorf("parse embedded pose catalog: %w", err)
	}

	destDir := filepath.Join(s.MediaDir(), "mannequins", "poses")
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return false, err
	}

	changed := false
	now := "2026-01-01T00:00:00Z"

	for _, entry := range entries {
		angles := make([]model.MannequinAngle, 0, len(entry.Angles))
		for _, a := range entry.Angles {
			relPath := filepath.ToSlash(filepath.Join("mannequins", "poses", a.File))
			fullPath := filepath.Join(s.MediaDir(), filepath.FromSlash(relPath))
			if _, statErr := os.Stat(fullPath); statErr != nil {
				imgBytes, readErr := poseAssetsFS.ReadFile("assets/poses/" + a.File)
				if readErr != nil {
					return false, fmt.Errorf("read embedded pose asset %s: %w", a.File, readErr)
				}
				if writeErr := writeFileAtomic(fullPath, imgBytes, 0o644); writeErr != nil {
					return false, fmt.Errorf("materialize pose asset %s: %w", a.File, writeErr)
				}
			}
			angles = append(angles, model.MannequinAngle{
				Key:       a.Key,
				LabelZh:   a.LabelZh,
				LabelEn:   a.LabelEn,
				ImagePath: relPath,
			})
		}
		if len(angles) == 0 {
			continue
		}

		m := model.MannequinModel{
			ID:                 entry.ID,
			Name:               entry.Name,
			Kind:               model.MannequinKindPreset,
			BodyShape:          model.BodyShapeBalanced,
			GenderPresentation: model.GenderFemale,
			Description:        fmt.Sprintf("%s · %s（%d 个视角，支持正面/斜侧/侧面/俯拍/仰拍切换）", entry.Line, entry.PoseCategory, len(angles)),
			PoseCode:           entry.PoseCode,
			PoseCategory:       entry.PoseCategory,
			PoseLine:           entry.Line,
			PromptZh:           entry.PromptZh,
			PromptEn:           entry.PromptEn,
			SourceCredit:       "衣姿 PoseWear / AI Pose Gallery",
			Angles:             angles,
			ImagePath:          angles[0].ImagePath,
			IsBuiltin:          true,
			Anchors:            defaultAnchors(),
			CreatedAt:          now,
		}

		if idx, ok := existing[m.ID]; ok {
			// Refresh metadata/angles if upgraded
			if len(s.state.Mannequins[idx].Angles) != len(m.Angles) || s.state.Mannequins[idx].PromptEn != m.PromptEn {
				s.state.Mannequins[idx] = m
				changed = true
			}
		} else {
			existing[m.ID] = len(s.state.Mannequins)
			s.state.Mannequins = append(s.state.Mannequins, m)
			changed = true
		}
	}

	return changed, nil
}
