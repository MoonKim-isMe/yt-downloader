import type { AppSettings, Bootstrap, ToolchainStatus } from '../types/app';

type AppBindings = {
  GetBootstrap(): Promise<Bootstrap>;
  GetToolchainStatus(): Promise<ToolchainStatus>;
  SaveSettings(settings: AppSettings): Promise<AppSettings>;
  SelectDownloadDirectory(): Promise<string>;
};

declare global {
  interface Window {
    go?: { main?: { App?: AppBindings } };
  }
}

function bindings(): AppBindings {
  const app = window.go?.main?.App;
  if (!app) {
    throw new Error('Wails 백엔드에 연결되지 않았습니다. Wails 앱에서 실행해 주세요.');
  }
  return app;
}

export const getBootstrap = () => bindings().GetBootstrap();
export const getToolchainStatus = () => bindings().GetToolchainStatus();
export const saveSettings = (settings: AppSettings) => bindings().SaveSettings(settings);
export const selectDownloadDirectory = () => bindings().SelectDownloadDirectory();
