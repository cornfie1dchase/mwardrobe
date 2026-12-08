package service

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/egoist/mygo"

	"mwardrobe/internal/importer"
	"mwardrobe/internal/model"
	"mwardrobe/internal/store"
)

// CutoutProvider abstracts native background removal (implemented by macOS Vision in MyGo desktop builds).
type CutoutProvider interface {
	Supported() bool
	RemoveBackground(inputPath string, outputPath string) error
}

// TaobaoBridge manages the optional embedded Taobao login/order WebView window.
type TaobaoBridge interface {
	Open(ctx context.Context) (model.TaobaoWindowState, error)
	Close() model.TaobaoWindowState
	Status() model.TaobaoWindowState
	ExtractOrders(ctx context.Context) (string, error)
}

// MyGoTaobaoBridge opens a dedicated MyGo child window for the user to log into Taobao themselves
// and extract bought apparel items from the visible page.
type MyGoTaobaoBridge struct {
	mu  sync.Mutex
	win *mygo.Window
}

const taobaoBoughtURL = "https://buyertrade.taobao.com/trade/itemlist/list_bought_items.htm"

func (b *MyGoTaobaoBridge) Open(_ context.Context) (model.TaobaoWindowState, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.win != nil {
		b.win.Show()
		b.win.Focus()
		return model.TaobaoWindowState{
			Supported: true,
			Open:      true,
			URL:       taobaoBoughtURL,
			Message:   "淘宝订单窗口已打开，请扫码登录后切回本窗口点击「提取当前页服饰」",
		}, nil
	}
	w := mygo.NewWindow(mygo.WindowOptions{
		Title:     "淘宝已买到的宝贝 — 请自行扫码登录",
		Width:     1120,
		Height:    780,
		MinWidth:  840,
		MinHeight: 560,
		URL:       taobaoBoughtURL,
	})
	b.win = w
	w.OnClosed(func() {
		b.mu.Lock()
		if b.win == w {
			b.win = nil
		}
		b.mu.Unlock()
	})
	return model.TaobaoWindowState{
		Supported: true,
		Open:      true,
		URL:       taobaoBoughtURL,
		Message:   "已打开淘宝登录窗，请完成登录并停留在「已买到的宝贝」页，然后点击「提取当前页服饰」",
	}, nil
}

func (b *MyGoTaobaoBridge) Close() model.TaobaoWindowState {
	b.mu.Lock()
	w := b.win
	b.win = nil
	b.mu.Unlock()
	if w != nil {
		w.Close()
	}
	return model.TaobaoWindowState{Supported: true, Open: false, Message: "已关闭淘宝登录窗口"}
}

func (b *MyGoTaobaoBridge) Status() model.TaobaoWindowState {
	b.mu.Lock()
	open := b.win != nil
	b.mu.Unlock()
	return model.TaobaoWindowState{
		Supported: true,
		Open:      open,
		URL:       taobaoBoughtURL,
	}
}

func (b *MyGoTaobaoBridge) ExtractOrders(ctx context.Context) (string, error) {
	b.mu.Lock()
	w := b.win
	b.mu.Unlock()
	if w == nil {
		return "", errors.New("请先点击「打开淘宝订单窗口」并登录到已买到的宝贝页面")
	}
	page := w.Page()
	if page == nil {
		return "", errors.New("淘宝窗口页面尚未就绪")
	}
	res, err := page.EvalContext(ctx, importer.TaobaoExtractorJS)
	if err != nil {
		return "", fmt.Errorf("提取页面订单失败（请确认页面已加载完成）: %w", err)
	}
	str, ok := res.(string)
	if !ok {
		return fmt.Sprintf("%v", res), nil
	}
	return strings.TrimSpace(str), nil
}

// ImportService handles multi-channel quick garment importing:
// Taobao embedded login window, bookmarklet/JSON order import, product URL parsing, and batch saving.
type ImportService struct {
	Store  *store.Store
	Client *http.Client
	Cutout CutoutProvider
	Taobao TaobaoBridge
}

// GetTaobaoBookmarklet returns the copyable browser console / bookmarklet script for exporting orders JSON.
func (s *ImportService) GetTaobaoBookmarklet() string {
	return `(() => {
  const payload = JSON.parse(` + importer.TaobaoExtractorJS + `);
  const text = JSON.stringify(payload, null, 2);
  if (navigator.clipboard && navigator.clipboard.writeText) {
    navigator.clipboard.writeText(text).then(() => {
      alert('MWardrobe：已提取 ' + payload.items.length + ' 条订单并复制到剪贴板，请回到 App 粘贴导入！');
    }).catch(() => {
      console.log(text);
      prompt('复制以下 JSON 回到 MWardrobe 导入：', text);
    });
  } else {
    console.log(text);
    prompt('复制以下 JSON 回到 MWardrobe 导入：', text);
  }
})();`
}

// OpenTaobaoWindow opens the embedded Taobao login & orders window in desktop mode.
func (s *ImportService) OpenTaobaoWindow(ctx context.Context) (model.TaobaoWindowState, error) {
	if s.Taobao == nil {
		return model.TaobaoWindowState{
			Supported: false,
			Open:      false,
			Message:   "浏览器预览模式不支持内置淘宝窗口，请使用「书签脚本 / JSON 导入」或在桌面客户端中打开",
		}, nil
	}
	return s.Taobao.Open(ctx)
}

