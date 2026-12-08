import React, { useEffect, useMemo, useState } from "react";
import { wardrobeApi, type GarmentItem } from "../lib/bridge";
import { CATEGORY_MAP, GARMENT_CATEGORIES, SEASONS } from "../lib/constants";
import { IconEdit, IconHeart, IconPin, IconPlus, IconSearch, IconSparkle, IconTrash, IconUpload } from "../components/Icons";
import { UploadModal } from "../components/UploadModal";
import { QuickImportModal } from "../components/QuickImportModal";

interface WardrobePageProps {
  items: GarmentItem[];
  aiReady: boolean;
  cutoutReady: boolean;
  onRefresh: () => Promise<void>;
  onStartStudioWithItem: (itemId: string) => void;
  onNotify: (msg: string) => void;
}

export const WardrobePage: React.FC<WardrobePageProps> = ({
  items,
  aiReady,
  cutoutReady,
  onRefresh,
  onStartStudioWithItem,
  onNotify,
}) => {
  const [category, setCategory] = useState<string>("all");
  const [season, setSeason] = useState<string>("all");
  const [favoriteOnly, setFavoriteOnly] = useState(false);
  const [query, setQuery] = useState("");
  const [modalOpen, setModalOpen] = useState(false);
  const [quickImportOpen, setQuickImportOpen] = useState(false);
  const [pastedFile, setPastedFile] = useState<File | null>(null);
  const [editingItem, setEditingItem] = useState<GarmentItem | null>(null);
  const [busyDemo, setBusyDemo] = useState(false);

  useEffect(() => {
    const onPaste = (e: ClipboardEvent) => {
      if (modalOpen || quickImportOpen) return;
      const target = e.target as HTMLElement | null;
      if (target && (target.tagName === "INPUT" || target.tagName === "TEXTAREA")) return;
      const file = Array.from(e.clipboardData?.files ?? []).find((f) => f.type.startsWith("image/"));
      if (file) {
        e.preventDefault();
        setEditingItem(null);
        setPastedFile(file);
        setModalOpen(true);
        onNotify("已捕获剪贴板图片，正在打开单品入库弹窗");
      }
    };
    window.addEventListener("paste", onPaste);
    return () => window.removeEventListener("paste", onPaste);
  }, [modalOpen, quickImportOpen, onNotify]);

  const counts = useMemo(() => {
    const map: Record<string, number> = { all: items.length };
    for (const it of items) {
      map[it.category] = (map[it.category] ?? 0) + 1;
    }
    return map;
  }, [items]);

  const demoCount = useMemo(() => items.filter((it) => it.isDemo).length, [items]);

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase();
    return items.filter((it) => {
      if (category !== "all" && it.category !== category) return false;
      if (favoriteOnly && !it.favorite) return false;
      if (season !== "all" && !it.seasons.includes(season)) return false;
      if (q) {
        const hay = `${it.name} ${it.subCategory} ${it.colorName} ${it.brand ?? ""} ${it.styles.join(" ")}`.toLowerCase();
        if (!hay.includes(q)) return false;
      }
      return true;
    });
  }, [items, category, season, favoriteOnly, query]);

  const handleLoadDemo = async () => {
    setBusyDemo(true);
    try {
      await wardrobeApi.loadDemoWardrobe();
      await onRefresh();
      onNotify("已加载 12 件演示单品（涵盖帽饰、外套、上装、下装、连衣裙、鞋履、包袋与配饰）");
    } catch (err) {
      onNotify(err instanceof Error ? err.message : "加载演示衣橱失败");
    } finally {
      setBusyDemo(false);
    }
  };

  const handleClearDemo = async () => {
    setBusyDemo(true);
    try {
      await wardrobeApi.clearDemoWardrobe();
      await onRefresh();
      onNotify("已移除演示示例单品，保留了你自己的单品");
    } catch (err) {
      onNotify(err instanceof Error ? err.message : "清理失败");
    } finally {
      setBusyDemo(false);
    }
  };

  const handleToggleFav = async (id: string) => {
    try {
      await wardrobeApi.toggleFavorite(id);
      await onRefresh();
    } catch (err) {
      onNotify(err instanceof Error ? err.message : "操作失败");
    }
  };

  const handleDelete = async (item: GarmentItem) => {
    try {
      await wardrobeApi.deleteItem(item.id);
      await onRefresh();
      onNotify(`已移除「${item.name}」`);
    } catch (err) {
      onNotify(err instanceof Error ? err.message : "删除失败");
    }
  };

  return (
    <div className="page-container">
      {demoCount > 0 && (
        <div className="banner info">
          <span>
            当前衣橱包含 <strong>{demoCount}</strong> 件「演示示例」单品用于快速体验，随时可一键清空并替换为你的真实衣物照片。
          </span>
          <button
            type="button"
            className="btn btn-sm"
            disabled={busyDemo}
            onClick={() => void handleClearDemo()}
          >
            清空演示单品
          </button>
        </div>
      )}

      {/* Body-part category pills */}
      <div className="chip-row" role="tablist" aria-label="服装与鞋履部位分类">
        <button
          type="button"
          role="tab"
          aria-selected={category === "all"}
          className={`chip chip-accent${category === "all" ? " active" : ""}`}
          onClick={() => setCategory("all")}
        >
          全部位 <span className="mono">{counts.all ?? 0}</span>
        </button>
        {GARMENT_CATEGORIES.map((c) => (
          <button
            key={c.id}
            type="button"
            role="tab"
            aria-selected={category === c.id}
            className={`chip chip-accent${category === c.id ? " active" : ""}`}
            onClick={() => setCategory(c.id)}
          >
            {c.shortLabel}
            <span className="mono" style={{ opacity: 0.78 }}>
              {counts[c.id] ?? 0}
            </span>
          </button>
        ))}
      </div>

      {/* Search + secondary filters */}
      <div className="filter-bar">
        <div className="chip-row">
          <div className="search-box">
            <IconSearch size={15} />
            <input
              className="input"
              placeholder="搜索单品名、颜色、风格..."
              value={query}
              onChange={(e) => setQuery(e.target.value)}
            />
          </div>
          <select
            className="select"
            style={{ width: 112 }}
            aria-label="按季节筛选"
            value={season}
            onChange={(e) => setSeason(e.target.value)}
          >
            <option value="all">全部季节</option>
            {SEASONS.map((s) => (
              <option key={s.id} value={s.id}>
                {s.label}季
              </option>
            ))}
          </select>
          <button
            type="button"
            className={`chip${favoriteOnly ? " active" : ""}`}
            onClick={() => setFavoriteOnly((v) => !v)}
          >
            <IconHeart size={13} filled={favoriteOnly} />
            常穿收藏
          </button>
        </div>

        <div className="chip-row">
          {items.length === 0 && (
            <button type="button" className="btn" disabled={busyDemo} onClick={() => void handleLoadDemo()}>
              <IconSparkle size={15} />
              加载演示衣橱
            </button>
          )}
          <button
            type="button"
            className="btn"
            onClick={() => setQuickImportOpen(true)}
          >
            <IconUpload size={14} />
            快捷导入 (淘宝/批量)
          </button>
          <button
            type="button"
            className="btn btn-primary"
            onClick={() => {
              setEditingItem(null);
              setPastedFile(null);
              setModalOpen(true);
            }}
          >
            <IconPlus size={15} />
            上传单品照片
          </button>
        </div>
      </div>

      {items.length === 0 ? (
        <div className="empty-state">
          <h3>你的私人衣橱还是空的</h3>
          <p>
            按帽饰、外套、上装、下装、连衣裙、鞋履、包袋等部位上传实拍照片，系统会自动识别主色调；你也可以先加载 12 件演示示例单品立即体验白模与 AI 搭配。
          </p>
          <div className="chip-row" style={{ marginTop: 6 }}>
            <button
              type="button"
              className="btn btn-primary"
              onClick={() => {
                setEditingItem(null);
                setModalOpen(true);
              }}
            >
              <IconPlus size={15} />
              上传第一件单品
            </button>
            <button type="button" className="btn" disabled={busyDemo} onClick={() => void handleLoadDemo()}>
              <IconSparkle size={15} />
              {busyDemo ? "加载中..." : "一键加载演示衣橱"}
            </button>
          </div>
        </div>
      ) : filtered.length === 0 ? (
        <div className="empty-state">
          <h3>没有匹配当前筛选条件的单品</h3>
          <p>尝试切换部位、季节或清空搜索关键词，或为此部位上传一件新单品。</p>
          <button
            type="button"
            className="btn"
            onClick={() => {
              setCategory("all");
              setSeason("all");
              setFavoriteOnly(false);
              setQuery("");
            }}
          >
            重置筛选
          </button>
        </div>
      ) : (
        <div className="garment-grid">
          {filtered.map((item) => (
            <article key={item.id} className="garment-card">
              <div className="garment-thumb">
                <img src={item.imageUrl} alt={item.name} loading="lazy" />
                <div className="garment-thumb-top">
                  <span className="overlay-tag">
                    {CATEGORY_MAP[item.category]?.shortLabel ?? item.category}
                  </span>
                  <button
                    type="button"
                    className={`garment-fav-btn${item.favorite ? " active" : ""}`}
                    onClick={() => void handleToggleFav(item.id)}
                    aria-label={item.favorite ? "取消收藏" : "设为常穿收藏"}
                  >
                    <IconHeart size={14} filled={item.favorite} />
                  </button>
                </div>
              </div>

              <div className="garment-body">
                <div className="garment-title-row">
                  <h3 className="garment-name">{item.name}</h3>
                  {item.isDemo && <span className="tag tag-amber">演示</span>}
                </div>

                <div className="garment-meta">
                  <span className="swatch" style={{ background: item.colorHex }} />
                  <span>{item.colorName}</span>
                  {item.subCategory && <span>· {item.subCategory}</span>}
                  {item.size && <span className="mono">· {item.size}</span>}
                </div>

                {item.styles.length > 0 && (
                  <div className="chip-row" style={{ gap: 4 }}>
                    {item.styles.slice(0, 3).map((st) => (
                      <span key={st} className="tag">
                        {st}
                      </span>
                    ))}
                  </div>
                )}

                <div className="garment-actions">
                  <button
                    type="button"
                    className="btn btn-ghost btn-sm"
                    onClick={() => onStartStudioWithItem(item.id)}
                    title="以这件单品为核心生成搭配"
                  >
                    <IconPin size={13} />
                    去搭配
                  </button>
                  <div style={{ display: "flex", gap: 4 }}>
                    <button
                      type="button"
                      className="btn btn-ghost btn-sm"
                      aria-label={`编辑 ${item.name}`}
                      onClick={() => {
                        setEditingItem(item);
                        setModalOpen(true);
                      }}
                    >
                      <IconEdit size={13} />
                    </button>
                    <button
                      type="button"
                      className="btn btn-ghost btn-sm"
                      style={{ color: "var(--danger)" }}
                      aria-label={`删除 ${item.name}`}
                      onClick={() => void handleDelete(item)}
                    >
                      <IconTrash size={13} />
                    </button>
                  </div>
                </div>
              </div>
            </article>
          ))}
        </div>
      )}

      <UploadModal
        open={modalOpen}
        editingItem={editingItem}
        defaultCategory={category}
        initialFile={pastedFile}
        aiReady={aiReady}
        cutoutReady={cutoutReady}
        onClose={() => {
          setModalOpen(false);
          setPastedFile(null);
        }}
        onSaved={async (saved) => {
          await onRefresh();
          onNotify(editingItem ? `已更新「${saved.name}」` : `已收录「${saved.name}」到衣橱`);
        }}
      />

      <QuickImportModal
        open={quickImportOpen}
        aiReady={aiReady}
        cutoutReady={cutoutReady}
        onClose={() => setQuickImportOpen(false)}
        onImported={async (count) => {
          await onRefresh();
          onNotify(`已成功批量导入 ${count} 件单品到你的私人衣橱`);
        }}
        onNotify={onNotify}
      />
    </div>
  );
};
