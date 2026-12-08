import React, { useCallback, useEffect, useState } from "react";
import {
  settingsApi,
  type AIConfig,
  type AIModelOption,
  type AppStatus,
  type ConnectionTestResult,
  type DiscoveredAIProvider,
} from "../lib/bridge";
import { AI_PROVIDER_PRESETS } from "../lib/constants";
import { IconCheck, IconRefresh, IconSparkle } from "../components/Icons";

interface SettingsPageProps {
  aiConfig: AIConfig;
  status: AppStatus | null;
  theme: "system" | "light" | "dark";
  onChangeTheme: (t: "system" | "light" | "dark") => void;
  onRefresh: () => Promise<void>;
  onNotify: (msg: string) => void;
}

export const SettingsPage: React.FC<SettingsPageProps> = ({
  aiConfig,
  status,
  theme,
  onChangeTheme,
  onRefresh,
  onNotify,
}) => {
  const [enabled, setEnabled] = useState(aiConfig.enabled);
  const [providerName, setProviderName] = useState(aiConfig.providerName);
  const [endpoint, setEndpoint] = useState(aiConfig.endpoint);
  const [model, setModel] = useState(aiConfig.model);
  const [useVision, setUseVision] = useState(aiConfig.useVision);
  const [temperature, setTemperature] = useState(aiConfig.temperature || 0.7);
  const [apiKey, setApiKey] = useState("");
  const [clearKey, setClearKey] = useState(false);

  const [saving, setSaving] = useState(false);
  const [testing, setTesting] = useState(false);
  const [testResult, setTestResult] = useState<ConnectionTestResult | null>(null);

  // Quick discovery & model selector state
  const [discovering, setDiscovering] = useState(false);
  const [discovered, setDiscovered] = useState<DiscoveredAIProvider[]>([]);
  const [modelOptions, setModelOptions] = useState<AIModelOption[]>([]);
  const [fetchingModels, setFetchingModels] = useState(false);
  const [smartPasteOpen, setSmartPasteOpen] = useState(false);
  const [smartPasteText, setSmartPasteText] = useState("");

  useEffect(() => {
    setEnabled(aiConfig.enabled);
    setProviderName(aiConfig.providerName);
    setEndpoint(aiConfig.endpoint);
    setModel(aiConfig.model);
    setUseVision(aiConfig.useVision);
    setTemperature(aiConfig.temperature || 0.7);
    setApiKey("");
    setClearKey(false);
  }, [aiConfig]);

  const runDiscovery = useCallback(async (silent = true) => {
    setDiscovering(true);
    try {
      const list = await settingsApi.discoverLocalAI();
      setDiscovered(list ?? []);
      if (!silent) {
        onNotify(list && list.length > 0 ? `扫描完成，发现 ${list.length} 个本机可用 AI 来源` : "未检测到运行中的 Magpie / Ollama / LM Studio 或环境变量");
      }
    } catch (err) {
      if (!silent) {
        onNotify(err instanceof Error ? err.message : "扫描本机 AI 失败");
      }
    } finally {
      setDiscovering(false);
    }
  }, [onNotify]);

  useEffect(() => {
    void runDiscovery(true);
  }, [runDiscovery]);

  const applyPreset = (p: (typeof AI_PROVIDER_PRESETS)[number]) => {
    setEnabled(true);
    setProviderName(p.name);
    setEndpoint(p.endpoint);
    setModel(p.model);
    setUseVision(p.useVision);
    setTestResult(null);
  };

  const applyDiscovered = async (p: DiscoveredAIProvider) => {
    setTestResult(null);
    if (p.kind === "env" && p.envVar) {
      setSaving(true);
      try {
        await settingsApi.applyEnvProvider(
          p.envVar,
          p.name,
          p.endpoint,
          p.recommendedModel || "gpt-4o-mini",
          p.useVision,
        );
        await onRefresh();
        onNotify(`已从环境变量 ${p.envVar} 一键导入并保存至系统钥匙串`);
      } catch (err) {
        onNotify(err instanceof Error ? err.message : "导入环境变量失败");
      } finally {
        setSaving(false);
      }
      return;
    }

    const chosenModel = p.recommendedModel || p.models?.[0]?.id || model;
    setEnabled(true);
    setProviderName(p.name);
    setEndpoint(p.endpoint);
    setModel(chosenModel);
    setUseVision(p.useVision);
    setApiKey("");
    setClearKey(false);
    if (p.models && p.models.length > 0) {
      setModelOptions(p.models);
    }

    setSaving(true);
    try {
      await settingsApi.saveAIConfig({
        enabled: true,
        providerName: p.name,
        endpoint: p.endpoint,
        model: chosenModel,
        useVision: p.useVision,
        temperature,
      });
      await onRefresh();
      onNotify(`已一键接入 ${p.name}（${chosenModel}），可直接开始 AI 搭配与识图`);
    } catch (err) {
      onNotify(err instanceof Error ? err.message : "保存快捷配置失败");
    } finally {
      setSaving(false);
    }
  };

  const handleFetchModels = async () => {
    if (!endpoint.trim()) {
      onNotify("请先填写 API Base Endpoint");
      return;
    }
    setFetchingModels(true);
    try {
      const list = await settingsApi.fetchAIModels(endpoint.trim(), apiKey.trim());
      setModelOptions(list ?? []);
      if (list && list.length > 0) {
        onNotify(`已拉取 ${list.length} 个可用模型`);
      } else {
        onNotify("该端点返回了空的模型列表");
      }
    } catch (err) {
      onNotify(err instanceof Error ? err.message : "拉取模型列表失败");
    } finally {
      setFetchingModels(false);
    }
  };

  const handleSmartPasteApply = () => {
    const text = smartPasteText.trim();
    if (!text) return;

    const urlMatch = text.match(/https?:\/\/[^\s"'`<>]+/i);
    const keyMatch =
      text.match(/(?:API_KEY|OPENAI_API_KEY|DASHSCOPE_API_KEY|DEEPSEEK_API_KEY|TOKEN)\s*[:=]\s*["']?([^\s"'`]+)["']?/i) ||
      text.match(/\b(sk-[A-Za-z0-9._-]{12,})\b/);
    const modelMatch = text.match(/(?:MODEL|OPENAI_MODEL|AI_MODEL)\s*[:=]\s*["']?([^\s"'`]+)["']?/i);

    let applied = 0;
    if (urlMatch?.[0]) {
      setEndpoint(urlMatch[0].replace(/\/chat\/completions\/?$/i, ""));
      applied++;
    }
    if (keyMatch?.[1]) {
      setApiKey(keyMatch[1]);
      setClearKey(false);
      applied++;
    }
    if (modelMatch?.[1]) {
      setModel(modelMatch[1]);
      applied++;
    }

    if (applied === 0) {
      onNotify("未识别到有效的 Endpoint / API Key / Model 字段");
      return;
    }
    setEnabled(true);
    setSmartPasteOpen(false);
    setSmartPasteText("");
    onNotify(`已自动解析填充 ${applied} 项配置，请点击「保存 AI 配置」生效`);
  };

  const handleSave = async (e: React.FormEvent) => {
    e.preventDefault();
    setSaving(true);
    try {
      await settingsApi.saveAIConfig({
        enabled,
        providerName,
        endpoint,
        model,
        useVision,
        temperature,
        apiKey: apiKey.trim() || undefined,
        clearApiKey: clearKey,
      });
      await onRefresh();
      setApiKey("");
      setClearKey(false);
      onNotify("AI 引擎设置已保存（API Key 已加密存储于凭据库）");
    } catch (err) {
      onNotify(err instanceof Error ? err.message : "保存设置失败");
    } finally {
      setSaving(false);
    }
  };

  const handleTest = async () => {
    setTesting(true);
    setTestResult(null);
    try {
      const res = await settingsApi.testAIConnection({
        enabled: true,
        providerName,
        endpoint,
        model,
        useVision,
        temperature,
        apiKey: apiKey.trim() || undefined,
        clearApiKey: clearKey,
      });
      setTestResult(res);
    } catch (err) {
      setTestResult({
        ok: false,
        latencyMs: 0,
        message: err instanceof Error ? err.message : "测试失败",
      });
    } finally {
      setTesting(false);
    }
  };

  const handleExport = async () => {
    try {
      const raw = await settingsApi.exportBackupJSON();
      const blob = new Blob([raw], { type: "application/json" });
      const url = URL.createObjectURL(blob);
      const a = document.createElement("a");
      a.href = url;
      a.download = `mwardrobe-backup-${new Date().toISOString().slice(0, 10)}.json`;
      a.click();
      URL.revokeObjectURL(url);
      onNotify("已导出衣橱与搭配数据 JSON 备份（不含 API 密钥）");
    } catch (err) {
      onNotify(err instanceof Error ? err.message : "导出失败");
    }
  };

  return (
    <div className="page-container">
      {/* Local AI Discovery Banner Panel */}
      <section className="panel" style={{ display: "flex", flexDirection: "column", gap: 12 }}>
        <div className="panel-header" style={{ marginBottom: 0 }}>
          <div>
            <h2 className="panel-title">本机 AI 快捷接入（Magpie / Ollama / 环境变量）</h2>
            <p className="panel-subtitle">
              自动探测本机运行中的 Magpie 网关、Ollama、LM Studio 及系统环境变量，零配置一键启用
            </p>
          </div>
          <div style={{ display: "flex", gap: 8 }}>
            <button
              type="button"
              className="btn btn-sm"
              onClick={() => setSmartPasteOpen((v) => !v)}
            >
              智能粘贴 .env
            </button>
            <button
              type="button"
              className="btn btn-sm"
              disabled={discovering}
              onClick={() => void runDiscovery(false)}
            >
              <IconRefresh size={13} />
              {discovering ? "扫描中..." : "重新扫描"}
            </button>
          </div>
        </div>

        {smartPasteOpen && (
          <div style={{ display: "flex", flexDirection: "column", gap: 8, padding: 12, borderRadius: "var(--radius-md)", background: "var(--surface-subtle)", border: "1px solid var(--border)" }}>
            <textarea
              className="textarea mono"
              style={{ minHeight: 74, fontSize: 12 }}
              placeholder={"直接粘贴包含 Endpoint / API Key / Model 的配置片段，例如：\nOPENAI_BASE_URL=https://api.openai.com/v1\nOPENAI_API_KEY=sk-...\nMODEL=gpt-4o-mini"}
              value={smartPasteText}
              onChange={(e) => setSmartPasteText(e.target.value)}
            />
            <div style={{ display: "flex", justifyContent: "flex-end", gap: 8 }}>
              <button type="button" className="btn btn-sm" onClick={() => setSmartPasteOpen(false)}>
                取消
              </button>
              <button type="button" className="btn btn-primary btn-sm" onClick={handleSmartPasteApply}>
                识别并填充表单
              </button>
            </div>
          </div>
        )}

        {discovered.length === 0 ? (
          <div style={{ fontSize: 12.5, color: "var(--ink-muted)", padding: "6px 2px" }}>
            {discovering
              ? "正在探测本机 Magpie / Ollama / LM Studio 与环境变量..."
              : "暂未检测到运行中的本机 AI 网关。若已安装 Magpie 或 Ollama，启动后点「重新扫描」即可一键接入。"}
          </div>
        ) : (
          <div className="discovery-grid">
            {discovered.map((p) => {
              const isCurrent = enabled && endpoint.replace(/\/$/, "") === p.endpoint.replace(/\/$/, "");
              return (
                <div key={p.id} className={`discovery-card${isCurrent ? " active" : ""}`}>
                  <div style={{ display: "flex", justifyContent: "space-between", alignItems: "flex-start", gap: 8 }}>
                    <div>
                      <div style={{ display: "flex", alignItems: "center", gap: 6, flexWrap: "wrap" }}>
                        <strong style={{ fontSize: 13.5 }}>{p.name}</strong>
                        {p.kind === "magpie" && <span className="tag tag-sage">推荐 · 免 Key</span>}
                        {p.useVision && <span className="tag">支持识图</span>}
                        {isCurrent && <span className="tag tag-amber">当前使用</span>}
                      </div>
                      <p style={{ margin: "4px 0 0", fontSize: 12, color: "var(--ink-muted)" }}>
                        {p.description}
                      </p>
                      <div className="mono" style={{ marginTop: 6, fontSize: 11, color: "var(--ink-secondary)" }}>
                        {p.endpoint}
                        {p.recommendedModel ? ` · ${p.recommendedModel}` : ""}
                        {p.keyMasked ? ` · ${p.keyMasked}` : ""}
                      </div>
                    </div>
                    <button
                      type="button"
                      className={isCurrent ? "btn btn-sm" : "btn btn-primary btn-sm"}
                      disabled={saving}
                      onClick={() => void applyDiscovered(p)}
                      style={{ flexShrink: 0 }}
                    >
                      <IconSparkle size={13} />
                      {isCurrent ? "重新应用" : "一键接入"}
                    </button>
                  </div>
                </div>
              );
            })}
          </div>
        )}
      </section>

      <div className="profile-layout">
        <form className="panel" onSubmit={handleSave} style={{ display: "flex", flexDirection: "column", gap: 16 }}>
          <div className="panel-header" style={{ marginBottom: 0 }}>
            <div>
              <h2 className="panel-title">AI 多模态造型模型配置</h2>
              <p className="panel-subtitle">
                兼容任何 OpenAI Chat Completions 接口；未启用时自动使用内置本地智能搭配引擎
              </p>
            </div>
            <label style={{ display: "flex", alignItems: "center", gap: 8, fontSize: 13, fontWeight: 500 }}>
              <input
                type="checkbox"
                checked={enabled}
                onChange={(e) => setEnabled(e.target.checked)}
              />
              启用外部 AI
            </label>
          </div>

          <div className="field">
            <span className="field-label">快捷填充常用提供商</span>
            <div className="chip-row">
              {AI_PROVIDER_PRESETS.map((p) => (
                <button
                  key={p.name}
                  type="button"
                  className={`chip${providerName === p.name ? " active" : ""}`}
                  onClick={() => applyPreset(p)}
                >
                  {p.name}
                </button>
              ))}
            </div>
          </div>

          <div className="form-grid-2">
            <div className="field">
              <label className="field-label" htmlFor="ai-provider">
                提供商名称
              </label>
              <input
                id="ai-provider"
                className="input"
                value={providerName}
                onChange={(e) => setProviderName(e.target.value)}
              />
            </div>
            <div className="field">
              <div className="field-label">
                <label htmlFor="ai-model">模型 ID</label>
                <button
                  type="button"
                  className="btn btn-ghost btn-sm"
                  style={{ height: 22, padding: "0 6px", fontSize: 11.5 }}
                  disabled={fetchingModels}
                  onClick={() => void handleFetchModels()}
                >
                  <IconRefresh size={11} />
                  {fetchingModels ? "拉取中..." : "拉取模型列表"}
                </button>
              </div>
              <input
                id="ai-model"
                className="input mono"
                value={model}
                onChange={(e) => setModel(e.target.value)}
                placeholder="gpt-4o-mini / qwen-vl-plus"
              />
            </div>
          </div>

          {modelOptions.length > 0 && (
            <div className="field">
              <label className="field-label" htmlFor="ai-model-select">
                <span>从当前端点选择模型（共 {modelOptions.length} 个，带 ★ 为支持 Vision 识图）</span>
              </label>
              <select
                id="ai-model-select"
                className="select mono"
                value={modelOptions.some((m) => m.id === model) ? model : ""}
                onChange={(e) => {
                  const chosen = modelOptions.find((m) => m.id === e.target.value);
                  if (chosen) {
                    setModel(chosen.id);
                    setUseVision(chosen.supportsVision);
                  }
                }}
              >
                <option value="">-- 选择可用模型 --</option>
                {modelOptions.map((m) => (
                  <option key={m.id} value={m.id}>
                    {m.supportsVision ? "★ [识图] " : "   "}
                    {m.label} ({m.id})
                  </option>
                ))}
              </select>
            </div>
          )}

          <div className="field">
            <label className="field-label" htmlFor="ai-endpoint">
              API Base Endpoint
            </label>
            <input
              id="ai-endpoint"
              className="input mono"
              value={endpoint}
              onChange={(e) => setEndpoint(e.target.value)}
              placeholder="https://api.openai.com/v1"
            />
          </div>

          <div className="field">
            <div className="field-label">
              <label htmlFor="ai-key">API Key（安全存储于：{aiConfig.secretStore || "系统钥匙串"}）</label>
              {aiConfig.hasApiKey && !clearKey && (
                <span className="tag tag-sage mono">已保存 {aiConfig.keyMasked}</span>
              )}
            </div>
            <div style={{ display: "flex", gap: 8 }}>
              <input
                id="ai-key"
                type="password"
                className="input mono"
                value={apiKey}
                onChange={(e) => {
                  setApiKey(e.target.value);
                  setClearKey(false);
                }}
                placeholder={aiConfig.hasApiKey ? "留空则继续使用已保存的密钥" : "输入 sk-...（本地 Magpie / Ollama 可留空）"}
              />
              {aiConfig.hasApiKey && (
                <button
                  type="button"
                  className="btn btn-danger btn-sm"
                  style={{ height: 36 }}
                  onClick={() => {
                    setClearKey(true);
                    setApiKey("");
                  }}
                >
                  清除密钥
                </button>
              )}
            </div>
          </div>

          <div className="form-grid-2">
            <label style={{ display: "flex", alignItems: "center", gap: 8, fontSize: 13 }}>
              <input
                type="checkbox"
                checked={useVision}
                onChange={(e) => setUseVision(e.target.checked)}
              />
              附带白模与单品缩略图（多模态 Vision 识图）
            </label>

            <div className="field">
              <label className="field-label" htmlFor="ai-temp">
                <span>创意温度</span>
                <span className="mono">{temperature.toFixed(1)}</span>
              </label>
              <input
                id="ai-temp"
                type="range"
                min={0.1}
                max={1.2}
                step={0.1}
                value={temperature}
                onChange={(e) => setTemperature(Number(e.target.value))}
              />
            </div>
          </div>

          {testResult && (
            <div className={`banner ${testResult.ok ? "success" : "error"}`}>
              <span>{testResult.message}</span>
            </div>
          )}

          <div style={{ display: "flex", justifyContent: "space-between", gap: 10, flexWrap: "wrap" }}>
            <button type="button" className="btn" disabled={testing} onClick={() => void handleTest()}>
              <IconSparkle size={14} />
              {testing ? "正在测试连通性..." : "测试连接"}
            </button>
            <button type="submit" className="btn btn-primary" disabled={saving}>
              <IconCheck size={15} />
              {saving ? "保存中..." : "保存 AI 配置"}
            </button>
          </div>
        </form>

        <div style={{ display: "flex", flexDirection: "column", gap: 16 }}>
          <section className="panel" style={{ display: "flex", flexDirection: "column", gap: 14 }}>
            <div className="panel-header" style={{ marginBottom: 0 }}>
              <div>
                <h2 className="panel-title">界面外观</h2>
                <p className="panel-subtitle">桌面与移动端自动适配系统主题，也可手动切换浅色或深色外观</p>
              </div>
            </div>
            <div className="chip-row">
              {(
                [
                  { id: "system", label: "跟随系统" },
                  { id: "light", label: "浅色模式" },
                  { id: "dark", label: "深色模式" },
                ] as const
              ).map((opt) => (
                <button
                  key={opt.id}
                  type="button"
                  className={`chip chip-accent${theme === opt.id ? " active" : ""}`}
                  onClick={() => onChangeTheme(opt.id)}
                >
                  {opt.label}
                </button>
              ))}
            </div>
          </section>

          <section className="panel" style={{ display: "flex", flexDirection: "column", gap: 12 }}>
            <div className="panel-header" style={{ marginBottom: 0 }}>
              <div>
                <h2 className="panel-title">本地数据与多端运行信息</h2>
                <p className="panel-subtitle">所有衣物照片、白模与搭配记录均本地优先保存，无云端隐私泄露风险</p>
              </div>
            </div>

            {status && (
              <div style={{ display: "flex", flexDirection: "column", gap: 8, fontSize: 13 }}>
                <div className="status-row">
                  <span>运行平台</span>
                  <span className="mono">
                    {status.platform} / {status.arch} · MyGo v{status.version}
                  </span>
                </div>
                <div className="status-row">
                  <span>原生离线抠图 (Vision)</span>
                  <span className="mono">{status.cutoutReady ? "已就绪" : "当前环境不可用"}</span>
                </div>
                <div className="status-row">
                  <span>衣橱单品数</span>
                  <span className="mono">{status.itemCount} 件</span>
                </div>
                <div className="status-row">
                  <span>白模与参考图</span>
                  <span className="mono">{status.mannequinCount} 套</span>
                </div>
                <div className="status-row">
                  <span>已保存穿搭方案</span>
                  <span className="mono">{status.savedLookCount} 套</span>
                </div>
                <div className="field" style={{ marginTop: 4 }}>
                  <span className="field-label">本地数据目录</span>
                  <code
                    className="mono"
                    style={{
                      padding: "8px 10px",
                      borderRadius: "var(--radius-sm)",
                      background: "var(--surface-subtle)",
                      fontSize: 11.5,
                      wordBreak: "break-all",
                    }}
                  >
                    {status.dataDir}
                  </code>
                </div>
              </div>
            )}

            <div style={{ display: "flex", justifyContent: "flex-end", marginTop: 4 }}>
              <button type="button" className="btn" onClick={() => void handleExport()}>
                导出衣橱数据备份 (JSON)
              </button>
            </div>
          </section>
        </div>
      </div>
    </div>
  );
};
