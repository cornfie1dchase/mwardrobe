import React, { useMemo, useState } from "react";
import {
  outfitApi,
  type BodyProfile,
  type GarmentItem,
  type MannequinModel,
  type OutfitPlan,
} from "../lib/bridge";
import { IconHeart, IconSparkle } from "../components/Icons";
import { LookbookCanvas } from "../components/LookbookCanvas";

interface OutfitsPageProps {
  outfits: OutfitPlan[];
  items: GarmentItem[];
  mannequins: MannequinModel[];
  profile: BodyProfile;
  onRefresh: () => Promise<void>;
  onGoStudio: () => void;
  onNotify: (msg: string) => void;
}

export const OutfitsPage: React.FC<OutfitsPageProps> = ({
  outfits,
  items,
  mannequins,
  profile,
  onRefresh,
  onGoStudio,
  onNotify,
}) => {
  const [favOnly, setFavOnly] = useState(false);
  const [selectedId, setSelectedId] = useState<string>("");

  const itemsById = useMemo(
    () => Object.fromEntries(items.map((it) => [it.id, it])),
    [items],
  );
  const mannequinsById = useMemo(
    () => Object.fromEntries(mannequins.map((m) => [m.id, m])),
    [mannequins],
  );

  const visible = useMemo(
    () => (favOnly ? outfits.filter((o) => o.favorite) : outfits),
    [outfits, favOnly],
  );

  const selected = useMemo(
    () => visible.find((o) => o.id === selectedId) ?? visible[0],
    [visible, selectedId],
  );

  const handleToggleFav = async (id: string) => {
    try {
      await outfitApi.toggleFavorite(id);
      await onRefresh();
    } catch (err) {
      onNotify(err instanceof Error ? err.message : "操作失败");
    }
  };

  const handleDelete = async (id: string) => {
    try {
      await outfitApi.deleteOutfit(id);
      await onRefresh();
      onNotify("已从搭配库中删除该方案");
    } catch (err) {
      onNotify(err instanceof Error ? err.message : "删除失败");
    }
  };

  const handleSwapSlot = async (plan: OutfitPlan, category: string, newItemId: string) => {
    const prevId = plan.slots[category];
    const nextSlots = { ...plan.slots, [category]: newItemId };
    const nextIds = plan.itemIds.filter((id) => id !== prevId);
    if (!nextIds.includes(newItemId)) nextIds.push(newItemId);

    const palette: string[] = [];
    for (const id of nextIds) {
      const hex = itemsById[id]?.colorHex;
      if (hex && !palette.includes(hex)) palette.push(hex);
    }
    try {
      await outfitApi.saveOutfit({
        ...plan,
        itemIds: nextIds,
        slots: nextSlots,
        colorPalette: palette,
      });
      await onRefresh();
      onNotify("已更新方案中的单品搭配");
    } catch (err) {
      onNotify(err instanceof Error ? err.message : "更新失败");
    }
  };

  if (outfits.length === 0) {
    return (
      <div className="page-container">
        <div className="empty-state">
          <h3>还没有保存的穿搭方案</h3>
          <p>在 AI 搭配工作室生成你喜欢的造型，微调单品后点击「保存到搭配库」，就能建立属于自己的四季 Lookbook。</p>
          <button type="button" className="btn btn-primary" onClick={onGoStudio}>
            <IconSparkle size={15} />
            去 AI 搭配工作室生成
          </button>
        </div>
      </div>
    );
  }

  return (
    <div className="page-container">
      <div className="filter-bar">
        <div className="chip-row">
          <button
            type="button"
            className={`chip${!favOnly ? " active" : ""}`}
            onClick={() => setFavOnly(false)}
          >
            全部方案 <span className="mono">{outfits.length}</span>
          </button>
          <button
            type="button"
            className={`chip${favOnly ? " active" : ""}`}
            onClick={() => setFavOnly(true)}
          >
            <IconHeart size={13} filled={favOnly} />
            精选收藏 <span className="mono">{outfits.filter((o) => o.favorite).length}</span>
          </button>
        </div>
        <button type="button" className="btn btn-primary btn-sm" onClick={onGoStudio}>
          <IconSparkle size={14} />
          继续生成新搭配
        </button>
      </div>

      {visible.length === 0 ? (
        <div className="empty-state">
          <h3>暂无收藏的穿搭方案</h3>
          <p>点击任意方案右上角的收藏按钮，即可将其收录至精选收藏。</p>
        </div>
      ) : (
        <div style={{ display: "grid", gridTemplateColumns: "minmax(0, 290px) minmax(0, 1fr)", gap: 20, alignItems: "start" }} className="studio-layout">
          <div style={{ display: "flex", flexDirection: "column", gap: 10 }}>
            {visible.map((look) => {
              const active = selected?.id === look.id;
              return (
                <button
                  key={look.id}
                  type="button"
                  onClick={() => setSelectedId(look.id)}
                  className="panel"
                  style={{
                    padding: "14px 16px",
                    textAlign: "left",
                    borderColor: active ? "var(--accent)" : "var(--border)",
                    boxShadow: active ? "0 0 0 2px var(--accent-soft)" : "var(--shadow-sm)",
                    display: "flex",
                    flexDirection: "column",
                    gap: 8,
                  }}
                >
                  <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between", gap: 8 }}>
                    <span style={{ fontWeight: 600, fontSize: 14 }}>{look.title}</span>
                    <span className="tag tag-sage mono">{look.matchScore}%</span>
                  </div>
                  <div className="chip-row" style={{ gap: 5 }}>
                    <span className="tag">{look.style}</span>
                    <span className="tag">{look.occasion}</span>
                    <span className="tag mono">{look.itemIds.length} 件</span>
                  </div>
                  {look.colorPalette.length > 0 && (
                    <div style={{ display: "flex", gap: 5, alignItems: "center" }}>
                      {look.colorPalette.slice(0, 6).map((hex) => (
                        <span key={hex} className="swatch" style={{ background: hex }} />
                      ))}
                    </div>
                  )}
                </button>
              );
            })}
          </div>

          {selected && (
            <LookbookCanvas
              plan={selected}
              itemsById={itemsById}
              allItems={items}
              mannequin={mannequinsById[selected.mannequinId] ?? mannequins[0]}
              profile={profile}
              onSwapSlot={(cat, newId) => void handleSwapSlot(selected, cat, newId)}
              onToggleFavorite={(id) => void handleToggleFav(id)}
              onDelete={(id) => void handleDelete(id)}
            />
          )}
        </div>
      )}
    </div>
  );
};
