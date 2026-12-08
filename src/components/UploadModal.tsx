import React, { useEffect, useRef, useState } from "react";
import {
  fileToDataURL,
  inMyGoRuntime,
  wardrobeApi,
  type GarmentInput,
  type GarmentItem,
} from "../lib/bridge";
import { CATEGORY_MAP, GARMENT_CATEGORIES, SEASONS, STYLE_TAGS } from "../lib/constants";
import { IconClose, IconSparkle, IconUpload } from "./Icons";

interface UploadModalProps {
  open: boolean;
  editingItem: GarmentItem | null;
  defaultCategory?: string;
  initialFile?: File | null;
  aiReady?: boolean;
  cutoutReady?: boolean;
  onClose: () => void;
  onSaved: (item: GarmentItem) => void;
}

export const UploadModal: React.FC<UploadModalProps> = ({
  open,
  editingItem,
  defaultCategory,
  initialFile,
  aiReady = false,
  cutoutReady = false,
  onClose,
  onSaved,
}) => {
  const fileRef = useRef<HTMLInputElement>(null);
  const [name, setName] = useState("");
  const [category, setCategory] = useState(defaultCategory || "top");
  const [subCategory, setSubCategory] = useState("");
  const [imagePath, setImagePath] = useState("");
  const [imageUrl, setImageUrl] = useState("");
  const [colorHex, setColorHex] = useState("#8C857B");
  const [colorName, setColorName] = useState("中性色");
  const [seasons, setSeasons] = useState<string[]>(["spring", "autumn"]);
  const [styles, setStyles] = useState<string[]>(["极简"]);
  const [size, setSize] = useState("");
  const [brand, setBrand] = useState("");
  const [fitNote, setFitNote] = useState("");
  const [favorite, setFavorite] = useState(false);

  const [uploading, setUploading] = useState(false);
  const [cutting, setCutting] = useState(false);
  const [analyzing, setAnalyzing] = useState(false);
  const [saving, setSaving] = useState(false);
  const [dragging, setDragging] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    if (!open) return;
    setError("");
    if (editingItem) {
      setName(editingItem.name);
      setCategory(editingItem.category);
      setSubCategory(editingItem.subCategory);
      setImagePath(editingItem.imagePath);
      setImageUrl(editingItem.imageUrl);
      setColorHex(editingItem.colorHex || "#8C857B");
      setColorName(editingItem.colorName || "中性色");
      setSeasons(editingItem.seasons.length > 0 ? editingItem.seasons : ["spring", "autumn"]);
      setStyles(editingItem.styles);
      setSize(editingItem.size ?? "");
      setBrand(editingItem.brand ?? "");
      setFitNote(editingItem.fitNote ?? "");
      setFavorite(editingItem.favorite);
    } else {
      const cat = defaultCategory && defaultCategory !== "all" ? defaultCategory : "top";
      setName("");
      setCategory(cat);
      setSubCategory(CATEGORY_MAP[cat]?.subCategories[0] ?? "");
      setImagePath("");
      setImageUrl("");
      setColorHex("#8C857B");
      setColorName("中性色");
      setSeasons(["spring", "autumn"]);
      setStyles(["极简", "通勤"]);
      setSize("");
      setBrand("");
      setFitNote("");
      setFavorite(false);
      if (initialFile) {
        void handleFile(initialFile);
      }
    }
  }, [open, editingItem, defaultCategory, initialFile]);

  if (!open) return null;

  const currentCatMeta = CATEGORY_MAP[category] ?? GARMENT_CATEGORIES[0]!;

  const applyUploaded = (res: { imagePath: string; imageUrl: string; colorHex: string; colorName: string }, fallbackName?: string) => {
    if (!res.imagePath) return;
    setImagePath(res.imagePath);
    setImageUrl(res.imageUrl);
    if (res.colorHex) setColorHex(res.colorHex);
    if (res.colorName) setColorName(res.colorName);
    if (!name.trim() && fallbackName) {
      const stem = fallbackName.replace(/\.[^.]+$/, "").replace(/[_-]+/g, " ").trim();
      if (stem) setName(stem);
    }
  };

  const handleFile = async (file: File) => {
    setError("");
    setUploading(true);
    try {
      const dataUrl = await fileToDataURL(file);
      const uploaded = await wardrobeApi.uploadImageBase64(file.name, dataUrl);
      applyUploaded(uploaded, file.name);
    } catch (err) {
      setError(err instanceof Error ? err.message : "图片上传失败");
    } finally {
      setUploading(false);
    }
  };

  const handleNativePick = async () => {
    setError("");
    setUploading(true);
    try {
      const uploaded = await wardrobeApi.pickImage();
      if (uploaded.imagePath) {
        applyUploaded(uploaded);
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : "选择图片失败");
    } finally {
      setUploading(false);
    }
  };

  const handleCutout = async () => {
    if (!imagePath) return;
    setError("");
    setCutting(true);
    try {
      const cut = await wardrobeApi.cutoutImage(imagePath);
      if (cut.imagePath) {
        applyUploaded(cut);
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : "离线抠图失败");
    } finally {
      setCutting(false);
    }
  };

  const handleAnalyze = async () => {
    if (!imagePath) return;
    setError("");
    setAnalyzing(true);
    try {
      const res = await wardrobeApi.analyzeImage(imagePath, name);
      if (res.name) setName(res.name);
      if (res.category) setCategory(res.category);
      if (res.subCategory) setSubCategory(res.subCategory);
      if (res.colorName) setColorName(res.colorName);
      if (res.seasons && res.seasons.length > 0) setSeasons(res.seasons);
      if (res.styles && res.styles.length > 0) setStyles(res.styles);
      if (res.brand) setBrand(res.brand);
      if (res.fitNote) setFitNote(res.fitNote);
    } catch (err) {
      setError(err instanceof Error ? err.message : "AI 识图打标失败");
    } finally {
      setAnalyzing(false);
    }
  };

  const toggleItem = (list: string[], val: string, setter: (v: string[]) => void) => {
    if (list.includes(val)) {
      setter(list.filter((x) => x !== val));
    } else {
      setter([...list, val]);
    }
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError("");
    if (!imagePath) {
      setError("请先上传服装或鞋履照片");
      return;
    }
    if (!name.trim()) {
      setError("请输入单品名称");
      return;
    }
    setSaving(true);
    try {
      const payload: GarmentInput = {
        id: editingItem?.id,
        name: name.trim(),
        category,
        subCategory: subCategory.trim() || currentCatMeta.subCategories[0] || "",
        imagePath,
        colorHex,
        colorName: colorName.trim() || "中性色",
        seasons: seasons.length > 0 ? seasons : ["spring", "autumn"],
        styles,
        size: size.trim() || undefined,
        brand: brand.trim() || undefined,
        fitNote: fitNote.trim() || undefined,
        favorite,
      };
      const saved = editingItem
        ? await wardrobeApi.updateItem(payload)
        : await wardrobeApi.createItem(payload);
      onSaved(saved);
      onClose();
    } catch (err) {
      setError(err instanceof Error ? err.message : "保存失败");
    } finally {
      setSaving(false);
    }
  };

  return (
    <div
      className="modal-backdrop"
      role="dialog"
      aria-modal="true"
      aria-labelledby="upload-modal-title"
      onClick={(e) => {
        if (e.target === e.currentTarget) onClose();
      }}
    >
      <form className="modal-card" onSubmit={handleSubmit}>
        <div className="modal-header">
          <h2 id="upload-modal-title">{editingItem ? "编辑单品信息" : "添加新单品到衣橱"}</h2>
          <button type="button" className="btn btn-ghost btn-icon" onClick={onClose} aria-label="关闭弹窗">
            <IconClose />
          </button>
        </div>

        <div className="modal-body">
          {error && <div className="banner error">{error}</div>}

          <div className="upload-grid">
            <div style={{ display: "flex", flexDirection: "column", gap: 10 }}>
              <div
                className={`dropzone${dragging ? " dragging" : ""}`}
                onDragOver={(e) => {
                  e.preventDefault();
                  setDragging(true);
                }}
                onDragLeave={() => setDragging(false)}
                onDrop={(e) => {
                  e.preventDefault();
                  setDragging(false);
                  const f = e.dataTransfer.files?.[0];
                  if (f) void handleFile(f);
                }}
              >
                {imageUrl ? (
                  <img src={imageUrl} alt={name || "单品预览"} />
                ) : (
                  <>
                    <IconUpload size={24} />
                    <div style={{ fontSize: 13, fontWeight: 500 }}>
                      {uploading ? "正在上传并分析色调..." : "拖拽单品照片到此"}
                    </div>
                    <div style={{ fontSize: 11.5, color: "var(--ink-muted)" }}>
                      支持 PNG / JPG / WebP，自动提取主色
                    </div>
                  </>
                )}
              </div>

              <input
                ref={fileRef}
                type="file"
                accept="image/png,image/jpeg,image/webp,image/gif"
                style={{ display: "none" }}
                onChange={(e) => {
                  const f = e.target.files?.[0];
                  if (f) void handleFile(f);
                  e.target.value = "";
                }}
              />

              <div style={{ display: "flex", gap: 8 }}>
                <button
                  type="button"
                  className="btn"
                  style={{ flex: 1 }}
                  disabled={uploading}
                  onClick={() => fileRef.current?.click()}
                >
                  <IconUpload size={15} />
                  {imageUrl ? "更换照片" : "选择图片"}
                </button>
                {inMyGoRuntime() && (
                  <button
                    type="button"
                    className="btn"
                    disabled={uploading}
                    onClick={() => void handleNativePick()}
                  >
                    系统相册
                  </button>
                )}
              </div>

              {imagePath && (
                <div style={{ display: "flex", gap: 8 }}>
                  <button
                    type="button"
                    className="btn btn-sm"
                    style={{ flex: 1 }}
                    disabled={cutting || !cutoutReady}
                    title={cutoutReady ? "使用 macOS 原生 Vision 离线去除背景" : "需 macOS 14+ 桌面客户端支持"}
                    onClick={() => void handleCutout()}
                  >
                    {cutting ? "抠图中..." : "一键去背景"}
                  </button>
                  <button
                    type="button"
                    className="btn btn-sm"
                    style={{ flex: 1 }}
                    disabled={analyzing || !aiReady}
                    title={aiReady ? "调用已配置的多模态 AI 自动识别分类、名称与风格" : "请先在设置页接入 AI 模型"}
                    onClick={() => void handleAnalyze()}
                  >
                    <IconSparkle size={13} />
                    {analyzing ? "AI 识别中..." : "AI 自动打标"}
                  </button>
                </div>
              )}

              <div
                style={{
                  display: "flex",
                  alignItems: "center",
                  gap: 8,
                  padding: "8px 10px",
                  borderRadius: "var(--radius-md)",
                  background: "var(--surface-subtle)",
                  border: "1px solid var(--border)",
                }}
              >
                <input
                  type="color"
                  value={colorHex}
                  onChange={(e) => setColorHex(e.target.value.toUpperCase())}
                  aria-label="主色调"
                  style={{ width: 28, height: 28, border: "none", background: "none", padding: 0, cursor: "pointer" }}
                />
                <input
                  className="input"
                  style={{ padding: "4px 8px", fontSize: 12.5 }}
                  value={colorName}
                  onChange={(e) => setColorName(e.target.value)}
                  placeholder="色名（如 燕麦米）"
                />
                <span className="mono" style={{ fontSize: 11, color: "var(--ink-muted)" }}>
                  {colorHex}
                </span>
              </div>
            </div>

            <div style={{ display: "flex", flexDirection: "column", gap: 14 }}>
              <div className="field">
                <label className="field-label" htmlFor="garment-name">
                  单品名称 *
                </label>
                <input
                  id="garment-name"
                  className="input"
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                  placeholder="例：卡其色双排扣长风衣 / 白色复古德训鞋"
                  required
                />
              </div>

              <div className="field">
                <span className="field-label">穿着部位 *</span>
                <div className="chip-row">
                  {GARMENT_CATEGORIES.map((c) => (
                    <button
                      key={c.id}
                      type="button"
                      className={`chip chip-accent${category === c.id ? " active" : ""}`}
                      onClick={() => {
                        setCategory(c.id);
                        setSubCategory(c.subCategories[0] ?? "");
                      }}
                    >
                      {c.shortLabel}
                    </button>
                  ))}
                </div>
              </div>

              <div className="form-grid-2">
                <div className="field">
                  <label className="field-label" htmlFor="garment-sub">
                    细分品类
                  </label>
                  <input
                    id="garment-sub"
                    className="input"
                    list="subcategory-list"
                    value={subCategory}
                    onChange={(e) => setSubCategory(e.target.value)}
                    placeholder="如 衬衫、乐福鞋"
                  />
                  <datalist id="subcategory-list">
                    {currentCatMeta.subCategories.map((sub) => (
                      <option key={sub} value={sub} />
                    ))}
                  </datalist>
                </div>
                <div className="field">
                  <label className="field-label" htmlFor="garment-size">
                    尺码 / 鞋码
                  </label>
                  <input
                    id="garment-size"
                    className="input"
                    value={size}
                    onChange={(e) => setSize(e.target.value)}
                    placeholder="如 M / 27 / EU 38"
                  />
                </div>
              </div>

              <div className="field">
                <span className="field-label">适用季节</span>
                <div className="chip-row">
                  {SEASONS.map((s) => (
                    <button
                      key={s.id}
                      type="button"
                      className={`chip${seasons.includes(s.id) ? " active" : ""}`}
                      onClick={() => toggleItem(seasons, s.id, setSeasons)}
                    >
                      {s.label}季
                    </button>
                  ))}
                </div>
              </div>

              <div className="field">
                <span className="field-label">风格标签</span>
                <div className="chip-row">
                  {STYLE_TAGS.map((tag) => (
                    <button
                      key={tag}
                      type="button"
                      className={`chip${styles.includes(tag) ? " active" : ""}`}
                      onClick={() => toggleItem(styles, tag, setStyles)}
                    >
                      {tag}
                    </button>
                  ))}
                </div>
              </div>

              <div className="form-grid-2">
                <div className="field">
                  <label className="field-label" htmlFor="garment-brand">
                    品牌（可选）
                  </label>
                  <input
                    id="garment-brand"
                    className="input"
                    value={brand}
                    onChange={(e) => setBrand(e.target.value)}
                    placeholder="如 COS / Uniqlo"
                  />
                </div>
                <div className="field">
                  <label className="field-label" htmlFor="garment-fit">
                    版型与面料备注（供 AI 参考）
                  </label>
                  <input
                    id="garment-fit"
                    className="input"
                    value={fitNote}
                    onChange={(e) => setFitNote(e.target.value)}
                    placeholder="如 高腰直筒 / 宽松落肩"
                  />
                </div>
              </div>
            </div>
          </div>
        </div>

        <div className="modal-footer">
          <button type="button" className="btn btn-ghost" onClick={onClose}>
            取消
          </button>
          <button type="submit" className="btn btn-primary" disabled={saving || uploading}>
            {saving ? "保存中..." : editingItem ? "保存修改" : "收录到衣橱"}
          </button>
        </div>
      </form>
    </div>
  );
};
