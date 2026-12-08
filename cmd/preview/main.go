package main

import (
	"context"
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"mwardrobe/internal/ai"
	"mwardrobe/internal/model"
	"mwardrobe/internal/service"
	"mwardrobe/internal/store"
)

// Preview server exposes the exact Go services over localhost HTTP for browser-based UI preview & testing.
// Packaged MyGo apps do not run this binary; they use direct MyGo IPC and the custom media:// protocol.
func main() {
	addr := flag.String("addr", "127.0.0.1:5174", "listen address")
	dataDir := flag.String("data", filepath.Join(os.TempDir(), "mwardrobe-preview-data"), "data directory")
	flag.Parse()

	st, err := store.Open(*dataDir, "/media/")
	if err != nil {
		log.Fatalf("open store: %v", err)
	}
	secrets := service.NewMemorySecretStore()
	httpClient := &http.Client{Timeout: 60 * time.Second}
	engine := ai.NewEngine(httpClient)

	wardrobe := &service.WardrobeService{Store: st, Engine: engine, Secrets: secrets}
	profile := &service.ProfileService{Store: st}
	outfit := &service.OutfitService{Store: st, Engine: engine, Secrets: secrets}
	imp := &service.ImportService{Store: st, Client: httpClient}
	settings := &service.SettingsService{Store: st, Engine: engine, Secrets: secrets, AppName: "MWardrobe (Preview)", Version: "0.1.0"}

	mux := http.NewServeMux()
	mux.Handle("/media/", http.StripPrefix("/media/", http.FileServer(http.Dir(st.MediaDir()))))
	mux.HandleFunc("/api/rpc", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		var req struct {
			Method string            `json:"method"`
			Args   []json.RawMessage `json:"args"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		res, err := dispatch(r.Context(), req.Method, req.Args, wardrobe, profile, outfit, imp, settings)
		if err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"result": res})
	})

	log.Printf("MWardrobe preview API listening on http://%s (data=%s)", *addr, *dataDir)
	log.Fatal(http.ListenAndServe(*addr, mux))
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"error": msg})
}

func decodeArg[T any](args []json.RawMessage, idx int) (T, error) {
	var v T
	if idx >= len(args) {
		return v, nil
	}
	err := json.Unmarshal(args[idx], &v)
	return v, err
}

func dispatch(
	ctx context.Context,
	method string,
	args []json.RawMessage,
	w *service.WardrobeService,
	p *service.ProfileService,
	o *service.OutfitService,
	imp *service.ImportService,
	s *service.SettingsService,
) (any, error) {
	switch method {
	case "WardrobeService.ListItems":
		f, err := decodeArg[model.GarmentFilter](args, 0)
		return w.ListItems(f), err
	case "WardrobeService.GetItem":
		id, err := decodeArg[string](args, 0)
		if err != nil {
			return nil, err
		}
		return w.GetItem(id)
	case "WardrobeService.CreateItem":
		in, err := decodeArg[model.GarmentInput](args, 0)
		if err != nil {
			return nil, err
		}
		return w.CreateItem(in)
	case "WardrobeService.UpdateItem":
		in, err := decodeArg[model.GarmentInput](args, 0)
		if err != nil {
			return nil, err
		}
		return w.UpdateItem(in)
	case "WardrobeService.ToggleFavorite":
		id, err := decodeArg[string](args, 0)
		if err != nil {
			return nil, err
		}
		return w.ToggleFavorite(id)
	case "WardrobeService.DeleteItem":
		id, err := decodeArg[string](args, 0)
		if err != nil {
			return nil, err
		}
		return nil, w.DeleteItem(id)
	case "WardrobeService.UploadImageBase64":
		fn, err := decodeArg[string](args, 0)
		if err != nil {
			return nil, err
		}
		data, err := decodeArg[string](args, 1)
		if err != nil {
			return nil, err
		}
		return w.UploadImageBase64(fn, data)
	case "WardrobeService.LoadDemoWardrobe":
		return w.LoadDemoWardrobe()
	case "WardrobeService.ClearDemoWardrobe":
		return nil, w.ClearDemoWardrobe()
	case "WardrobeService.CutoutImage":
		path, err := decodeArg[string](args, 0)
		if err != nil {
			return nil, err
		}
		return w.CutoutImage(path)
	case "WardrobeService.AnalyzeImage":
		path, err := decodeArg[string](args, 0)
		if err != nil {
			return nil, err
		}
		hint, err := decodeArg[string](args, 1)
		if err != nil {
			return nil, err
		}
		return w.AnalyzeImage(ctx, path, hint)

	case "ProfileService.GetProfile":
		return p.GetProfile(), nil
	case "ProfileService.SaveProfile":
		in, err := decodeArg[model.BodyProfile](args, 0)
		if err != nil {
			return nil, err
		}
		return p.SaveProfile(in)
	case "ProfileService.ListMannequins":
		return p.ListMannequins(), nil
	case "ProfileService.SetActiveMannequin":
		id, err := decodeArg[string](args, 0)
		if err != nil {
			return nil, err
		}
		return p.SetActiveMannequin(id)
	case "ProfileService.UploadMannequinBase64":
		in, err := decodeArg[model.MannequinUploadInput](args, 0)
		if err != nil {
			return nil, err
		}
		return p.UploadMannequinBase64(in)
	case "ProfileService.DeleteMannequin":
		id, err := decodeArg[string](args, 0)
		if err != nil {
			return nil, err
		}
		return nil, p.DeleteMannequin(id)

	case "OutfitService.GenerateOutfits":
		req, err := decodeArg[model.OutfitGenerateRequest](args, 0)
		if err != nil {
			return nil, err
		}
		return o.GenerateOutfits(ctx, req)
	case "OutfitService.ListOutfits":
		return o.ListOutfits(), nil
	case "OutfitService.SaveOutfit":
		in, err := decodeArg[model.OutfitPlan](args, 0)
		if err != nil {
			return nil, err
		}
		return o.SaveOutfit(in)
	case "OutfitService.ToggleFavorite":
		id, err := decodeArg[string](args, 0)
		if err != nil {
			return nil, err
		}
		return o.ToggleFavorite(id)
	case "OutfitService.DeleteOutfit":
		id, err := decodeArg[string](args, 0)
		if err != nil {
			return nil, err
		}
		return nil, o.DeleteOutfit(id)

	case "SettingsService.GetAIConfig":
		return s.GetAIConfig(), nil
	case "SettingsService.SaveAIConfig":
		in, err := decodeArg[model.AIConfigUpdate](args, 0)
		if err != nil {
			return nil, err
		}
		return s.SaveAIConfig(in)
	case "SettingsService.TestAIConnection":
		in, err := decodeArg[model.AIConfigUpdate](args, 0)
		if err != nil {
			return nil, err
		}
		return s.TestAIConnection(ctx, in), nil
	case "SettingsService.GetAppStatus":
		return s.GetAppStatus(), nil
	case "SettingsService.ExportBackupJSON":
		return s.ExportBackupJSON()
	case "SettingsService.DiscoverLocalAI":
		return s.DiscoverLocalAI(ctx), nil
	case "SettingsService.FetchAIModels":
		ep, err := decodeArg[string](args, 0)
		if err != nil {
			return nil, err
		}
		key, err := decodeArg[string](args, 1)
		if err != nil {
			return nil, err
		}
		return s.FetchAIModels(ctx, ep, key)
	case "SettingsService.ApplyEnvProvider":
		envVar, _ := decodeArg[string](args, 0)
		name, _ := decodeArg[string](args, 1)
		ep, _ := decodeArg[string](args, 2)
		mod, _ := decodeArg[string](args, 3)
		vis, _ := decodeArg[bool](args, 4)
		return s.ApplyEnvProvider(envVar, name, ep, mod, vis)

	case "ImportService.GetTaobaoBookmarklet":
		return imp.GetTaobaoBookmarklet(), nil
	case "ImportService.OpenTaobaoWindow":
		return imp.OpenTaobaoWindow(ctx)
	case "ImportService.CloseTaobaoWindow":
		return imp.CloseTaobaoWindow(), nil
	case "ImportService.GetTaobaoWindowState":
		return imp.GetTaobaoWindowState(), nil
	case "ImportService.ExtractTaobaoWindowOrders":
		apparelOnly, _ := decodeArg[bool](args, 0)
		return imp.ExtractTaobaoWindowOrders(ctx, apparelOnly)
	case "ImportService.ParseOrdersJSON":
		raw, err := decodeArg[string](args, 0)
		if err != nil {
			return nil, err
		}
		apparelOnly, _ := decodeArg[bool](args, 1)
		return imp.ParseOrdersJSON(raw, apparelOnly)
	case "ImportService.ParseProductURL":
		raw, err := decodeArg[string](args, 0)
		if err != nil {
			return nil, err
		}
		return imp.ParseProductURL(ctx, raw)
	case "ImportService.CommitBatch":
		req, err := decodeArg[model.ImportBatchRequest](args, 0)
		if err != nil {
			return nil, err
		}
		return imp.CommitBatch(ctx, req)
	default:
		return nil, http.ErrNotSupported
	}
}
