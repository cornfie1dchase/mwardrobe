import React, { useEffect, useState } from "react";
import {
  settingsApi,
  type AIConfig,
  type AppStatus,
  type ConnectionTestResult,
} from "../lib/bridge";
import { AI_PROVIDER_PRESETS } from "../lib/constants";
import { IconCheck, IconSparkle } from "../components/Icons";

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

  const applyPreset = (p: (typeof AI_PROVIDER_PRESETS)[number]) => {
    setEnabled(true);
    setProviderName(p.name);
    setEndpoint(p.endpoint);
    setModel(p.model);
    setUseVision(p.useVision);
    setTestResult(null);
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
              <label className="field-label" htmlFor="ai-model">
                模型 ID
              </label>
              <input
                id="ai-model"
                className="input mono"
                value={model}
                onChange={(e) => setModel(e.target.value)}
                placeholder="gpt-4o-mini / qwen-vl-plus"
              />
            </div>
          </div>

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
                placeholder={aiConfig.hasApiKey ? "留空则继续使用已保存的密钥" : "输入 sk-...（本地 Ollama 可留空）"}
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
                <p className="panel-subtitle">桌面与移动端自动适配系统主题，也可手动锁定画廊浅色或深色模式</p>
              </div>
            </div>
            <div className="chip-row">
              {(
                [
                  { id: "system", label: "跟随系统" },
                  { id: "light", label: "暖白画廊（浅色）" },
                  { id: "dark", label: "曜石工作室（深色）" },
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
