package importer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"mwardrobe/internal/model"
)

var (
	urlInTextRe = regexp.MustCompile(`https?://[^\s"'<>\]】）)]+`)
	ogTitleRe   = regexp.MustCompile(`(?is)<meta[^>]+(?:property|name)=["'](?:og:title|twitter:title)["'][^>]+content=["']([^"']+)["']`)
	titleTagRe  = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
	ogImageRe   = regexp.MustCompile(`(?is)<meta[^>]+(?:property|name)=["'](?:og:image|twitter:image)["'][^>]+content=["']([^"']+)["']`)
	imgSrcRe    = regexp.MustCompile(`(?is)<img[^>]+(?:src|data-src|data-lazy-src)=["']([^"']+)["']`)
	jsonImgRe   = regexp.MustCompile(`(?i)"(?:pic_url|picUrl|imageUrl|imgUrl|image|pic)"\s*:\s*"((?:https?:)?\\?/\\?/[^"]+\.(?:jpg|jpeg|png|webp)[^"]*)"`)
)

// ParseOrdersJSON parses either a JSON array of RawOrderItem or an object containing {"items":[...]} / {"orders":[...]}.
func ParseOrdersJSON(rawJSON string, source string, apparelOnly bool) ([]model.ImportCandidate, error) {
	trimmed := strings.TrimSpace(rawJSON)
	if trimmed == "" {
		return nil, errors.New("请先粘贴或上传订单 JSON 数据")
	}
	if source == "" {
		source = "taobao_json"
	}

	var rows []RawOrderItem
	if err := json.Unmarshal([]byte(trimmed), &rows); err != nil {
		var wrapper struct {
			Items  []RawOrderItem `json:"items"`
			Orders []RawOrderItem `json:"orders"`
			Data   []RawOrderItem `json:"data"`
		}
		if err2 := json.Unmarshal([]byte(trimmed), &wrapper); err2 != nil {
			return nil, fmt.Errorf("JSON 格式无法识别，请确认使用 MWardrobe 导出脚本生成的订单 JSON: %w", err)
		}
		switch {
		case len(wrapper.Items) > 0:
			rows = wrapper.Items
		case len(wrapper.Orders) > 0:
			rows = wrapper.Orders
		default:
			rows = wrapper.Data
		}
	}

	if len(rows) == 0 {
		return nil, errors.New("未在 JSON 中找到任何商品记录")
	}

	out := make([]model.ImportCandidate, 0, len(rows))
	seenKey := map[string]bool{}
	for i, r := range rows {
		if strings.TrimSpace(r.Title) == "" && strings.TrimSpace(r.ImageURL) == "" {
			continue
		}
		cand := ParseRawOrderItem(r, source, i)
		dedupKey := cand.OrderID + "|" + cand.RawTitle + "|" + cand.ImageURL
		if seenKey[dedupKey] {
			continue
		}
		seenKey[dedupKey] = true
		if apparelOnly && !cand.IsApparel {
			continue
		}
		out = append(out, cand)
	}
	return out, nil
}

