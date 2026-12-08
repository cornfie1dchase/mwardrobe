import React, { useCallback, useEffect, useState } from "react";
import {
  outfitApi,
  profileApi,
  settingsApi,
  wardrobeApi,
  type AIConfig,
  type AppStatus,
  type BodyProfile,
  type GarmentItem,
  type MannequinModel,
  type OutfitPlan,
} from "./lib/bridge";
import {
  IconBody,
  IconBrandMark,
  IconHanger,
  IconLookbook,
  IconMonitor,
  IconMoon,
  IconSettings,
  IconSparkle,
  IconSun,
} from "./components/Icons";
import { WardrobePage } from "./pages/WardrobePage";
import { StudioPage } from "./pages/StudioPage";
import { OutfitsPage } from "./pages/OutfitsPage";
import { ProfilePage } from "./pages/ProfilePage";
import { SettingsPage } from "./pages/SettingsPage";

type TabId = "wardrobe" | "studio" | "outfits" | "profile" | "settings";

const PAGE_META: Record<TabId, { title: string; subtitle: string; navLabel: string }> = {
  wardrobe: {
    title: "我的衣橱",
    subtitle: "按穿着部位归类管理服装与鞋履照片",
    navLabel: "衣橱",
  },
  studio: {
    title: "AI 搭配工作室",
    subtitle: "结合个人体形、白模比例与衣橱单品生成多风格搭配",
    navLabel: "AI 搭配",
  },
  outfits: {
    title: "穿搭方案库",
    subtitle: "已保存的四季 Lookbook 与可随时微调的全身方案",
    navLabel: "方案库",
  },
  profile: {
    title: "体形与白模",
    subtitle: "管理身材尺寸、肤色偏好、内置白模与个人全身参考照",
    navLabel: "体形白模",
  },
  settings: {
    title: "设置与 AI 模型",
    subtitle: "配置多模态大模型、安全密钥存储与外观偏好",
    navLabel: "设置",
  },
};

