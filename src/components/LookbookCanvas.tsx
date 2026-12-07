import React, { useEffect, useState } from "react";
import type { BodyProfile, GarmentItem, MannequinModel, OutfitPlan } from "../lib/bridge";
import { BODY_SHAPES, CATEGORY_MAP } from "../lib/constants";
import { IconCheck, IconHeart, IconRefresh, IconTrash } from "./Icons";

interface LookbookCanvasProps {
  plan: OutfitPlan;
  itemsById: Record<string, GarmentItem>;
  allItems: GarmentItem[];
  mannequin?: MannequinModel;
  mannequinAngle?: string;
  onChangeAngle?: (angleKey: string) => void;
  profile?: BodyProfile;
  onSwapSlot?: (category: string, newItemId: string) => void;
  onSave?: (plan: OutfitPlan) => void;
  onToggleFavorite?: (id: string) => void;
  onDelete?: (id: string) => void;
  saving?: boolean;
}

const LEFT_SLOTS = ["headwear", "outerwear", "top", "accessory"];
const RIGHT_SLOTS = ["onepiece", "bottom", "bag", "shoes"];

export const LookbookCanvas: React.FC<LookbookCanvasProps> = ({
  plan,
  itemsById,
  allItems,
  mannequin,
  mannequinAngle,
  onChangeAngle,
  profile,
  onSwapSlot,
  onSave,
  onToggleFavorite,
  onDelete,
  saving,
}) => {
  const [viewMode, setViewMode] = useState<"mannequin" | "flatlay">("mannequin");
  const [swappingCat, setSwappingCat] = useState<string | null>(null);
  const [localAngle, setLocalAngle] = useState<string>(
    mannequinAngle || plan.mannequinAngle || mannequin?.angles?.[0]?.key || "front",
  );

  useEffect(() => {
    const next = mannequinAngle || plan.mannequinAngle || mannequin?.angles?.[0]?.key || "front";
    setLocalAngle(next);
  }, [mannequinAngle, plan.mannequinAngle, mannequin?.id]);

  const angles = mannequin?.angles ?? [];
  const activeAngleKey = mannequinAngle ?? localAngle;
  const activeAngle = angles.find((a) => a.key === activeAngleKey) ?? angles[0];
  const mannequinDisplayUrl = activeAngle?.imageUrl || mannequin?.imageUrl || "";
  const outfitItems = plan.itemIds
    .map((id) => itemsById[id])
    .filter((x): x is GarmentItem => Boolean(x));

  const slotItem = (cat: string): GarmentItem | undefined => {
    const bySlot = plan.slots?.[cat];
    if (bySlot && itemsById[bySlot]) return itemsById[bySlot];
    return outfitItems.find((it) => it.category === cat);
  };

  const leftItems = LEFT_SLOTS.map((cat) => ({ cat, item: slotItem(cat) })).filter((x) => x.item);
  const rightItems = RIGHT_SLOTS.map((cat) => ({ cat, item: slotItem(cat) })).filter((x) => x.item);

  const shapeLabel =
    BODY_SHAPES.find((b) => b.id === profile?.bodyShape)?.label ?? "标准比例";

  const renderSlotCard = (cat: string, item: GarmentItem) => {
    const candidates = allItems.filter((g) => g.category === cat && g.id !== item.id);
    const isSwapping = swappingCat === cat;

    return (
      <div key={`${cat}-${item.id}`} className="slot-card" style={{ flexDirection: "column", display: "flex", gap: 8 }}>
        <div style={{ display: "grid", gridTemplateColumns: "60px 1fr", gap: 10, alignItems: "center", width: "100%" }}>
          <div className="slot-card-thumb">
            <img src={item.imageUrl} alt={item.name} />
          </div>
          <div className="slot-card-info">
            <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between", gap: 6 }}>
              <span className="slot-card-cat">{CATEGORY_MAP[cat]?.shortLabel ?? cat}</span>
              {onSwapSlot && candidates.length > 0 && (
                <button
                  type="button"
                  className="btn btn-ghost btn-sm"
                  style={{ height: 22, padding: "0 6px", fontSize: 11 }}
                  onClick={() => setSwappingCat(isSwapping ? null : cat)}
                >
                  <IconRefresh size={12} />
                  {isSwapping ? "收起" : "替换"}
                </button>
              )}
            </div>
            <div className="slot-card-name" title={item.name}>
              {item.name}
            </div>
            <div style={{ display: "flex", alignItems: "center", gap: 5, fontSize: 11.5, color: "var(--ink-muted)" }}>
              <span className="swatch" style={{ background: item.colorHex }} />
              <span>{item.colorName}</span>
              {item.size && <span>· {item.size}</span>}
            </div>
          </div>
        </div>

        {isSwapping && onSwapSlot && (
          <div
            style={{
              width: "100%",
              paddingTop: 8,
              borderTop: "1px solid var(--border)",
              display: "flex",
              gap: 6,
              overflowX: "auto",
            }}
          >
            {candidates.map((cand) => (
              <button
                key={cand.id}
                type="button"
                className="lock-item"
                onClick={() => {
                  onSwapSlot(cat, cand.id);
                  setSwappingCat(null);
                }}
              >
                <img src={cand.imageUrl} alt={cand.name} />
                <span>{cand.name}</span>
              </button>
            ))}
          </div>
        )}
      </div>
    );
  };

  return (
    <article className="lookbook-board">
      <header className="lookbook-head">
        <div>
          <div style={{ display: "flex", alignItems: "center", gap: 8, flexWrap: "wrap", marginBottom: 6 }}>
            <span className={`tag ${plan.engineSource === "ai_llm" ? "tag-accent" : "tag-amber"}`}>
              {plan.engineSource === "ai_llm"
                ? `AI 大模型 · ${plan.modelName || "LLM"}`
                : "本地智能规则引擎"}
            </span>
            <span className="tag">{plan.style}</span>
            <span className="tag">{plan.occasion}</span>
            <span className="tag tag-sage mono">契合度 {plan.matchScore}%</span>
          </div>
          <h2 className="lookbook-title">{plan.title}</h2>
        </div>

        <div style={{ display: "flex", alignItems: "center", gap: 8, flexWrap: "wrap" }}>
          <div className="chip-row">
            <button
              type="button"
              className={`chip${viewMode === "mannequin" ? " active" : ""}`}
              onClick={() => setViewMode("mannequin")}
            >
              白模结构图
            </button>
            <button
              type="button"
              className={`chip${viewMode === "flatlay" ? " active" : ""}`}
              onClick={() => setViewMode("flatlay")}
            >
              杂志平铺图
            </button>
          </div>

          {onSave && (
            <button
              type="button"
              className="btn btn-primary btn-sm"
              disabled={saving}
              onClick={() => onSave(plan)}
            >
              <IconCheck size={14} />
              {plan.saved ? "更新搭配" : "保存到搭配库"}
            </button>
          )}
          {onToggleFavorite && plan.saved && (
            <button
              type="button"
              className="btn btn-sm"
              onClick={() => onToggleFavorite(plan.id)}
              aria-label="收藏搭配"
            >
              <IconHeart size={14} filled={plan.favorite} />
              {plan.favorite ? "已收藏" : "收藏"}
            </button>
          )}
          {onDelete && plan.saved && (
            <button
              type="button"
              className="btn btn-danger btn-sm"
              onClick={() => onDelete(plan.id)}
              aria-label="删除搭配"
            >
              <IconTrash size={14} />
            </button>
          )}
        </div>
      </header>

      {viewMode === "mannequin" ? (
        <div className="mannequin-stage">
          <div className="mannequin-column">
            {leftItems.length > 0 ? (
              leftItems.map(({ cat, item }) => renderSlotCard(cat, item!))
            ) : (
              <div className="banner">未搭配上装/外套部位</div>
            )}
          </div>

          <div>
            <div className="mannequin-center">
              {mannequinDisplayUrl ? (
                <img src={mannequinDisplayUrl} alt={mannequin?.name ?? "白模"} />
              ) : (
                <div style={{ padding: 20, textAlign: "center", color: "var(--ink-muted)" }}>未选择白模</div>
              )}
              <div className="mannequin-caption">
                <span>
                  {mannequin?.poseCode ? `${mannequin.poseCode} ` : ""}
                  {mannequin?.name ?? "默认白模"}
                </span>
                {profile && (
                  <span className="mono">
                    {Math.round(profile.heightCm)}cm · {shapeLabel}
                  </span>
                )}
              </div>
            </div>
            {angles.length > 1 && (
              <div className="angle-bar" role="group" aria-label="白模拍摄视角">
                {angles.map((a) => (
                  <button
                    key={a.key}
                    type="button"
                    className={`angle-pill${activeAngle?.key === a.key ? " active" : ""}`}
                    onClick={() => {
                      setLocalAngle(a.key);
                      onChangeAngle?.(a.key);
                    }}
                  >
                    {a.labelZh}
                  </button>
                ))}
              </div>
            )}
          </div>

          <div className="mannequin-column">
            {rightItems.length > 0 ? (
              rightItems.map(({ cat, item }) => renderSlotCard(cat, item!))
            ) : (
              <div className="banner">未搭配下装/鞋履部位</div>
            )}
          </div>
        </div>
      ) : (
        <div className="flatlay-grid">
          {outfitItems.map((it) => (
            <div key={it.id} className="flatlay-tile">
              <img src={it.imageUrl} alt={it.name} />
              <div className="flatlay-tile-meta">
                <div className="slot-card-cat">{CATEGORY_MAP[it.category]?.shortLabel ?? it.category}</div>
                <div className="slot-card-name">{it.name}</div>
                <div style={{ display: "flex", alignItems: "center", gap: 5, fontSize: 11.5, color: "var(--ink-muted)", marginTop: 3 }}>
                  <span className="swatch" style={{ background: it.colorHex }} />
                  <span>{it.colorName}</span>
                </div>
              </div>
            </div>
          ))}
        </div>
      )}

      <div className="lookbook-insights">
        <div className="insight-block">
          <h4>搭配思路与色卡</h4>
          <p>{plan.rationale}</p>
          {plan.colorPalette.length > 0 && (
            <div className="palette-strip" style={{ marginTop: 12 }}>
              {plan.colorPalette.map((hex) => (
                <span key={hex} className="palette-pill">
                  <span className="swatch" style={{ background: hex }} />
                  {hex}
                </span>
              ))}
            </div>
          )}
        </div>

        <div className="insight-block">
          <h4>个人体形修饰建议</h4>
          <p>{plan.bodyFitAdvice}</p>
          {plan.stylingTips.length > 0 && (
            <>
              <h4 style={{ marginTop: 14 }}>穿着细节建议</h4>
              <ul className="tips-list">
                {plan.stylingTips.map((tip, idx) => (
                  <li key={idx}>{tip}</li>
                ))}
              </ul>
            </>
          )}
        </div>
      </div>
    </article>
  );
};