// ParseProductURL extracts product title and candidate front-view images from a pasted link or share text.
func ParseProductURL(ctx context.Context, client *http.Client, rawInput string) (model.ImportCandidate, error) {
	input := strings.TrimSpace(rawInput)
	if input == "" {
		return model.ImportCandidate{}, errors.New("请粘贴商品链接或分享文案")
	}
	foundURL := urlInTextRe.FindString(input)
	if foundURL == "" {
		return model.ImportCandidate{}, errors.New("未识别到有效的 http/https 商品链接")
	}

	parsedURL, err := url.Parse(foundURL)
	if err != nil || (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") {
		return model.ImportCandidate{}, errors.New("链接格式无效")
	}

	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}

	// If the pasted URL itself points directly to an image, build a candidate immediately.
	lowPath := strings.ToLower(parsedURL.Path)
	if strings.HasSuffix(lowPath, ".jpg") || strings.HasSuffix(lowPath, ".jpeg") ||
		strings.HasSuffix(lowPath, ".png") || strings.HasSuffix(lowPath, ".webp") {
		imgURL := NormalizeImageURL(foundURL)
		titleHint := strings.TrimSpace(strings.ReplaceAll(input, foundURL, ""))
		return ParseRawOrderItem(RawOrderItem{
			Title:    titleHint,
			ImageURL: imgURL,
			Images:   []string{imgURL},
			ItemURL:  foundURL,
		}, "product_url", 0), nil
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, foundURL, nil)
	if err != nil {
		return model.ImportCandidate{}, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/128.0.0.0 Safari/537.36")
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8")

	resp, err := client.Do(req)
	if err != nil {
		return model.ImportCandidate{}, fmt.Errorf("访问商品页面失败: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return model.ImportCandidate{}, err
	}
	pageHTML := string(bodyBytes)

	title := extractPageTitle(pageHTML)
	if title == "" {
		// Fall back to share copy surrounding the URL (e.g. Taobao share text often carries the product title)
		title = strings.TrimSpace(strings.ReplaceAll(input, foundURL, ""))
	}
	images := extractCandidateImages(pageHTML, resp.Request.URL)
	mainImg := ""
	if len(images) > 0 {
		mainImg = images[0]
	}

	cand := ParseRawOrderItem(RawOrderItem{
		Title:    title,
		ImageURL: mainImg,
		Images:   images,
		ItemURL:  resp.Request.URL.String(),
		Shop:     resp.Request.URL.Hostname(),
	}, "product_url", 0)
	cand.Selected = true
	return cand, nil
}

// DownloadImage downloads a remote image URL with standard browser headers and returns bytes and a filename.
func DownloadImage(ctx context.Context, client *http.Client, rawURL string) ([]byte, string, error) {
	u := NormalizeImageURL(rawURL)
	if u == "" {
		return nil, "", errors.New("图片链接为空")
	}
	if client == nil {
		client = &http.Client{Timeout: 20 * time.Second}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/128.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "image/avif,image/webp,image/apng,image/*,*/*;q=0.8")
	if strings.Contains(u, "alicdn.com") || strings.Contains(u, "taobao.com") || strings.Contains(u, "tmall.com") {
		req.Header.Set("Referer", "https://buyertrade.taobao.com/")
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return nil, "", fmt.Errorf("下载图片失败 (HTTP %d)", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 15<<20))
	if err != nil {
		return nil, "", err
	}
	if len(data) < 256 {
		return nil, "", errors.New("下载的图片内容无效")
	}

	ext := ".jpg"
	ct := strings.ToLower(resp.Header.Get("Content-Type"))
	switch {
	case strings.Contains(ct, "png"):
		ext = ".png"
	case strings.Contains(ct, "webp"):
		ext = ".webp"
	case strings.Contains(ct, "gif"):
		ext = ".gif"
	}
	return data, "import" + ext, nil
}

func extractPageTitle(page string) string {
	if m := ogTitleRe.FindStringSubmatch(page); len(m) >= 2 {
		return cleanHTMLText(m[1])
	}
	if m := titleTagRe.FindStringSubmatch(page); len(m) >= 2 {
		t := cleanHTMLText(m[1])
		for _, sep := range []string{"-淘宝网", "-tmall.com天猫", "- 天猫", "- 京东", "_小红书"} {
			if idx := strings.Index(t, sep); idx > 0 {
				t = strings.TrimSpace(t[:idx])
			}
		}
		return t
	}
	return ""
}

func extractCandidateImages(page string, base *url.URL) []string {
	var out []string
	seen := map[string]bool{}
	add := func(raw string) {
		raw = strings.ReplaceAll(strings.TrimSpace(raw), `\/`, `/`)
		if raw == "" || strings.HasPrefix(raw, "data:") || strings.HasSuffix(strings.ToLower(raw), ".svg") {
			return
		}
		low := strings.ToLower(raw)
		if strings.Contains(low, "avatar") || strings.Contains(low, "logo") || strings.Contains(low, "icon") || strings.Contains(low, "qrcode") || strings.Contains(low, "sprite") {
			return
		}
		if strings.HasPrefix(raw, "//") {
			raw = "https:" + raw
		} else if !strings.HasPrefix(raw, "http://") && !strings.HasPrefix(raw, "https://") && base != nil {
			if ref, err := url.Parse(raw); err == nil {
				raw = base.ResolveReference(ref).String()
			}
		}
		u := NormalizeImageURL(raw)
		if u == "" || seen[u] {
			return
		}
		seen[u] = true
		out = append(out, u)
	}

	for _, m := range ogImageRe.FindAllStringSubmatch(page, 6) {
		if len(m) >= 2 {
			add(m[1])
		}
	}
	for _, m := range jsonImgRe.FindAllStringSubmatch(page, 12) {
		if len(m) >= 2 {
			add(m[1])
		}
	}
	for _, m := range imgSrcRe.FindAllStringSubmatch(page, 20) {
		if len(m) >= 2 {
			add(m[1])
		}
		if len(out) >= 8 {
			break
		}
	}
	return out
}

func cleanHTMLText(s string) string {
	s = html.UnescapeString(s)
	s = multiSpaceRe.ReplaceAllString(strings.TrimSpace(s), " ")
	return s
}

// TaobaoExtractorJS is a self-contained browser script used both by the embedded Taobao login window
// and as a user-copyable bookmarklet / DevTools snippet for zero-risk local order export.
const TaobaoExtractorJS = `(function(){
  var items = [];
  var seen = {};
  function normImg(src) {
    if (!src) return "";
    if (src.indexOf("//") === 0) src = "https:" + src;
    return src.replace(/_\d+x\d+(?:q\d+)?(?:\.(?:jpg|jpeg|png|webp))?(?:_\.webp)?$/i, "").replace(/_\.webp$/i, "");
  }
  function pushItem(rec) {
    if (!rec.title && !rec.imageUrl) return;
    var key = (rec.orderId || "") + "|" + (rec.title || "") + "|" + (rec.imageUrl || "");
    if (seen[key]) return;
    seen[key] = true;
    items.push(rec);
  }
  // 1) Taobao bought list DOM (classic + modern React order cards)
  var containers = document.querySelectorAll('[data-id], .bought-wrapper-mod__trade-order___2lrzV, .index-mod__order-container___1ur4-, [class*="order-container"], [class*="trade-order"], table.bought-table');
  containers.forEach(function(box) {
    var orderId = box.getAttribute('data-id') || '';
    var textAll = box.innerText || '';
    var dateMatch = textAll.match(/20\d{2}-\d{2}-\d{2}/);
    var orderDate = dateMatch ? dateMatch[0] : '';
    var shopEl = box.querySelector('[class*="seller"], [class*="shop"], a[href*="shop"]');
    var shop = shopEl ? (shopEl.textContent || '').trim() : '';
    var imgs = box.querySelectorAll('img');
    imgs.forEach(function(img) {
      var src = img.getAttribute('src') || img.getAttribute('data-src') || '';
      if (!src || src.indexOf('alicdn') === -1 && src.indexOf('tbcdn') === -1) return;
      var w = img.naturalWidth || img.width || 0;
      if (w > 0 && w < 36) return;
      var row = img.closest('tr, [class*="item"], [class*="suborder"], li') || box;
      var titleEl = row.querySelector('a[href*="item.taobao"], a[href*="detail.tmall"], a[href*="detail.taobao"], [class*="title"], [class*="name"]');
      var title = titleEl ? (titleEl.textContent || '').trim() : (img.getAttribute('alt') || '').trim();
      var skuEl = row.querySelector('[class*="sku"], [class*="props"], [class*="spec"], p[style*="color"]');
      var sku = skuEl ? (skuEl.textContent || '').trim() : '';
      var itemUrl = titleEl && titleEl.href ? titleEl.href : '';
      if (title.length >= 2) {
        pushItem({
          orderId: orderId,
          orderDate: orderDate,
          title: title,
          sku: sku,
          shop: shop,
          imageUrl: normImg(src),
          itemUrl: itemUrl
        });
      }
    });
  });
  // 2) Generic fallback for any e-commerce order page (JD / Dewu / etc.)
  if (items.length === 0) {
    document.querySelectorAll('a[href*="item"], a[href*="detail"], a[href*="product"]').forEach(function(a) {
      var img = a.querySelector('img') || (a.parentElement && a.parentElement.querySelector('img'));
      if (!img) return;
      var src = img.getAttribute('src') || img.getAttribute('data-src') || '';
      var title = (a.textContent || img.getAttribute('alt') || '').trim();
      if (title.length >= 4 && src) {
        pushItem({ title: title, imageUrl: normImg(src), itemUrl: a.href || '' });
      }
    });
  }
  return JSON.stringify({ items: items });
})()`