export const App: React.FC = () => {
  const [tab, setTab] = useState<TabId>("wardrobe");
  const [items, setItems] = useState<GarmentItem[]>([]);
  const [profile, setProfile] = useState<BodyProfile | null>(null);
  const [mannequins, setMannequins] = useState<MannequinModel[]>([]);
  const [outfits, setOutfits] = useState<OutfitPlan[]>([]);
  const [aiConfig, setAIConfig] = useState<AIConfig | null>(null);
  const [status, setStatus] = useState<AppStatus | null>(null);
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState("");
  const [toast, setToast] = useState("");
  const [pendingLockedIds, setPendingLockedIds] = useState<string[]>([]);
  const [theme, setTheme] = useState<"system" | "light" | "dark">(() => {
    const saved = localStorage.getItem("mwardrobe-theme");
    return saved === "light" || saved === "dark" ? saved : "system";
  });

  useEffect(() => {
    const root = document.documentElement;
    if (theme === "system") {
      root.removeAttribute("data-theme");
    } else {
      root.setAttribute("data-theme", theme);
    }
    localStorage.setItem("mwardrobe-theme", theme);
  }, [theme]);

  const notify = useCallback((msg: string) => {
    setToast(msg);
  }, []);

  useEffect(() => {
    if (!toast) return;
    const timer = window.setTimeout(() => setToast(""), 3200);
    return () => window.clearTimeout(timer);
  }, [toast]);

  const refreshAll = useCallback(async () => {
    try {
      const [nextItems, nextProfile, nextMannequins, nextOutfits, nextAI, nextStatus] =
        await Promise.all([
          wardrobeApi.listItems({}),
          profileApi.getProfile(),
          profileApi.listMannequins(),
          outfitApi.listOutfits(),
          settingsApi.getAIConfig(),
          settingsApi.getAppStatus(),
        ]);
      setItems(nextItems ?? []);
      setProfile(nextProfile);
      setMannequins(nextMannequins ?? []);
      setOutfits(nextOutfits ?? []);
      setAIConfig(nextAI);
      setStatus(nextStatus);
      setLoadError("");
    } catch (err) {
      setLoadError(err instanceof Error ? err.message : "加载本地衣橱数据失败");
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void refreshAll();
  }, [refreshAll]);

  const navItems: Array<{ id: TabId; icon: React.ReactNode; badge?: number }> = [
    { id: "wardrobe", icon: <IconHanger />, badge: items.length },
    { id: "studio", icon: <IconSparkle /> },
    { id: "outfits", icon: <IconLookbook />, badge: outfits.length },
    { id: "profile", icon: <IconBody />, badge: mannequins.length },
    { id: "settings", icon: <IconSettings /> },
  ];

  const meta = PAGE_META[tab];

  return (
    <div className="app-shell">
      {/* Desktop Sidebar */}
      <aside className="sidebar" aria-label="主导航">
        <div className="sidebar-drag">
          <div className="brand-lockup">
            <div className="brand-mark" aria-hidden="true">
              <IconBrandMark size={15} />
            </div>
            <div>
              <p className="brand-title">MWardrobe</p>
              <div className="brand-sub">Wardrobe Studio</div>
            </div>
          </div>
        </div>

        <div>
          <div className="nav-section-label">Workspace</div>
          <nav className="nav-list">
            {navItems.map((n) => (
              <button
                key={n.id}
                type="button"
                className={`nav-item${tab === n.id ? " active" : ""}`}
                onClick={() => setTab(n.id)}
              >
                {n.icon}
                <span>{PAGE_META[n.id].navLabel}</span>
                {typeof n.badge === "number" && <span className="nav-badge">{n.badge}</span>}
              </button>
            ))}
          </nav>
        </div>

        <div className="sidebar-footer">
          <div className="status-row">
            <span>
              <span className={`status-dot ${status?.aiReady ? "ready" : "local"}`} />
              {status?.aiReady ? "AI 模型已就绪" : "本地智能引擎"}
            </span>
          </div>
          {profile && (
            <div className="status-row">
              <span>当前体形</span>
              <span className="mono">
                {Math.round(profile.heightCm)}cm / {profile.weightKg}kg
              </span>
            </div>
          )}
          <div className="status-row">
            <span>已收录单品</span>
            <span className="mono">{items.length} 件</span>
          </div>
          <div className="theme-seg" role="group" aria-label="外观主题切换">
            <button
              type="button"
              className={`theme-seg-btn${theme === "system" ? " active" : ""}`}
              onClick={() => setTheme("system")}
              title="跟随系统"
            >
              <IconMonitor size={12} />
              <span>自动</span>
            </button>
            <button
              type="button"
              className={`theme-seg-btn${theme === "light" ? " active" : ""}`}
              onClick={() => setTheme("light")}
              title="浅色模式"
            >
              <IconSun size={12} />
              <span>浅色</span>
            </button>
            <button
              type="button"
              className={`theme-seg-btn${theme === "dark" ? " active" : ""}`}
              onClick={() => setTheme("dark")}
              title="深色模式"
            >
              <IconMoon size={12} />
              <span>深色</span>
            </button>
          </div>
        </div>
      </aside>

      {/* Main Content Area */}
      <div className="main-area">
        <header className="main-topbar">
          <div className="main-topbar-title">
            <h1>{meta.title}</h1>
            <i className="topbar-divider" aria-hidden="true" />
            <span>{meta.subtitle}</span>
          </div>
          <div className="topbar-actions">
            {tab !== "studio" && (
              <button type="button" className="btn btn-primary btn-sm" onClick={() => setTab("studio")}>
                <IconSparkle size={14} />
                AI 搭配
              </button>
            )}
          </div>
        </header>

        <main className="page-scroll">
          {loading ? (
            <div className="empty-state">
              <h3>正在打开你的私人衣橱...</h3>
            </div>
          ) : loadError ? (
            <div className="banner error">
              <span>{loadError}</span>
              <button type="button" className="btn btn-sm" onClick={() => void refreshAll()}>
                重试
              </button>
            </div>
          ) : (
            <>
              {tab === "wardrobe" && (
                <WardrobePage
                  items={items}
                  aiReady={Boolean(status?.aiReady)}
                  cutoutReady={Boolean(status?.cutoutReady)}
                  onRefresh={refreshAll}
                  onStartStudioWithItem={(itemId) => {
                    setPendingLockedIds([itemId]);
                    setTab("studio");
                  }}
                  onNotify={notify}
                />
              )}

              {tab === "studio" && profile && (
                <StudioPage
                  items={items}
                  profile={profile}
                  mannequins={mannequins}
                  aiReady={Boolean(status?.aiReady)}
                  initialLockedIds={pendingLockedIds}
                  onClearInitialLocks={() => setPendingLockedIds([])}
                  onSavedOutfit={refreshAll}
                  onGoWardrobe={() => setTab("wardrobe")}
                  onGoSettings={() => setTab("settings")}
                  onNotify={notify}
                />
              )}

              {tab === "outfits" && profile && (
                <OutfitsPage
                  outfits={outfits}
                  items={items}
                  mannequins={mannequins}
                  profile={profile}
                  onRefresh={refreshAll}
                  onGoStudio={() => setTab("studio")}
                  onNotify={notify}
                />
              )}

              {tab === "profile" && profile && (
                <ProfilePage
                  profile={profile}
                  mannequins={mannequins}
                  onRefresh={refreshAll}
                  onNotify={notify}
                />
              )}

              {tab === "settings" && aiConfig && (
                <SettingsPage
                  aiConfig={aiConfig}
                  status={status}
                  theme={theme}
                  onChangeTheme={setTheme}
                  onRefresh={refreshAll}
                  onNotify={notify}
                />
              )}
            </>
          )}
        </main>
      </div>

      {/* Mobile Bottom Tab Bar */}
      <nav className="mobile-nav" aria-label="移动端主导航">
        {navItems.map((n) => (
          <button
            key={n.id}
            type="button"
            className={`mobile-nav-btn${tab === n.id ? " active" : ""}`}
            onClick={() => setTab(n.id)}
          >
            {n.icon}
            <span>{PAGE_META[n.id].navLabel}</span>
          </button>
        ))}
      </nav>

      {toast && (
        <div className="toast" role="status" aria-live="polite">
          {toast}
        </div>
      )}
    </div>
  );
};