// CloseTaobaoWindow closes the embedded Taobao window.
func (s *ImportService) CloseTaobaoWindow() model.TaobaoWindowState {
	if s.Taobao == nil {
		return model.TaobaoWindowState{Supported: false, Open: false}
	}
	return s.Taobao.Close()
}

// GetTaobaoWindowState reports whether the embedded Taobao window is available and open.
func (s *ImportService) GetTaobaoWindowState() model.TaobaoWindowState {
	if s.Taobao == nil {
		return model.TaobaoWindowState{Supported: false, Open: false}
	}
	return s.Taobao.Status()
}

// ExtractTaobaoWindowOrders reads visible bought items from the embedded Taobao login window.
func (s *ImportService) ExtractTaobaoWindowOrders(ctx context.Context, apparelOnly bool) ([]model.ImportCandidate, error) {
	if s.Taobao == nil {
		return nil, errors.New("当前模式不支持内置淘宝窗口，请使用「书签脚本 / JSON 导入」")
	}
	rawJSON, err := s.Taobao.ExtractOrders(ctx)
	if err != nil {
		return nil, err
	}
	return importer.ParseOrdersJSON(rawJSON, "taobao_window", apparelOnly)
}

// ParseOrdersJSON parses exported Taobao / e-commerce order JSON into apparel candidates.
func (s *ImportService) ParseOrdersJSON(rawJSON string, apparelOnly bool) ([]model.ImportCandidate, error) {
	return importer.ParseOrdersJSON(rawJSON, "taobao_json", apparelOnly)
}

// ParseProductURL parses a single product link or share text and returns a reviewable candidate with candidate images.
func (s *ImportService) ParseProductURL(ctx context.Context, rawInput string) (model.ImportCandidate, error) {
	return importer.ParseProductURL(ctx, s.Client, rawInput)
}

// CommitBatch saves reviewed import candidates to the local wardrobe, downloading remote images
// and optionally running macOS Vision background removal on each image.
func (s *ImportService) CommitBatch(ctx context.Context, req model.ImportBatchRequest) (model.ImportBatchResult, error) {
	var result model.ImportBatchResult
	for _, cand := range req.Items {
		if !cand.Selected {
			continue
		}
		imagePath := strings.TrimSpace(cand.ImagePath)
		colorHex := strings.TrimSpace(cand.ColorHex)
		colorName := strings.TrimSpace(cand.ColorName)

		if imagePath == "" {
			if strings.TrimSpace(cand.ImageURL) == "" {
				result.Failed = append(result.Failed, fmt.Sprintf("「%s」缺少图片地址", cand.Name))
				continue
			}
			imgBytes, fname, err := importer.DownloadImage(ctx, s.Client, cand.ImageURL)
			if err != nil {
				result.Failed = append(result.Failed, fmt.Sprintf("「%s」图片下载失败: %v", cand.Name, err))
				continue
			}
			uploaded, err := s.Store.SaveImageBytes("items", fname, "", imgBytes)
			if err != nil {
				result.Failed = append(result.Failed, fmt.Sprintf("「%s」保存图片失败: %v", cand.Name, err))
				continue
			}
			imagePath = uploaded.ImagePath
			if colorHex == "" || colorHex == "#8C857B" {
				colorHex = uploaded.ColorHex
			}
			if colorName == "" || colorName == "中性色" {
				colorName = uploaded.ColorName
			}
		}

		if req.AutoCutout && s.Cutout != nil && s.Cutout.Supported() && imagePath != "" {
			if cutUploaded, err := runCutoutOnStoredImage(s.Store, s.Cutout, imagePath); err == nil && cutUploaded.ImagePath != "" {
				imagePath = cutUploaded.ImagePath
			}
		}

		created, err := s.Store.CreateItem(model.GarmentInput{
			Name:        cand.Name,
			Category:    cand.Category,
			SubCategory: cand.SubCategory,
			ImagePath:   imagePath,
			ColorHex:    colorHex,
			ColorName:   colorName,
			Seasons:     cand.Seasons,
			Styles:      cand.Styles,
			Size:        cand.Size,
			Brand:       cand.Brand,
			FitNote:     cand.FitNote,
		})
		if err != nil {
			result.Failed = append(result.Failed, fmt.Sprintf("「%s」入库失败: %v", cand.Name, err))
			continue
		}
		result.Created = append(result.Created, created)
	}
	return result, nil
}

func runCutoutOnStoredImage(st *store.Store, cutout CutoutProvider, relImagePath string) (model.UploadedMedia, error) {
	if cutout == nil || !cutout.Supported() {
		return model.UploadedMedia{}, errors.New("当前系统不支持 macOS 原生离线抠图（需 macOS 14+ 桌面客户端）")
	}
	fullIn := filepath.Join(st.MediaDir(), filepath.FromSlash(relImagePath))
	if _, err := os.Stat(fullIn); err != nil {
		return model.UploadedMedia{}, fmt.Errorf("找不到源图片文件: %w", err)
	}
	tmpOut := filepath.Join(os.TempDir(), fmt.Sprintf("mwardrobe-cut-%d.png", os.Getpid()))
	defer os.Remove(tmpOut)

	if err := cutout.RemoveBackground(fullIn, tmpOut); err != nil {
		return model.UploadedMedia{}, err
	}
	return st.SaveImageFromPath("items", tmpOut)
}
