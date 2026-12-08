import { isMyGo } from "mygo-runtime";
import {
  ImportService as MyGoImportService,
  OutfitService as MyGoOutfitService,
  ProfileService as MyGoProfileService,
  SettingsService as MyGoSettingsService,
  WardrobeService as MyGoWardrobeService,
  type AIConfig,
  type AIConfigUpdate,
  type AIModelOption,
  type AppStatus,
  type BodyProfile,
  type BodyShape,
  type ConnectionTestResult,
  type DiscoveredAIProvider,
  type GarmentAnalysisResult,
  type GarmentFilter,
  type GarmentInput,
  type GarmentItem,
  type GenderPresentation,
  type ImportBatchRequest,
  type ImportBatchResult,
  type ImportCandidate,
  type MannequinAngle,
  type MannequinKind,
  type MannequinModel,
  type MannequinUploadInput,
  type OutfitGenerateRequest,
  type OutfitGenerateResult,
  type OutfitPlan,
  type TaobaoWindowState,
  type UploadedMedia,
} from "../mygo";

export type {
  AIConfig,
  AIConfigUpdate,
  AIModelOption,
  AppStatus,
  BodyProfile,
  BodyShape,
  ConnectionTestResult,
  DiscoveredAIProvider,
  GarmentAnalysisResult,
  GarmentFilter,
  GarmentInput,
  GarmentItem,
  GenderPresentation,
  ImportBatchRequest,
  ImportBatchResult,
  ImportCandidate,
  MannequinAngle,
  MannequinKind,
  MannequinModel,
  MannequinUploadInput,
  OutfitGenerateRequest,
  OutfitGenerateResult,
  OutfitPlan,
  TaobaoWindowState,
  UploadedMedia,
};

async function previewRPC<T>(method: string, ...args: unknown[]): Promise<T> {
  const res = await fetch("/api/rpc", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ method, args }),
  });
  const data = (await res.json()) as { result?: T; error?: string };
  if (!res.ok || data.error) {
    throw new Error(data.error ?? `RPC ${method} failed (${res.status})`);
  }
  return data.result as T;
}

export const inMyGoRuntime = (): boolean => isMyGo();

export const wardrobeApi = {
  listItems: (filter: GarmentFilter): Promise<GarmentItem[]> =>
    isMyGo() ? MyGoWardrobeService.listItems(filter) : previewRPC("WardrobeService.ListItems", filter),
  getItem: (id: string): Promise<GarmentItem> =>
    isMyGo() ? MyGoWardrobeService.getItem(id) : previewRPC("WardrobeService.GetItem", id),
  createItem: (input: GarmentInput): Promise<GarmentItem> =>
    isMyGo() ? MyGoWardrobeService.createItem(input) : previewRPC("WardrobeService.CreateItem", input),
  updateItem: (input: GarmentInput): Promise<GarmentItem> =>
    isMyGo() ? MyGoWardrobeService.updateItem(input) : previewRPC("WardrobeService.UpdateItem", input),
  toggleFavorite: (id: string): Promise<GarmentItem> =>
    isMyGo() ? MyGoWardrobeService.toggleFavorite(id) : previewRPC("WardrobeService.ToggleFavorite", id),
  deleteItem: (id: string): Promise<void> =>
    isMyGo() ? MyGoWardrobeService.deleteItem(id) : previewRPC("WardrobeService.DeleteItem", id),
  uploadImageBase64: (filename: string, base64Data: string): Promise<UploadedMedia> =>
    isMyGo()
      ? MyGoWardrobeService.uploadImageBase64(filename, base64Data)
      : previewRPC("WardrobeService.UploadImageBase64", filename, base64Data),
  importImagePath: (filePath: string): Promise<UploadedMedia> =>
    isMyGo() ? MyGoWardrobeService.importImagePath(filePath) : Promise.reject(new Error("仅桌面客户端支持路径导入")),
  pickImage: (): Promise<UploadedMedia> =>
    isMyGo() ? MyGoWardrobeService.pickImage() : Promise.reject(new Error("浏览器预览请直接点击上传图片")),
  cutoutImage: (imagePath: string): Promise<UploadedMedia> =>
    isMyGo() ? MyGoWardrobeService.cutoutImage(imagePath) : previewRPC("WardrobeService.CutoutImage", imagePath),
  analyzeImage: (imagePath: string, hintTitle = ""): Promise<GarmentAnalysisResult> =>
    isMyGo()
      ? MyGoWardrobeService.analyzeImage(imagePath, hintTitle)
      : previewRPC("WardrobeService.AnalyzeImage", imagePath, hintTitle),
  loadDemoWardrobe: (): Promise<GarmentItem[]> =>
    isMyGo() ? MyGoWardrobeService.loadDemoWardrobe() : previewRPC("WardrobeService.LoadDemoWardrobe"),
  clearDemoWardrobe: (): Promise<void> =>
    isMyGo() ? MyGoWardrobeService.clearDemoWardrobe() : previewRPC("WardrobeService.ClearDemoWardrobe"),
};

