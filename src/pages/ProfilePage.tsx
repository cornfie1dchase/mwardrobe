import React, { useEffect, useMemo, useRef, useState } from "react";
import {
  fileToDataURL,
  inMyGoRuntime,
  profileApi,
  type BodyProfile,
  type MannequinModel,
} from "../lib/bridge";
import { BODY_SHAPES, GENDER_OPTIONS, SKIN_TONES, STYLE_TAGS } from "../lib/constants";
import { IconCheck, IconTrash, IconUpload } from "../components/Icons";

interface ProfilePageProps {
  profile: BodyProfile;
  mannequins: MannequinModel[];
  onRefresh: () => Promise<void>;
  onNotify: (msg: string) => void;
}

export const ProfilePage: React.FC<ProfilePageProps> = ({
  profile,
  mannequins,
  onRefresh,
  onNotify,
}) => {
  const fileRef = useRef<HTMLInputElement>(null);
  const [draft, setDraft] = useState<BodyProfile>(profile);
  const [saving, setSaving] = useState(false);

  // Pose category filter & per-card preview angle
  const [poseFilter, setPoseFilter] = useState<string>("all");
  const [cardAngles, setCardAngles] = useState<Record<string, string>>({});

  // Custom mannequin upload form
  const [modelName, setModelName] = useState("");
  const [modelKind, setModelKind] = useState<string>("custom_mannequin");
  const [modelDesc, setModelDesc] = useState("");
  const [uploadingModel, setUploadingModel] = useState(false);

  const poseCategories = useMemo(() => {
    const counts: Record<string, number> = { all: mannequins.length };
    for (const m of mannequins) {
      const cat = m.isBuiltin ? (m.poseCategory || "体型人台") : "个人上传";
      counts[cat] = (counts[cat] ?? 0) + 1;
    }
    return counts;
  }, [mannequins]);

  const filteredMannequins = useMemo(() => {
    if (poseFilter === "all") return mannequins;
    return mannequins.filter((m) => {
      const cat = m.isBuiltin ? (m.poseCategory || "体型人台") : "个人上传";
      return cat === poseFilter;
    });
  }, [mannequins, poseFilter]);
  useEffect(() => {
    setDraft(profile);
  }, [profile]);

  const bmi =
    draft.heightCm > 0 && draft.weightKg > 0
      ? (draft.weightKg / Math.pow(draft.heightCm / 100, 2)).toFixed(1)
      : "--";

  const updateNum = (field: keyof BodyProfile, raw: string) => {
    const val = Number(raw);
    setDraft((prev) => ({ ...prev, [field]: Number.isFinite(val) ? val : 0 }));
  };

  const toggleStyle = (style: string) => {
    setDraft((prev) => ({
      ...prev,
      preferredStyles: prev.preferredStyles.includes(style)
        ? prev.preferredStyles.filter((s) => s !== style)
        : [...prev.preferredStyles, style],
    }));
  };

  const handleSaveProfile = async (e: React.FormEvent) => {
    e.preventDefault();
    setSaving(true);
    try {
      await profileApi.saveProfile(draft);
      await onRefresh();
      onNotify("个人体形档案已保存，AI 搭配将结合最新身材比例建议");
    } catch (err) {
      onNotify(err instanceof Error ? err.message : "保存体形档案失败");
    } finally {
      setSaving(false);
    }
  };

  const handleActivateMannequin = async (id: string) => {
    try {
      await profileApi.setActiveMannequin(id);
      await onRefresh();
      onNotify("已切换当前默认白模 / 试穿参考图");
    } catch (err) {
      onNotify(err instanceof Error ? err.message : "切换失败");
    }
  };

  const handleDeleteMannequin = async (m: MannequinModel) => {
    try {
      await profileApi.deleteMannequin(m.id);
      await onRefresh();
      onNotify(`已删除「${m.name}」`);
    } catch (err) {
      onNotify(err instanceof Error ? err.message : "删除失败");
    }
  };

  const handleUploadFile = async (file: File) => {
    setUploadingModel(true);
    try {
      const dataUrl = await fileToDataURL(file);
      const fallbackName =
        modelName.trim() ||
        (modelKind === "personal_photo" ? "我的全身参考照" : "自定义白模") +
          " " +
          new Date().toLocaleDateString("zh-CN");
      await profileApi.uploadMannequinBase64({
        name: fallbackName,
        kind: modelKind,
        bodyShape: draft.bodyShape,
        genderPresentation: draft.genderPresentation,
        description:
          modelDesc.trim() ||
          (modelKind === "personal_photo" ? "个人实拍全身照参考" : "用户自定义导入白模"),
        filename: file.name,
        base64Data: dataUrl,
      });
      setModelName("");
      setModelDesc("");
      await onRefresh();
      onNotify(`已添加并设为当前参考模特：「${fallbackName}」`);
    } catch (err) {
      onNotify(err instanceof Error ? err.message : "上传白模失败");
    } finally {
      setUploadingModel(false);
    }
  };

  const handleNativePickMannequin = async () => {
    setUploadingModel(true);
    try {
      const fallbackName =
        modelName.trim() ||
        (modelKind === "personal_photo" ? "我的全身参考照" : "自定义白模");
      const created = await profileApi.pickMannequinImage(
        fallbackName,
        modelKind,
        draft.bodyShape,
        draft.genderPresentation,
        modelDesc.trim() || "系统相册导入参考图",
      );
      if (created.id) {
        setModelName("");
        setModelDesc("");
        await onRefresh();
        onNotify(`已添加并设为当前参考模特：「${created.name}」`);
      }
    } catch (err) {
      onNotify(err instanceof Error ? err.message : "选择图片失败");
    } finally {
      setUploadingModel(false);
    }
  };

  return (
    <div className="page-container">
      <div className="profile-layout">
        {/* Left: Personal Body Measurements & Preferences */}
        <form className="panel" onSubmit={handleSaveProfile} style={{ display: "flex", flexDirection: "column", gap: 16 }}>
          <div className="panel-header" style={{ marginBottom: 0 }}>
            <div>
              <h2 className="panel-title">个人体形档案</h2>
              <p className="panel-subtitle">AI 造型师将结合你的身高、围度、体型与肤色给出精准比例建议</p>
            </div>
            <span className="tag tag-sage mono">BMI {bmi}</span>
          </div>

          <div className="form-grid-2">
            <div className="field">
              <label className="field-label" htmlFor="prof-nick">
                称呼 / 档案名
              </label>
              <input
                id="prof-nick"
                className="input"
                value={draft.nickname}
                onChange={(e) => setDraft({ ...draft, nickname: e.target.value })}
              />
            </div>

            <div className="field">
              <label className="field-label" htmlFor="prof-gender">
                穿着比例倾向
              </label>
              <select
                id="prof-gender"
                className="select"
                value={draft.genderPresentation}
                onChange={(e) => setDraft({ ...draft, genderPresentation: e.target.value })}
              >
                {GENDER_OPTIONS.map((g) => (
                  <option key={g.id} value={g.id}>
                    {g.label}
                  </option>
                ))}
              </select>
            </div>
          </div>

          <div className="form-grid-3">
            <div className="field">
              <label className="field-label" htmlFor="prof-h">
                身高 (cm)
              </label>
              <input
                id="prof-h"
                type="number"
                className="input mono"
                min={100}
                max={240}
                value={draft.heightCm}
                onChange={(e) => updateNum("heightCm", e.target.value)}
              />
            </div>
            <div className="field">
              <label className="field-label" htmlFor="prof-w">
                体重 (kg)
              </label>
              <input
                id="prof-w"
                type="number"
                step="0.5"
                className="input mono"
                min={25}
                max={220}
                value={draft.weightKg}
                onChange={(e) => updateNum("weightKg", e.target.value)}
              />
            </div>
            <div className="field">
              <label className="field-label" htmlFor="prof-shoe">
                鞋码 (EU)
              </label>
              <input
                id="prof-shoe"
                type="number"
                step="0.5"
                className="input mono"
                min={32}
                max={50}
                value={draft.shoeSizeEU}
                onChange={(e) => updateNum("shoeSizeEU", e.target.value)}
              />
            </div>
          </div>

          <div className="form-grid-3">
            <div className="field">
              <label className="field-label" htmlFor="prof-shoulder">
                肩宽 (cm)
              </label>
              <input
                id="prof-shoulder"
                type="number"
                className="input mono"
                value={draft.shoulderCm}
                onChange={(e) => updateNum("shoulderCm", e.target.value)}
              />
            </div>
            <div className="field">
              <label className="field-label" htmlFor="prof-chest">
                胸围 (cm)
              </label>
              <input
                id="prof-chest"
                type="number"
                className="input mono"
                value={draft.chestCm}
                onChange={(e) => updateNum("chestCm", e.target.value)}
              />
            </div>
            <div className="field">
              <label className="field-label" htmlFor="prof-waist">
                腰围 (cm)
              </label>
              <input
                id="prof-waist"
                type="number"
                className="input mono"
                value={draft.waistCm}
                onChange={(e) => updateNum("waistCm", e.target.value)}
              />
            </div>
            <div className="field">
              <label className="field-label" htmlFor="prof-hip">
                臀围 (cm)
              </label>
              <input
                id="prof-hip"
                type="number"
                className="input mono"
                value={draft.hipCm}
                onChange={(e) => updateNum("hipCm", e.target.value)}
              />
            </div>
            <div className="field">
              <label className="field-label" htmlFor="prof-inseam">
                内腿长 (cm)
              </label>
              <input
                id="prof-inseam"
                type="number"
                className="input mono"
                value={draft.inseamCm}
                onChange={(e) => updateNum("inseamCm", e.target.value)}
              />
            </div>
          </div>

          <div className="field">
            <span className="field-label">体型轮廓</span>
            <div style={{ display: "grid", gridTemplateColumns: "repeat(auto-fill, minmax(150px, 1fr))", gap: 8 }}>
              {BODY_SHAPES.map((shape) => {
                const active = draft.bodyShape === shape.id;
                return (
                  <button
                    key={shape.id}
                    type="button"
                    onClick={() => setDraft({ ...draft, bodyShape: shape.id })}
                    style={{
                      textAlign: "left",
                      padding: "9px 11px",
                      borderRadius: "var(--radius-md)",
                      border: `1.5px solid ${active ? "var(--accent)" : "var(--border)"}`,
                      background: active ? "var(--accent-soft)" : "var(--surface-elevated)",
                    }}
                  >
                    <div style={{ fontWeight: 600, fontSize: 13 }}>{shape.label}</div>
                    <div style={{ fontSize: 11, color: "var(--ink-muted)", marginTop: 2 }}>{shape.desc}</div>
                  </button>
                );
              })}
            </div>
          </div>

          <div className="field">
            <span className="field-label">肤色与冷暖调</span>
            <div className="chip-row">
              {SKIN_TONES.map((tone) => (
                <button
                  key={tone.id}
                  type="button"
                  className={`chip${draft.skinTone === tone.id ? " active" : ""}`}
                  onClick={() => setDraft({ ...draft, skinTone: tone.id })}
                >
                  <span className="swatch" style={{ background: tone.hex }} />
                  {tone.label}
                </button>
              ))}
            </div>
          </div>

          <div className="field">
            <span className="field-label">日常偏好风格</span>
            <div className="chip-row">
              {STYLE_TAGS.map((st) => (
                <button
                  key={st}
                  type="button"
                  className={`chip${draft.preferredStyles.includes(st) ? " active" : ""}`}
                  onClick={() => toggleStyle(st)}
                >
                  {st}
                </button>
              ))}
            </div>
          </div>

          <div className="field">
            <label className="field-label" htmlFor="prof-avoid">
              穿搭避雷与诉求（AI 会重点规避）
            </label>
            <textarea
              id="prof-avoid"
              className="textarea"
              value={draft.avoidNotes}
              onChange={(e) => setDraft({ ...draft, avoidNotes: e.target.value })}
              placeholder="例如：不喜欢过于紧身的裤腿、通勤偏好舒适平底或低跟鞋、希望突出高腰比例"
            />
          </div>

          <div style={{ display: "flex", justifyContent: "flex-end" }}>
            <button type="submit" className="btn btn-primary" disabled={saving}>
              <IconCheck size={15} />
              {saving ? "保存中..." : "保存个人体形档案"}
            </button>
          </div>
        </form>

        {/* Right: White Models & Personal Reference Photos */}
        <div style={{ display: "flex", flexDirection: "column", gap: 16 }}>
          <section className="panel">
            <div className="panel-header">
              <div>
                <h2 className="panel-title">白模姿态库与个人全身参考图</h2>
                <p className="panel-subtitle">
                  内置 12 组 PoseWear 常用穿搭姿态白模（每组含 5 视角，已离线存储本地）+ 5 套体型比例人台，也支持上传你的全身照
                </p>
              </div>
              <span className="tag mono">{mannequins.length} 组</span>
            </div>

            <div className="chip-row" style={{ marginBottom: 14 }} role="tablist" aria-label="白模姿态分类筛选">
              {["all", "站姿", "坐姿", "蹲姿", "半身", "体型人台", "个人上传"]
                .filter((cat) => cat === "all" || (poseCategories[cat] ?? 0) > 0)
                .map((cat) => (
                  <button
                    key={cat}
                    type="button"
                    role="tab"
                    aria-selected={poseFilter === cat}
                    className={`chip chip-accent${poseFilter === cat ? " active" : ""}`}
                    onClick={() => setPoseFilter(cat)}
                  >
                    {cat === "all" ? "全部" : cat}
                    <span className="mono" style={{ opacity: 0.78 }}>
                      {poseCategories[cat] ?? 0}
                    </span>
                  </button>
                ))}
            </div>

            <div className="mannequin-grid">
              {filteredMannequins.map((m) => {
                const isActive = profile.activeMannequinId === m.id;
                const angles = m.angles ?? [];
                const selectedAngleKey = cardAngles[m.id] ?? angles[0]?.key ?? "";
                const selectedAngle = angles.find((a) => a.key === selectedAngleKey) ?? angles[0];
                const previewUrl = selectedAngle?.imageUrl || m.imageUrl;

                return (
                  <div key={m.id} className={`mannequin-card${isActive ? " active" : ""}`}>
                    <div className="mannequin-card-img">
                      <img src={previewUrl} alt={m.name} loading="lazy" />
                      <div style={{ position: "absolute", top: 7, left: 7, right: 7, display: "flex", justifyContent: "space-between", gap: 4 }}>
                        <span className="tag" style={{ background: "rgba(255,255,255,0.92)", color: "#1A1917" }}>
                          {m.poseCode
                            ? `${m.poseCode} · ${m.poseCategory}`
                            : m.isBuiltin
                              ? "体型人台"
                              : m.kind === "personal_photo"
                                ? "全身照"
                                : "自定义白模"}
                        </span>
                      </div>
                      {angles.length > 1 && (
                        <div className="mannequin-card-angles" aria-label={`${m.name}视角切换`}>
                          {angles.map((a) => (
                            <button
                              key={a.key}
                              type="button"
                              className={`mannequin-angle-dot${selectedAngleKey === a.key ? " active" : ""}`}
                              onClick={() =>
                                setCardAngles((prev) => ({ ...prev, [m.id]: a.key }))
                              }
                            >
                              {a.labelZh}
                            </button>
                          ))}
                        </div>
                      )}
                    </div>
                    <div className="mannequin-card-body">
                      <div style={{ fontWeight: 600, fontSize: 13 }}>{m.name}</div>
                      <div style={{ fontSize: 11.5, color: "var(--ink-muted)", flex: 1 }}>
                        {m.promptEn ? (
                          <span className="mono" style={{ fontSize: 10.5 }} title={m.promptEn}>
                            {m.promptEn}
                          </span>
                        ) : (
                          m.description
                        )}
                      </div>
                      <div style={{ display: "flex", gap: 6, marginTop: 6 }}>
                        <button
                          type="button"
                          className={`btn btn-sm${isActive ? " btn-primary" : ""}`}
                          style={{ flex: 1 }}
                          disabled={isActive}
                          onClick={() => void handleActivateMannequin(m.id)}
                        >
                          {isActive ? "当前默认" : "设为默认"}
                        </button>
                        {!m.isBuiltin && (
                          <button
                            type="button"
                            className="btn btn-danger btn-sm"
                            aria-label={`删除 ${m.name}`}
                            onClick={() => void handleDeleteMannequin(m)}
                          >
                            <IconTrash size={13} />
                          </button>
                        )}
                      </div>
                    </div>
                  </div>
                );
              })}
            </div>
            <div style={{ marginTop: 12, fontSize: 11.5, color: "var(--ink-muted)" }}>
              多视角姿态白模参考自 衣姿 PoseWear / AI Pose Gallery，已完整缓存至本地应用目录供离线使用。
            </div>
          </section>

          <section className="panel" style={{ display: "flex", flexDirection: "column", gap: 12 }}>
            <div className="panel-header" style={{ marginBottom: 0 }}>
              <div>
                <h3 className="panel-title">上传自定义白模 / 个人全身照</h3>
                <p className="panel-subtitle">上传后可作为搭配预览主模特，并在 Vision 模式下发给 AI 参考体型</p>
              </div>
            </div>

            <div className="form-grid-2">
              <div className="field">
                <label className="field-label" htmlFor="model-name">
                  参考图名称
                </label>
                <input
                  id="model-name"
                  className="input"
                  value={modelName}
                  onChange={(e) => setModelName(e.target.value)}
                  placeholder="例：秋季正面全身照 / Blender 定制白模"
                />
              </div>
              <div className="field">
                <label className="field-label" htmlFor="model-kind">
                  素材类型
                </label>
                <select
                  id="model-kind"
                  className="select"
                  value={modelKind}
                  onChange={(e) => setModelKind(e.target.value)}
                >
                  <option value="custom_mannequin">自定义白模 / 人台图</option>
                  <option value="personal_photo">个人实拍全身照</option>
                </select>
              </div>
            </div>

            <div className="field">
              <label className="field-label" htmlFor="model-desc">
                备注说明（可选）
              </label>
              <input
                id="model-desc"
                className="input"
                value={modelDesc}
                onChange={(e) => setModelDesc(e.target.value)}
                placeholder="例如：自然站姿正面光，用于试看长风衣与阔腿裤比例"
              />
            </div>

            <input
              ref={fileRef}
              type="file"
              accept="image/png,image/jpeg,image/webp,image/gif"
              style={{ display: "none" }}
              onChange={(e) => {
                const f = e.target.files?.[0];
                if (f) void handleUploadFile(f);
                e.target.value = "";
              }}
            />

            <div style={{ display: "flex", gap: 8, flexWrap: "wrap" }}>
              <button
                type="button"
                className="btn btn-primary"
                disabled={uploadingModel}
                onClick={() => fileRef.current?.click()}
              >
                <IconUpload size={15} />
                {uploadingModel ? "导入中..." : "上传白模 / 全身照图片"}
              </button>
              {inMyGoRuntime() && (
                <button
                  type="button"
                  className="btn"
                  disabled={uploadingModel}
                  onClick={() => void handleNativePickMannequin()}
                >
                  从系统相册选择
                </button>
              )}
            </div>
          </section>
        </div>
      </div>
    </div>
  );
};
