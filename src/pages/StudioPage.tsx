import React, { useEffect, useMemo, useRef, useState } from "react";
import {
  outfitApi,
  type BodyProfile,
  type GarmentItem,
  type MannequinModel,
  type OutfitGenerateResult,
  type OutfitPlan,
} from "../lib/bridge";
import { OCCASIONS, STYLE_TAGS, TEMPERATURE_OPTIONS } from "../lib/constants";
import { IconPin, IconSparkle } from "../components/Icons";
import { LookbookCanvas } from "../components/LookbookCanvas";

interface StudioPageProps {
  items: GarmentItem[];
  profile: BodyProfile;
  mannequins: MannequinModel[];
  aiReady: boolean;
  initialLockedIds: string[];
  onClearInitialLocks: () => void;
  onSavedOutfit: () => Promise<void>;
  onGoWardrobe: () => void;
  onGoSettings: () => void;
  onNotify: (msg: string) => void;
}

export const StudioPage: React.FC<StudioPageProps> = ({
  items,
  profile,
  mannequins,
  aiReady,
  initialLockedIds,
  onClearInitialLocks,
  onSavedOutfit,
  onGoWardrobe,
  onGoSettings,
  onNotify,
}) => {
  const [style, setStyle] = useState<string>(profile.preferredStyles[0] ?? "极简");
  const [occasion, setOccasion] = useState<string>("日常通勤");
  const [temperatureRange, setTemperatureRange] = useState<string>("mild");
  const [mannequinId, setMannequinId] = useState<string>(profile.activeMannequinId || mannequins[0]?.id || "");
  const [mannequinAngle, setMannequinAngle] = useState<string>("front");
  const [lockedIds, setLockedIds] = useState<string[]>(initialLockedIds);
  const [customPrompt, setCustomPrompt] = useState("");
  const [count, setCount] = useState(3);
  const [forceLocal, setForceLocal] = useState(false);
  const stageRef = useRef<HTMLElement>(null);

  const [generating, setGenerating] = useState(false);
  const [saving, setSaving] = useState(false);
  const [result, setResult] = useState<OutfitGenerateResult | null>(null);
  const [activeIdx, setActiveIdx] = useState(0);
  const [error, setError] = useState("");

  useEffect(() => {
    if (initialLockedIds.length > 0) {
      setLockedIds(initialLockedIds);
      onClearInitialLocks();
    }
  }, [initialLockedIds, onClearInitialLocks]);

  useEffect(() => {
    if (!mannequinId && (profile.activeMannequinId || mannequins[0]?.id)) {
      setMannequinId(profile.activeMannequinId || mannequins[0]?.id || "");
    }
  }, [mannequinId, profile.activeMannequinId, mannequins]);

  const itemsById = useMemo(
    () => Object.fromEntries(items.map((it) => [it.id, it])),
    [items],
  );

  const activeMannequin = useMemo(
    () => mannequins.find((m) => m.id === mannequinId) ?? mannequins[0],
    [mannequins, mannequinId],
  );

  const toggleLock = (id: string) => {
    setLockedIds((prev) =>
      prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id],
    );
  };

  const handleGenerate = async () => {
    setError("");
    setGenerating(true);
    try {
      const res = await outfitApi.generateOutfits({
        style,
        occasion,
        temperatureRange,
        customPrompt: customPrompt.trim() || undefined,
        lockedItemIds: lockedIds,
        mannequinId: activeMannequin?.id,
        mannequinAngle,
        count,
        forceLocal,
        allowFallback: true,
      });
      setResult(res);
      setActiveIdx(0);
      onNotify(`已生成 ${res.outfits.length} 套「${style}」穿搭方案`);
      if (window.innerWidth <= 1080) {
        window.setTimeout(() => {
          stageRef.current?.scrollIntoView({ behavior: "smooth", block: "start" });
        }, 80);
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : "生成搭配失败");
    } finally {
      setGenerating(false);
    }
  };

  const handleSwapSlot = (category: string, newItemId: string) => {
    if (!result) return;
    const updatedOutfits = result.outfits.map((plan, idx) => {
      if (idx !== activeIdx) return plan;
      const prevId = plan.slots[category];
      const nextSlots = { ...plan.slots, [category]: newItemId };
      const nextIds = plan.itemIds.filter((id) => id !== prevId);
      if (!nextIds.includes(newItemId)) nextIds.push(newItemId);

      const palette: string[] = [];
      for (const id of nextIds) {
        const hex = itemsById[id]?.colorHex;
        if (hex && !palette.includes(hex)) palette.push(hex);
      }
      return {
        ...plan,
        itemIds: nextIds,
        slots: nextSlots,
        colorPalette: palette,
        saved: false,
      };
    });
    setResult({ ...result, outfits: updatedOutfits });
    onNotify("已替换该部位单品并更新色卡");
  };

  const handleSaveLook = async (plan: OutfitPlan) => {
    setSaving(true);
    try {
      const saved = await outfitApi.saveOutfit({
        ...plan,
        mannequinId: activeMannequin?.id ?? plan.mannequinId,
        mannequinAngle,
      });
      if (result) {
        setResult({
          ...result,
          outfits: result.outfits.map((o, idx) => (idx === activeIdx ? saved : o)),
        });
      }
      await onSavedOutfit();
      onNotify(`已保存「${saved.title}」到搭配方案库`);
    } catch (err) {
      onNotify(err instanceof Error ? err.message : "保存搭配失败");
    } finally {
      setSaving(false);
    }
  };

  const activePlan = result?.outfits[activeIdx];

  return (
    <div className="page-container">
      <div className="studio-layout">
        {/* Left column: Styling brief controls */}
        <aside className="panel studio-controls">
          <div>
            <h2 className="panel-title">搭配 brief 设定</h2>
            <p className="panel-subtitle">
              基于你的个人体形（{Math.round(profile.heightCm)}cm）与衣橱现有 {items.length} 件单品生成
            </p>
          </div>

          <div className="field">
            <span className="field-label">目标穿搭风格</span>
            <div className="chip-row">
              {STYLE_TAGS.map((st) => (
                <button
                  key={st}
                  type="button"
                  className={`chip chip-accent${style === st ? " active" : ""}`}
                  onClick={() => setStyle(st)}
                >
                  {st}
                </button>
              ))}
            </div>
          </div>

          <div className="field">
            <label className="field-label" htmlFor="studio-occasion">
              出行场景
            </label>
            <select
              id="studio-occasion"
              className="select"
              value={occasion}
              onChange={(e) => setOccasion(e.target.value)}
            >
              {OCCASIONS.map((occ) => (
                <option key={occ} value={occ}>
                  {occ}
                </option>
              ))}
            </select>
          </div>

          <div className="field">
            <span className="field-label">天气与温度层次</span>
            <div style={{ display: "grid", gridTemplateColumns: "1fr 1fr", gap: 8 }}>
              {TEMPERATURE_OPTIONS.map((t) => {
                const active = temperatureRange === t.id;
                return (
                  <button
                    key={t.id}
                    type="button"
                    onClick={() => setTemperatureRange(t.id)}
                    style={{
                      padding: "8px 10px",
                      borderRadius: "var(--radius-md)",
                      border: `1.5px solid ${active ? "var(--accent)" : "var(--border)"}`,
                      background: active ? "var(--accent-soft)" : "var(--surface-elevated)",
                      textAlign: "left",
                    }}
                  >
                    <div style={{ fontWeight: 600, fontSize: 13 }}>{t.label}</div>
                    <div className="mono" style={{ fontSize: 11, color: "var(--ink-muted)" }}>
                      {t.range}
                    </div>
                  </button>
                );
              })}
            </div>
          </div>

          <div className="field">
            <div className="field-label">
              <span>白模姿态与视角</span>
              {activeMannequin?.poseCode && (
                <span className="mono" style={{ fontSize: 11 }}>
                  {activeMannequin.poseCode} · {activeMannequin.poseCategory}
                </span>
              )}
            </div>
            <div className="pose-strip" role="listbox" aria-label="选择白模姿态">
              {mannequins.map((m) => {
                const selected = m.id === activeMannequin?.id;
                return (
                  <button
                    key={m.id}
                    type="button"
                    role="option"
                    aria-selected={selected}
                    className={`pose-thumb-btn${selected ? " active" : ""}`}
                    onClick={() => {
                      setMannequinId(m.id);
                      setMannequinAngle(m.angles?.[0]?.key ?? "front");
                    }}
                    title={m.name}
                  >
                    <img src={m.imageUrl} alt={m.name} loading="lazy" />
                    <span>{m.poseCode ? m.name.replace(/^站姿·/, "") : m.name}</span>
                  </button>
                );
              })}
            </div>
            {(activeMannequin?.angles?.length ?? 0) > 1 && (
              <div className="chip-row" style={{ gap: 5, marginTop: 4 }}>
                {activeMannequin!.angles!.map((a) => (
                  <button
                    key={a.key}
                    type="button"
                    className={`angle-pill${mannequinAngle === a.key ? " active" : ""}`}
                    onClick={() => setMannequinAngle(a.key)}
                  >
                    {a.labelZh}
                  </button>
                ))}
              </div>
            )}
          </div>

          <div className="field">
            <div className="field-label">
              <span>锁定必穿单品（可选，已选 {lockedIds.length} 件）</span>
              {lockedIds.length > 0 && (
                <button
                  type="button"
                  className="btn btn-ghost btn-sm"
                  style={{ height: 22, padding: "0 6px" }}
                  onClick={() => setLockedIds([])}
                >
                  清除
                </button>
              )}
            </div>
            {items.length > 0 ? (
              <div className="lock-strip">
                {items.map((it) => {
                  const locked = lockedIds.includes(it.id);
                  return (
                    <button
                      key={it.id}
                      type="button"
                      className={`lock-item${locked ? " locked" : ""}`}
                      onClick={() => toggleLock(it.id)}
                    >
                      <img src={it.imageUrl} alt={it.name} />
                      <span>{it.name}</span>
                      {locked && <IconPin size={12} />}
                    </button>
                  );
                })}
              </div>
            ) : (
              <div style={{ fontSize: 12, color: "var(--ink-muted)" }}>先到衣橱上传单品后即可锁定</div>
            )}
          </div>

          <div className="field">
            <label className="field-label" htmlFor="studio-prompt">
              额外灵感要求（可选）
            </label>
            <textarea
              id="studio-prompt"
              className="textarea"
              style={{ minHeight: 62 }}
              value={customPrompt}
              onChange={(e) => setCustomPrompt(e.target.value)}
              placeholder="例如：想要柔和大地色系，适合下午见客户，走路舒适"
            />
          </div>

          <div className="form-grid-2">
            <div className="field">
              <label className="field-label" htmlFor="studio-count">
                生成方案数
              </label>
              <select
                id="studio-count"
                className="select"
                value={count}
                onChange={(e) => setCount(Number(e.target.value))}
              >
                <option value={1}>1 套精选</option>
                <option value={2}>2 套对比</option>
                <option value={3}>3 套多风格</option>
              </select>
            </div>
            <div className="field">
              <label className="field-label" htmlFor="studio-engine">
                搭配引擎
              </label>
              <select
                id="studio-engine"
                className="select"
                value={forceLocal ? "local" : "auto"}
                onChange={(e) => setForceLocal(e.target.value === "local")}
              >
                <option value="auto">{aiReady ? "AI 大模型优先" : "自动（本地引擎）"}</option>
                <option value="local">仅本地智能引擎</option>
              </select>
            </div>
          </div>

          <button
            type="button"
            className="btn btn-primary"
            style={{ width: "100%", height: 42, fontSize: 14 }}
            disabled={generating || items.length === 0}
            onClick={() => void handleGenerate()}
          >
            <IconSparkle size={16} />
            {generating ? "正在结合体形与衣橱生成搭配..." : "生成 AI 风格搭配"}
          </button>

          {!aiReady && (
            <div style={{ fontSize: 12, color: "var(--ink-muted)", display: "flex", justifyContent: "space-between", alignItems: "center", gap: 8 }}>
              <span>当前使用零门槛本地智能搭配引擎</span>
              <button type="button" className="btn btn-ghost btn-sm" onClick={onGoSettings}>
                配置大模型 API
              </button>
            </div>
          )}
        </aside>

        {/* Right stage: Generated outfits & interactive mannequin board */}
        <section ref={stageRef} className="studio-stage">
          {error && <div className="banner error">{error}</div>}
          {result?.fallbackReason && <div className="banner info">{result.fallbackReason}</div>}

          {items.length === 0 ? (
            <div className="empty-state">
              <h3>先为衣橱添加衣服和鞋履</h3>
              <p>衣橱里还没有单品照片。前往衣橱上传你的单品，或一键导入 12 件演示单品后，即可立即体验 AI 多风格搭配。</p>
              <button type="button" className="btn btn-primary" onClick={onGoWardrobe}>
                前往我的衣橱
              </button>
            </div>
          ) : !result || !activePlan ? (
            <div className="empty-state" style={{ padding: "56px 28px" }}>
              <h3>准备就绪，开始今日造型实验</h3>
              <p>
                在左侧选择目标风格、场合、温度或锁定某件必穿单品，点击「生成 AI 风格搭配」即可在「{activeMannequin?.name ?? "默认白模"}」上生成多套完整全身搭配与身材修饰建议。
              </p>
              <button
                type="button"
                className="btn btn-primary"
                disabled={generating}
                onClick={() => void handleGenerate()}
              >
                <IconSparkle size={15} />
                立即生成 3 套「{style}」搭配
              </button>
            </div>
          ) : (
            <>
              <div className="look-tabs">
                <div className="chip-row" role="tablist" aria-label="生成的搭配方案">
                  {result.outfits.map((look, idx) => (
                    <button
                      key={look.id}
                      type="button"
                      role="tab"
                      aria-selected={idx === activeIdx}
                      className={`chip chip-accent${idx === activeIdx ? " active" : ""}`}
                      onClick={() => setActiveIdx(idx)}
                    >
                      方案 {idx + 1} · {look.title}
                      <span className="mono" style={{ opacity: 0.8 }}>
                        {look.matchScore}%
                      </span>
                    </button>
                  ))}
                </div>
              </div>

              <LookbookCanvas
                plan={activePlan}
                itemsById={itemsById}
                allItems={items}
                mannequin={activeMannequin}
                mannequinAngle={mannequinAngle}
                onChangeAngle={setMannequinAngle}
                profile={profile}
                onSwapSlot={handleSwapSlot}
                onSave={(p) => void handleSaveLook(p)}
                saving={saving}
              />
            </>
          )}
        </section>
      </div>
    </div>
  );
};