export const importApi = {
  getTaobaoBookmarklet: (): Promise<string> =>
    isMyGo() ? MyGoImportService.getTaobaoBookmarklet() : previewRPC("ImportService.GetTaobaoBookmarklet"),
  openTaobaoWindow: (): Promise<TaobaoWindowState> =>
    isMyGo() ? MyGoImportService.openTaobaoWindow() : previewRPC("ImportService.OpenTaobaoWindow"),
  closeTaobaoWindow: (): Promise<TaobaoWindowState> =>
    isMyGo() ? MyGoImportService.closeTaobaoWindow() : previewRPC("ImportService.CloseTaobaoWindow"),
  getTaobaoWindowState: (): Promise<TaobaoWindowState> =>
    isMyGo() ? MyGoImportService.getTaobaoWindowState() : previewRPC("ImportService.GetTaobaoWindowState"),
  extractTaobaoWindowOrders: (apparelOnly: boolean): Promise<ImportCandidate[]> =>
    isMyGo()
      ? MyGoImportService.extractTaobaoWindowOrders(apparelOnly)
      : previewRPC("ImportService.ExtractTaobaoWindowOrders", apparelOnly),
  parseOrdersJSON: (rawJSON: string, apparelOnly: boolean): Promise<ImportCandidate[]> =>
    isMyGo()
      ? MyGoImportService.parseOrdersJSON(rawJSON, apparelOnly)
      : previewRPC("ImportService.ParseOrdersJSON", rawJSON, apparelOnly),
  parseProductURL: (rawInput: string): Promise<ImportCandidate> =>
    isMyGo()
      ? MyGoImportService.parseProductURL(rawInput)
      : previewRPC("ImportService.ParseProductURL", rawInput),
  commitBatch: (req: ImportBatchRequest): Promise<ImportBatchResult> =>
    isMyGo() ? MyGoImportService.commitBatch(req) : previewRPC("ImportService.CommitBatch", req),
};

export const profileApi = {
  getProfile: (): Promise<BodyProfile> =>
    isMyGo() ? MyGoProfileService.getProfile() : previewRPC("ProfileService.GetProfile"),
  saveProfile: (input: BodyProfile): Promise<BodyProfile> =>
    isMyGo() ? MyGoProfileService.saveProfile(input) : previewRPC("ProfileService.SaveProfile", input),
  listMannequins: (): Promise<MannequinModel[]> =>
    isMyGo() ? MyGoProfileService.listMannequins() : previewRPC("ProfileService.ListMannequins"),
  setActiveMannequin: (id: string): Promise<BodyProfile> =>
    isMyGo() ? MyGoProfileService.setActiveMannequin(id) : previewRPC("ProfileService.SetActiveMannequin", id),
  uploadMannequinBase64: (input: MannequinUploadInput): Promise<MannequinModel> =>
    isMyGo()
      ? MyGoProfileService.uploadMannequinBase64(input)
      : previewRPC("ProfileService.UploadMannequinBase64", input),
  pickMannequinImage: (
    name: string,
    kind: MannequinKind,
    shape: BodyShape,
    gender: GenderPresentation,
    description: string,
  ): Promise<MannequinModel> =>
    isMyGo()
      ? MyGoProfileService.pickMannequinImage(name, kind, shape, gender, description)
      : Promise.reject(new Error("浏览器预览请直接选择本地图片文件")),
  deleteMannequin: (id: string): Promise<void> =>
    isMyGo() ? MyGoProfileService.deleteMannequin(id) : previewRPC("ProfileService.DeleteMannequin", id),
};

