package importer

import (
	"testing"

	"mwardrobe/internal/model"
)

func TestNormalizeImageURL(t *testing.T) {
	in := "//img.alicdn.com/bao/uploaded/i1/12345/O1CN01abc.jpg_80x80q90.jpg_.webp"
	got := NormalizeImageURL(in)
	want := "https://img.alicdn.com/bao/uploaded/i1/12345/O1CN01abc.jpg"
	if got != want {
		t.Fatalf("NormalizeImageURL() = %q, want %q", got, want)
	}
}

func TestParseOrdersJSONFiltersApparelAndExtractsSKU(t *testing.T) {
	raw := `{
		"items": [
			{
				"orderId": "TB001",
				"orderDate": "2026-10-12",
				"title": "【2026秋季新款】极简通勤双面羊毛大衣女中长款",
				"sku": "颜色分类: 燕麦色; 尺码: M",
				"shop": "MASSIMO官方旗舰店",
				"imageUrl": "//img.alicdn.com/imgextra/i2/coat.jpg_100x100.jpg"
			},
			{
				"orderId": "TB002",
				"orderDate": "2026-10-12",
				"title": "维达抽纸家用实惠装整箱纸巾",
				"sku": "24包",
				"shop": "维达官方旗舰店",
				"imageUrl": "https://img.alicdn.com/imgextra/i2/tissue.jpg"
			},
			{
				"orderId": "TB003",
				"orderDate": "2026-07-08",
				"title": "复古德训鞋男女百搭平底休闲运动鞋",
				"sku": "米白 42码",
				"shop": "复古鞋履旗舰店",
				"imageUrl": "https://img.alicdn.com/imgextra/i2/shoe.png_80x80.jpg"
			}
		]
	}`

	items, err := ParseOrdersJSON(raw, "taobao_json", true)
	if err != nil {
		t.Fatalf("ParseOrdersJSON error: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 apparel items (tissue filtered out), got %d", len(items))
	}

	coat := items[0]
	if coat.Category != model.CategoryOuterwear || coat.SubCategory != "羊毛大衣" {
		t.Errorf("coat category = %s/%s, want outerwear/羊毛大衣", coat.Category, coat.SubCategory)
	}
	if coat.ColorName != "燕麦" {
		t.Errorf("coat color = %q, want 燕麦", coat.ColorName)
	}
	if coat.Size != "M" {
		t.Errorf("coat size = %q, want M", coat.Size)
	}
	if coat.Brand != "MASSIMO" {
		t.Errorf("coat brand = %q, want MASSIMO", coat.Brand)
	}
	if coat.ImageURL != "https://img.alicdn.com/imgextra/i2/coat.jpg" {
		t.Errorf("coat imageUrl = %q", coat.ImageURL)
	}

	shoe := items[1]
	if shoe.Category != model.CategoryShoes || shoe.SubCategory != "德训鞋" {
		t.Errorf("shoe category = %s/%s, want shoes/德训鞋", shoe.Category, shoe.SubCategory)
	}
	if shoe.Size != "42码" {
		t.Errorf("shoe size = %q, want 42码", shoe.Size)
	}
}
