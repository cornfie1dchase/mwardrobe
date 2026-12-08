import React, { useEffect, useMemo, useRef, useState } from "react";
import {
  fileToDataURL,
  importApi,
  inMyGoRuntime,
  wardrobeApi,
  type ImportCandidate,
  type TaobaoWindowState,
} from "../lib/bridge";
import { CATEGORY_MAP, GARMENT_CATEGORIES } from "../lib/constants";
import { IconCheck, IconClose, IconRefresh, IconSparkle, IconUpload } from "./Icons";

type ImportTab = "taobao_window" | "taobao_json" | "product_url" | "batch_images";

interface QuickImportModalProps {
  open: boolean;
  aiReady: boolean;
  cutoutReady: boolean;
  onClose: () => void;
  onImported: (count: number) => Promise<void>;
  onNotify: (msg: string) => void;
}

export const QuickImportModal: React.FC<QuickImportModalProps> = ({
  open,
  aiReady,
  cutoutReady,
  onClose,
  onImported,
  onNotify,
}) => {
  const [tab, setTab] = useState<ImportTab>(() => (inMyGoRuntime() ? "taobao_window" : "taobao_json"));
  const [candidates, setCandidates] = useState<ImportCandidate[]>([]);
  const [apparelOnly, setApparelOnly] = useState(true);
  const [autoCutout, setAutoCutout] = useState(cutoutReady);
  const [busy, setBusy] = useState(false);
  const [busyTagging, setBusyTagging] = useState(false);
  const [error, setError] = useState("");
  const [info, setInfo] = useState("");

  // Tab 1: Embedded Taobao login window
  const [tbState, setTbState] = useState<TaobaoWindowState | null>(null);

  // Tab 2: Bookmarklet / JSON export
  const [bookmarklet, setBookmarklet] = useState("");
  const [ordersJSON, setOrdersJSON] = useState("");

  // Tab 3: Product link / share copy
  const [productLink, setProductLink] = useState("");

  // Tab 4: Batch images
  const multiFileRef = useRef<HTMLInputElement>(null);
  const [dragging, setDragging] = useState(false);

  useEffect(() => {
    if (!open) return;
    setError("");
    setInfo("");
    setAutoCutout(cutoutReady);
    void importApi.getTaobaoWindowState().then(setTbState).catch(() => {});
    void importApi.getTaobaoBookmarklet().then(setBookmarklet).catch(() => {});
  }, [open, cutoutReady]);

  const selectedCount = useMemo(
    () => candidates.filter((c) => c.selected).length,
    [candidates],
  );

  if (!open) return null;

  const mergeCandidates = (incoming: ImportCandidate[]) => {
    setCandidates((prev) => {
      const existingKeys = new Set(prev.map((p) => `${p.orderId}|${p.rawTitle}|${p.imageUrl}|${p.imagePath}`));
      const unique = incoming.filter((n) => !existingKeys.has(`${n.orderId}|${n.rawTitle}|${n.imageUrl}|${n.imagePath}`));
      return [...unique, ...prev];
    });
  };

  const handleOpenTaobao = async () => {
    setError("");
    setInfo("");
    setBusy(true);
    try {
      const st = await importApi.openTaobaoWindow();
      setTbState(st);
      if (st.message) setInfo(st.message);
    } catch (err) {
      setError(err instanceof Error ? err.message : "打开淘宝窗口失败");
    } finally {
      setBusy(false);
    }
  };

  const handleExtractTaobao = async () => {
    setError("");
    setInfo("");
    setBusy(true);
    try {
      const list = await importApi.extractTaobaoWindowOrders(apparelOnly);
      if (!list || list.length === 0) {
        setError("当前页面未提取到服饰订单。请确认已在淘宝窗口中登录并停留在「已买到的宝贝」列表页。");
        return;
      }
      mergeCandidates(list);
      setInfo(`已从淘宝当前页提取 ${list.length} 件单品，可在下方队列勾选、换图或批量入库`);
    } catch (err) {
      setError(err instanceof Error ? err.message : "提取淘宝订单失败");
    } finally {
      setBusy(false);
    }
  };

  const handleCopyBookmarklet = async () => {
    if (!bookmarklet) return;
    try {
      await navigator.clipboard.writeText(bookmarklet);
      onNotify("已复制淘宝/电商订单提取脚本！请在浏览器订单页控制台粘贴运行");
    } catch {
      onNotify("复制失败，请手动全选下方脚本复制");
    }
  };

  const handleParseOrdersJSON = async () => {
    setError("");
    setInfo("");
    setBusy(true);
    try {
      const list = await importApi.parseOrdersJSON(ordersJSON, apparelOnly);
      if (!list || list.length === 0) {
        setError("未匹配到服装/鞋履/配饰记录（可尝试取消勾选「仅保留服饰鞋帽」）");
        return;
      }
      mergeCandidates(list);
      setOrdersJSON("");
      setInfo(`已解析出 ${list.length} 件单品，已加入下方待入库队列`);
    } catch (err) {
      setError(err instanceof Error ? err.message : "解析订单 JSON 失败");
    } finally {
      setBusy(false);
    }
  };

  const handleParseProductURL = async () => {
    setError("");
    setInfo("");
    setBusy(true);
    try {
      const cand = await importApi.parseProductURL(productLink);
      mergeCandidates([cand]);
      setProductLink("");
      setInfo(`已解析「${cand.name}」，提取到 ${cand.candidateImageUrls?.length || (cand.imageUrl ? 1 : 0)} 张候选商品图`);
    } catch (err) {
      setError(err instanceof Error ? err.message : "解析商品链接失败");
    } finally {
      setBusy(false);
    }
  };

  const handleBatchFiles = async (files: FileList | File[]) => {
    const arr = Array.from(files).filter((f) => f.type.startsWith("image/")).slice(0, 30);
    if (arr.length === 0) return;
    setError("");
    setInfo("");
    setBusy(true);
    try {
      const added: ImportCandidate[] = [];
      for (let i = 0; i < arr.length; i++) {
        const f = arr[i]!;
        const dataUrl = await fileToDataURL(f);
        const uploaded = await wardrobeApi.uploadImageBase64(f.name, dataUrl);
        const stem = f.name.replace(/\.[^.]+$/, "").replace(/[_-]+/g, " ").trim() || `导入单品 ${i + 1}`;
        added.push({
          id: `batch-${Date.now()}-${i}`,
          source: "batch_image",
          name: stem,
          rawTitle: f.name,
          category: "top",
          subCategory: "上装",
          imageUrl: uploaded.imageUrl,
          imagePath: uploaded.imagePath,
          colorHex: uploaded.colorHex || "#8C857B",
          colorName: uploaded.colorName || "中性色",
          seasons: ["spring", "autumn"],
          styles: ["极简", "休闲"],
          isApparel: true,
          selected: true,
        });
      }
      mergeCandidates(added);
      setInfo(`已上传 ${added.length} 张本地照片，${aiReady ? "可点击「AI 批量识图打标」自动分类命名" : "请在下方确认分类后入库"}`);
    } catch (err) {
      setError(err instanceof Error ? err.message : "批量上传图片失败");
    } finally {
      setBusy(false);
    }
  };

  const handleBatchAnalyzeAI = async () => {
    if (!aiReady) {
      onNotify("请先在「设置与 AI 模型」中一键接入 Magpie 或其他支持识图的 AI");
      return;
    }
    const targets = candidates.filter((c) => c.selected && c.imagePath);
    if (targets.length === 0) {
      onNotify("目前仅支持对已上传到本地的批量照片执行 AI 识图（电商链接单品已自动按标题分类）");
      return;
    }
    setBusyTagging(true);
    setError("");
    let okCount = 0;
    try {
      for (const target of targets) {
        try {
          const res = await wardrobeApi.analyzeImage(target.imagePath!, target.rawTitle || target.name);
          okCount++;
          setCandidates((prev) =>
            prev.map((c) =>
              c.id === target.id
                ? {
                    ...c,
                    name: res.name || c.name,
                    category: res.category || c.category,
                    subCategory: res.subCategory || c.subCategory,
                    colorName: res.colorName || c.colorName,
                    seasons: res.seasons?.length ? res.seasons : c.seasons,
                    styles: res.styles?.length ? res.styles : c.styles,
                    brand: res.brand || c.brand,
                    fitNote: res.fitNote || c.fitNote,
                  }
                : c,
            ),
          );
        } catch {
          // continue tagging remaining items
        }
      }
      setInfo(`AI 批量识图完成：成功识别并打标 ${okCount} / ${targets.length} 件单品`);
    } finally {
      setBusyTagging(false);
    }
  };

  const handleCommit = async () => {
    if (selectedCount === 0) return;
    setError("");
    setBusy(true);
    try {
      const res = await importApi.commitBatch({
        items: candidates,
        autoCutout: autoCutout && cutoutReady,
      });
      const createdCount = res.created?.length ?? 0;
      const failedCount = res.failed?.length ?? 0;
      if (createdCount > 0) {
        await onImported(createdCount);
      }
      if (failedCount > 0) {
        setError(`部分单品入库失败（${failedCount} 件）：${res.failed!.slice(0, 3).join("；")}`);
        setCandidates((prev) => prev.filter((c) => !c.selected));
      } else {
        setCandidates([]);
        onClose();
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : "批量入库失败");
    } finally {
      setBusy(false);
    }
  };

  const updateCandidate = (id: string, patch: Partial<ImportCandidate>) => {
    setCandidates((prev) => prev.map((c) => (c.id === id ? { ...c, ...patch } : c)));
  };

  const cycleCandidateImage = (c: ImportCandidate) => {
    const imgs = c.candidateImageUrls ?? [];
    if (imgs.length <= 1) return;
    const idx = imgs.indexOf(c.imageUrl);
    const next = imgs[(idx + 1) % imgs.length]!;
    updateCandidate(c.id, { imageUrl: next });
  };

  return (
    <div
      className="modal-backdrop"
      role="dialog"
      aria-modal="true"
      aria-labelledby="quick-import-title"
      onClick={(e) => {
        if (e.target === e.currentTarget) onClose();
      }}
    >
      <div className="modal-card modal-card-wide">
        <div className="modal-header">
          <div>
            <h2 id="quick-import-title">快捷服装导入中心</h2>
            <p style={{ margin: "2px 0 0", fontSize: 12, color: "var(--ink-muted)" }}>
              支持淘宝已买到的宝贝同步、书签脚本导出、商品链接解析与批量照片 AI 自动识图
            </p>
          </div>
          <button type="button" className="btn btn-ghost btn-icon" onClick={onClose} aria-label="关闭">
            <IconClose />
          </button>
        </div>

        <div className="modal-body" style={{ display: "flex", flexDirection: "column", gap: 14 }}>
          {/* Source Selector Tabs */}
          <div className="chip-row" role="tablist" aria-label="导入途径选择">
            <button
              type="button"
              role="tab"
              aria-selected={tab === "taobao_window"}
              className={`chip chip-accent${tab === "taobao_window" ? " active" : ""}`}
              onClick={() => setTab("taobao_window")}
            >
              1. 淘宝登录窗同步
            </button>
            <button
              type="button"
              role="tab"
              aria-selected={tab === "taobao_json"}
              className={`chip chip-accent${tab === "taobao_json" ? " active" : ""}`}
              onClick={() => setTab("taobao_json")}
            >
              2. 浏览器书签 / JSON
            </button>
            <button
              type="button"
              role="tab"
              aria-selected={tab === "product_url"}
              className={`chip chip-accent${tab === "product_url" ? " active" : ""}`}
              onClick={() => setTab("product_url")}
            >
              3. 商品链接 / 淘口令
            </button>
            <button
              type="button"
              role="tab"
              aria-selected={tab === "batch_images"}
              className={`chip chip-accent${tab === "batch_images" ? " active" : ""}`}
              onClick={() => setTab("batch_images")}
            >
              4. 批量拖图 + AI 识图
            </button>
          </div>

          {error && <div className="banner error">{error}</div>}
          {info && <div className="banner info">{info}</div>}

          {/* Tab 1: Embedded Taobao Login Window */}
          {tab === "taobao_window" && (
            <div className="import-source-box">
              <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", gap: 12, flexWrap: "wrap" }}>
                <div>
                  <strong style={{ fontSize: 13.5 }}>内置独立淘宝订单窗口（本地会话，不保存密码）</strong>
                  <p style={{ margin: "4px 0 0", fontSize: 12, color: "var(--ink-muted)" }}>
                    第一步：打开淘宝窗口并扫码登录到「已买到的宝贝」页；第二步：翻到目标页后点击「提取当前页服饰」，自动还原高清 SKU 正面图并按部位分类。
                  </p>
                </div>
                <label style={{ display: "flex", alignItems: "center", gap: 6, fontSize: 12.5 }}>
                  <input
                    type="checkbox"
                    checked={apparelOnly}
                    onChange={(e) => setApparelOnly(e.target.checked)}
                  />
                  仅保留服饰/鞋履/配饰
                </label>
              </div>
              <div style={{ display: "flex", gap: 8, flexWrap: "wrap", marginTop: 10 }}>
                <button
                  type="button"
                  className="btn btn-primary"
                  disabled={busy}
                  onClick={() => void handleOpenTaobao()}
                >
                  {tbState?.open ? "切换到淘宝窗口" : "打开淘宝订单窗口"}
                </button>
                <button
                  type="button"
                  className="btn"
                  disabled={busy || !tbState?.open}
                  onClick={() => void handleExtractTaobao()}
                >
                  <IconRefresh size={14} />
                  {busy ? "正在提取..." : "提取当前页服饰订单"}
                </button>
                {tbState?.open && (
                  <button
                    type="button"
                    className="btn btn-ghost"
                    onClick={() => void importApi.closeTaobaoWindow().then(setTbState)}
                  >
                    关闭淘宝窗口
                  </button>
                )}
              </div>
            </div>
          )}

          {/* Tab 2: Bookmarklet / JSON */}
          {tab === "taobao_json" && (
            <div className="import-source-box" style={{ display: "flex", flexDirection: "column", gap: 10 }}>
              <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", gap: 10, flexWrap: "wrap" }}>
                <div>
                  <strong style={{ fontSize: 13.5 }}>零风控浏览器脚本导出（支持淘宝 / 天猫 / 京东等订单页）</strong>
                  <p style={{ margin: "3px 0 0", fontSize: 12, color: "var(--ink-muted)" }}>
                    在 Chrome / Safari 打开「已买到的宝贝」页 → 按 ⌘⌥J 打开控制台粘贴运行脚本 → 回到此处粘贴生成的 JSON 即可批量解析。
                  </p>
                </div>
                <button type="button" className="btn btn-sm" onClick={() => void handleCopyBookmarklet()}>
                  复制提取脚本
                </button>
              </div>
              <textarea
                className="textarea mono"
                style={{ minHeight: 92, fontSize: 12 }}
                placeholder='在此粘贴脚本导出的 JSON（例如 {"items":[{"title":"炭灰羊毛直筒西裤","sku":"炭灰色 L","imageUrl":"https://..."}]}）'
                value={ordersJSON}
                onChange={(e) => setOrdersJSON(e.target.value)}
              />
              <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", gap: 10 }}>
                <label style={{ display: "flex", alignItems: "center", gap: 6, fontSize: 12.5 }}>
                  <input
                    type="checkbox"
                    checked={apparelOnly}
                    onChange={(e) => setApparelOnly(e.target.checked)}
                  />
                  自动过滤非服饰日用品
                </label>
                <button
                  type="button"
                  className="btn btn-primary btn-sm"
                  disabled={busy || !ordersJSON.trim()}
                  onClick={() => void handleParseOrdersJSON()}
                >
                  {busy ? "解析中..." : "解析订单 JSON"}
                </button>
              </div>
            </div>
          )}

          {/* Tab 3: Product Link / Share Copy */}
          {tab === "product_url" && (
            <div className="import-source-box" style={{ display: "flex", flexDirection: "column", gap: 10 }}>
              <div>
                <strong style={{ fontSize: 13.5 }}>粘贴商品链接、分享文案或单品直链图</strong>
                <p style={{ margin: "3px 0 0", fontSize: 12, color: "var(--ink-muted)" }}>
                  自动抓取商品标题与多张候选主图，如果首图不是纯正面照，可在下方队列中一键切换其他候选图。
                </p>
              </div>
              <div style={{ display: "flex", gap: 8 }}>
                <input
                  className="input"
                  value={productLink}
                  onChange={(e) => setProductLink(e.target.value)}
                  placeholder="粘贴商品链接或整段分享文案（含 https://...）"
                  onKeyDown={(e) => {
                    if (e.key === "Enter") {
                      e.preventDefault();
                      void handleParseProductURL();
                    }
                  }}
                />
                <button
                  type="button"
                  className="btn btn-primary"
                  disabled={busy || !productLink.trim()}
                  onClick={() => void handleParseProductURL()}
                >
                  {busy ? "解析中..." : "解析链接"}
                </button>
              </div>
            </div>
          )}

          {/* Tab 4: Batch Images + AI Vision Tagging */}
          {tab === "batch_images" && (
            <div
              className={`dropzone${dragging ? " dragging" : ""}`}
              style={{ minHeight: 136, padding: 18 }}
              onDragOver={(e) => {
                e.preventDefault();
                setDragging(true);
              }}
              onDragLeave={() => setDragging(false)}
              onDrop={(e) => {
                e.preventDefault();
                setDragging(false);
                if (e.dataTransfer.files?.length) {
                  void handleBatchFiles(e.dataTransfer.files);
                }
              }}
            >
              <IconUpload size={22} />
              <div style={{ fontSize: 13.5, fontWeight: 500 }}>
                {busy ? "正在批量导入照片..." : "一次拖拽最多 30 张服装/鞋履照片到这里"}
              </div>
              <div style={{ fontSize: 12, color: "var(--ink-muted)" }}>
                导入后可使用「AI 批量识图打标」自动识别名称、部位分类、季节与风格
              </div>
              <input
                ref={multiFileRef}
                type="file"
                multiple
                accept="image/png,image/jpeg,image/webp,image/gif"
                style={{ display: "none" }}
                onChange={(e) => {
                  if (e.target.files?.length) {
                    void handleBatchFiles(e.target.files);
                  }
                  e.target.value = "";
                }}
              />
              <button
                type="button"
                className="btn btn-sm"
                style={{ marginTop: 6 }}
                disabled={busy}
                onClick={() => multiFileRef.current?.click()}
              >
                选择多张本地图片
              </button>
            </div>
          )}

          {/* Unified Review Queue */}
          {candidates.length > 0 && (
            <div style={{ display: "flex", flexDirection: "column", gap: 10 }}>
              <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", flexWrap: "wrap", gap: 8 }}>
                <div style={{ fontSize: 13, fontWeight: 600 }}>
                  待入库审核队列（已选 {selectedCount} / {candidates.length} 件）
                </div>
                <div style={{ display: "flex", alignItems: "center", gap: 8, flexWrap: "wrap" }}>
                  {candidates.some((c) => c.imagePath) && (
                    <button
                      type="button"
                      className="btn btn-sm"
                      disabled={busyTagging || !aiReady}
                      title={aiReady ? "对已选本地照片并行调用多模态 AI 自动分类命名" : "请先在设置页接入 AI"}
                      onClick={() => void handleBatchAnalyzeAI()}
                    >
                      <IconSparkle size={13} />
                      {busyTagging ? "AI 识别中..." : "AI 批量识图打标"}
                    </button>
                  )}
                  <button
                    type="button"
                    className="btn btn-ghost btn-sm"
                    onClick={() => setCandidates([])}
                  >
                    清空队列
                  </button>
                </div>
              </div>

              <div className="import-queue-list">
                {candidates.map((c) => (
                  <div key={c.id} className={`import-queue-item${c.selected ? " selected" : ""}`}>
                    <input
                      type="checkbox"
                      checked={c.selected}
                      onChange={(e) => updateCandidate(c.id, { selected: e.target.checked })}
                      aria-label={`选择 ${c.name}`}
                    />
                    <div
                      className="import-queue-thumb"
                      onClick={() => cycleCandidateImage(c)}
                      title={
                        (c.candidateImageUrls?.length ?? 0) > 1
                          ? `点击切换正面候选图（共 ${c.candidateImageUrls!.length} 张）`
                          : "单品预览图"
                      }
                    >
                      {c.imageUrl ? (
                        <img src={c.imageUrl} alt={c.name} referrerPolicy="no-referrer" />
                      ) : (
                        <span style={{ fontSize: 11, color: "var(--ink-muted)" }}>无图</span>
                      )}
                      {(c.candidateImageUrls?.length ?? 0) > 1 && (
                        <span className="import-thumb-badge">换图</span>
                      )}
                    </div>

                    <div className="import-queue-fields">
                      <div style={{ display: "flex", gap: 6, alignItems: "center" }}>
                        <input
                          className="input"
                          style={{ height: 30, fontSize: 12.5, flex: 1 }}
                          value={c.name}
                          onChange={(e) => updateCandidate(c.id, { name: e.target.value })}
                        />
                        <select
                          className="select"
                          style={{ width: 108, height: 30, fontSize: 12 }}
                          value={c.category}
                          onChange={(e) => {
                            const nextCat = e.target.value;
                            updateCandidate(c.id, {
                              category: nextCat,
                              subCategory: CATEGORY_MAP[nextCat]?.subCategories[0] ?? c.subCategory,
                            });
                          }}
                        >
                          {GARMENT_CATEGORIES.map((cat) => (
                            <option key={cat.id} value={cat.id}>
                              {cat.shortLabel}
                            </option>
                          ))}
                        </select>
                      </div>
                      <div style={{ display: "flex", gap: 6, alignItems: "center", fontSize: 11.5, color: "var(--ink-muted)", flexWrap: "wrap" }}>
                        <span className="swatch" style={{ background: c.colorHex || "#8C857B" }} />
                        <span>{c.colorName || "中性色"}</span>
                        {c.subCategory && <span>· {c.subCategory}</span>}
                        {c.size && <span className="mono">· {c.size}</span>}
                        {c.brand && <span>· {c.brand}</span>}
                        {c.orderDate && <span className="mono">· {c.orderDate}</span>}
                      </div>
                    </div>
                  </div>
                ))}
              </div>
            </div>
          )}
        </div>

        <div className="modal-footer" style={{ justifyContent: "space-between", flexWrap: "wrap" }}>
          <label
            style={{
              display: "flex",
              alignItems: "center",
              gap: 6,
              fontSize: 12.5,
              color: cutoutReady ? "var(--ink-secondary)" : "var(--ink-muted)",
            }}
          >
            <input
              type="checkbox"
              checked={autoCutout && cutoutReady}
              disabled={!cutoutReady}
              onChange={(e) => setAutoCutout(e.target.checked)}
            />
            入库时自动执行 macOS 离线抠图（生成干净透明底正面照）
            {!cutoutReady && "（需 macOS 14+ 桌面版）"}
          </label>
          <div style={{ display: "flex", gap: 8 }}>
            <button type="button" className="btn" onClick={onClose}>
              取消
            </button>
            <button
              type="button"
              className="btn btn-primary"
              disabled={busy || selectedCount === 0}
              onClick={() => void handleCommit()}
            >
              <IconCheck size={15} />
              {busy ? "正在下载并入库..." : `批量入库 (${selectedCount})`}
            </button>
          </div>
        </div>
      </div>
    </div>
  );
};