export const outfitApi = {
  generateOutfits: (req: OutfitGenerateRequest): Promise<OutfitGenerateResult> =>
    isMyGo() ? MyGoOutfitService.generateOutfits(req) : previewRPC("OutfitService.GenerateOutfits", req),
  listOutfits: (): Promise<OutfitPlan[]> =>
    isMyGo() ? MyGoOutfitService.listOutfits() : previewRPC("OutfitService.ListOutfits"),
  saveOutfit: (plan: OutfitPlan): Promise<OutfitPlan> =>
    isMyGo() ? MyGoOutfitService.saveOutfit(plan) : previewRPC("OutfitService.SaveOutfit", plan),
  toggleFavorite: (id: string): Promise<OutfitPlan> =>
    isMyGo() ? MyGoOutfitService.toggleFavorite(id) : previewRPC("OutfitService.ToggleFavorite", id),
  deleteOutfit: (id: string): Promise<void> =>
    isMyGo() ? MyGoOutfitService.deleteOutfit(id) : previewRPC("OutfitService.DeleteOutfit", id),
};

export const settingsApi = {
  getAIConfig: (): Promise<AIConfig> =>
    isMyGo() ? MyGoSettingsService.getAIConfig() : previewRPC("SettingsService.GetAIConfig"),
  saveAIConfig: (input: AIConfigUpdate): Promise<AIConfig> =>
    isMyGo() ? MyGoSettingsService.saveAIConfig(input) : previewRPC("SettingsService.SaveAIConfig", input),
  testAIConnection: (input: AIConfigUpdate): Promise<ConnectionTestResult> =>
    isMyGo() ? MyGoSettingsService.testAIConnection(input) : previewRPC("SettingsService.TestAIConnection", input),
  discoverLocalAI: (): Promise<DiscoveredAIProvider[]> =>
    isMyGo() ? MyGoSettingsService.discoverLocalAI() : previewRPC("SettingsService.DiscoverLocalAI"),
  fetchAIModels: (endpoint: string, draftApiKey = ""): Promise<AIModelOption[]> =>
    isMyGo()
      ? MyGoSettingsService.fetchAIModels(endpoint, draftApiKey)
      : previewRPC("SettingsService.FetchAIModels", endpoint, draftApiKey),
  applyEnvProvider: (
    envVar: string,
    providerName: string,
    endpoint: string,
    modelID: string,
    useVision: boolean,
  ): Promise<AIConfig> =>
    isMyGo()
      ? MyGoSettingsService.applyEnvProvider(envVar, providerName, endpoint, modelID, useVision)
      : previewRPC("SettingsService.ApplyEnvProvider", envVar, providerName, endpoint, modelID, useVision),
  getAppStatus: (): Promise<AppStatus> =>
    isMyGo() ? MyGoSettingsService.getAppStatus() : previewRPC("SettingsService.GetAppStatus"),
  exportBackupJSON: (): Promise<string> =>
    isMyGo() ? MyGoSettingsService.exportBackupJSON() : previewRPC("SettingsService.ExportBackupJSON"),
};

export function fileToDataURL(file: File): Promise<string> {
  const { promise, resolve, reject } = Promise.withResolvers<string>();
  const reader = new FileReader();
  reader.onload = () => resolve(String(reader.result ?? ""));
  reader.onerror = () => reject(new Error("读取图片文件失败"));
  reader.readAsDataURL(file);
  return promise;
}
