package main

import (
	"log"
	"net/http"
	"os"
	"runtime"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/netproxy"

	"mwardrobe/internal/ai"
	"mwardrobe/internal/service"
	"mwardrobe/internal/store"
	"mwardrobe/modules/visioncut"
)

func main() {
	if os.Getenv("MYGO_GENERATE") == "" {
		if !mygo.App.RequestSingleInstanceLock() {
			return
		}
	}

	httpClient := &http.Client{
		Transport: netproxy.Transport(),
		Timeout:   60 * time.Second,
	}
	engine := ai.NewEngine(httpClient)
	picker := service.MyGoImagePicker{}

	var cutout service.CutoutProvider
	if os.Getenv("MYGO_GENERATE") == "" {
		if vc, err := visioncut.NewCutout(); err == nil {
			cutout = vc
		}
	}
	taobaoBridge := &service.MyGoTaobaoBridge{}

	wardrobeSvc := &service.WardrobeService{Picker: picker, Engine: engine, Cutout: cutout}
	profileSvc := &service.ProfileService{Picker: picker}
	outfitSvc := &service.OutfitService{Engine: engine}
	importSvc := &service.ImportService{Client: httpClient, Cutout: cutout, Taobao: taobaoBridge}
	settingsSvc := &service.SettingsService{
		Engine:  engine,
		Cutout:  cutout,
		AppName: mygo.App.Name(),
		Version: mygo.App.Version(),
	}
	if settingsSvc.AppName == "" {
		settingsSvc.AppName = "MWardrobe"
	}
	if settingsSvc.Version == "" {
		settingsSvc.Version = "0.1.0"
	}

	mygo.Bind(wardrobeSvc)
	mygo.Bind(profileSvc)
	mygo.Bind(outfitSvc)
	mygo.Bind(importSvc)
	mygo.Bind(settingsSvc)

	var mainWin *mygo.Window

	openMainWindow := func() {
		if mainWin != nil {
			mainWin.Show()
			mainWin.Focus()
			return
		}
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:           "MWardrobe — 私人衣橱与 AI 搭配工坊",
			Width:           1240,
			Height:          820,
			MinWidth:        390,
			MinHeight:       620,
			TitleBarStyle:   mygo.TitleBarHiddenInset,
			TitleBarHeight:  44,
			BackgroundColor: "light-dark(#F7F5F0, #121110)",
			StateKey:        "main",
			URL:             "/",
		})
		mainWin = win
		win.OnClosed(func() {
			mainWin = nil
		})
	}

	mygo.App.OnSecondInstance(func(_ []string, _ string) {
		if mainWin != nil {
			mainWin.Restore()
			mainWin.Focus()
		}
	})

	mygo.App.OnWindowAllClosed(func() {
		if runtime.GOOS != "darwin" {
			mygo.App.Quit()
		}
	})

	mygo.App.OnActivate(func(hasVisibleWindows bool) {
		if !hasVisibleWindows {
			openMainWindow()
		}
	})

	mygo.App.WhenReady(func() {
		dataDir, err := mygo.App.Path(mygo.PathUserData)
		if err != nil {
			log.Fatalf("resolve user data dir: %v", err)
		}
		st, err := store.Open(dataDir, store.DefaultMediaBaseURL())
		if err != nil {
			log.Fatalf("open wardrobe store: %v", err)
		}
		secrets := service.NewMyGoSecretStore(dataDir)

		wardrobeSvc.Store = st
		wardrobeSvc.Secrets = secrets
		profileSvc.Store = st
		outfitSvc.Store = st
		outfitSvc.Secrets = secrets
		importSvc.Store = st
		settingsSvc.Store = st
		settingsSvc.Secrets = secrets

		mygo.Protocol.Handle("media", mygo.FileServer(os.DirFS(st.MediaDir())))
		openMainWindow()
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
