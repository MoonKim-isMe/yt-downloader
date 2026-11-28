export type ThemeMode = 'system' | 'light' | 'dark';

export interface AuthProfile {
  id: string;
  name: string;
  kind: 'cookies' | 'browser';
  cookiesFile?: string;
  browser?: 'chrome' | 'edge' | 'firefox' | 'brave';
  createdAt: string;
}

export interface AuthenticationSettings {
  enabled: boolean;
  cookiesFilePath: string;
}

export interface AppSettings {
  authentication?: AuthenticationSettings;
  theme: ThemeMode;
  downloadDir: string;
  concurrentDownloads: number;
  downloadFragments: 1 | 2 | 4 | 8;
  downloadRateLimitKiB: number;
  vodOutputFormat: 'mp4' | 'mkv' | 'webm';
}

export interface ToolStatus {
  name: string;
  path?: string;
  version?: string;
  source?: string;
  available: boolean;
  error?: string;
}

export interface ToolchainStatus {
  ytDlp: ToolStatus;
  deno: ToolStatus;
  ffmpeg: ToolStatus;
  ffprobe: ToolStatus;
  downloadReady: boolean;
  mergeReady: boolean;
}

export interface Bootstrap {
  name: string;
  version: string;
  dbReady: boolean;
  dbPath?: string;
  settings: AppSettings;
  tools: ToolchainStatus;
  error?: string;
}
