import type { DownloadRequest, DownloadTask } from '../features/downloads/downloadModel';
import type { PlaybackState, QueueVideo } from '../features/player/playerModel';
import type { LocalPlaylist, YouTubePlaylistPreview } from '../features/playlists/playlistModel';
import type { AppSettings, AuthenticationSettings, AuthProfile, Bootstrap, ToolchainStatus } from '../types/app';

export interface RemotePlaylist {
  id: string;
  name: string;
  privacy: string;
  containsVideo: boolean;
}
export interface RemotePlaylists {
  account: string;
  accountIndex: string;
  playlists: RemotePlaylist[];
}
export interface RemoteCopyResult {
  total: number;
  added: number;
  skipped: number;
  remaining: number;
  error?: string;
}

type AppBindings = {
  GetAuthenticationSettings(): Promise<AuthenticationSettings>;
  UpdateAuthenticationSettings(value: AuthenticationSettings): Promise<AuthenticationSettings>;
  ListRemotePlaylists(videoId: string, accountIndex: string): Promise<RemotePlaylists>;
  CopyRemotePlaylistVideos(accountIndex: string, account: string, targetId: string, videos: string[]): Promise<RemoteCopyResult>;
  CancelRemotePlaylistCopy(): Promise<void>;
  GetBootstrap(): Promise<Bootstrap>;
  SetMiniPlayer(enabled: boolean, sidebarWidth: number): Promise<void>;
  SetAlwaysOnTop(enabled: boolean): Promise<void>;
  ListAuthProfiles(): Promise<AuthProfile[]>;
  CreateAuthProfile(name: string, kind: string, cookiesFile: string, browser: string): Promise<AuthProfile>;
  DeleteAuthProfile(id: string): Promise<void>;
  SelectCookiesFile(): Promise<string>;
  EnqueueDownloads(items: DownloadRequest[]): Promise<DownloadTask[]>;
  ListDownloads(): Promise<DownloadTask[]>;
  ClearCompletedDownloads(): Promise<string[]>;
  CancelDownload(id: string): Promise<void>;
  CancelAllDownloads(): Promise<number>;
  RetryDownload(id: string): Promise<DownloadTask>;
  ListPlaylists(): Promise<LocalPlaylist[]>;
  CreatePlaylist(name: string): Promise<LocalPlaylist>;
  CreatePlaylistFromQueue(name: string, videos: QueueVideo[]): Promise<LocalPlaylist>;
  UpdatePlaylistFromQueue(id: number, videos: QueueVideo[]): Promise<LocalPlaylist>;
  RenamePlaylist(id: number, name: string): Promise<LocalPlaylist>;
  DeletePlaylist(id: number): Promise<void>;
  AddPlaylistVideos(id: number, videos: QueueVideo[]): Promise<LocalPlaylist>;
  RemovePlaylistVideo(id: number, itemId: number): Promise<LocalPlaylist>;
  ReorderPlaylist(id: number, itemIds: number[]): Promise<LocalPlaylist>;
  LoadSelectedPlaylistID(): Promise<number>;
  SaveSelectedPlaylistID(id: number): Promise<void>;
  PreviewYouTubePlaylist(url: string, accountIndex: string): Promise<YouTubePlaylistPreview>;
  ImportYouTubePlaylist(preview: YouTubePlaylistPreview): Promise<LocalPlaylist>;
  GetPlaybackState(): Promise<PlaybackState>;
  SavePlaybackState(state: PlaybackState): Promise<void>;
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
export const setMiniPlayer = (enabled: boolean, sidebarWidth: number) => bindings().SetMiniPlayer(enabled, sidebarWidth);
export const setAlwaysOnTop = (enabled: boolean) => bindings().SetAlwaysOnTop(enabled);
export const listAuthProfiles = () => bindings().ListAuthProfiles();
export const createAuthProfile = (name: string, kind: string, cookiesFile = '', browser = '') =>
  bindings().CreateAuthProfile(name, kind, cookiesFile, browser);
export const deleteAuthProfile = (id: string) => bindings().DeleteAuthProfile(id);
export const selectCookiesFile = () => bindings().SelectCookiesFile();
export const getToolchainStatus = () => bindings().GetToolchainStatus();
export const saveSettings = (settings: AppSettings) => bindings().SaveSettings(settings);
export const selectDownloadDirectory = () => bindings().SelectDownloadDirectory();

export const getPlaybackState = () => bindings().GetPlaybackState();
export const savePlaybackState = (state: PlaybackState) => bindings().SavePlaybackState(state);

export const listPlaylists = () => bindings().ListPlaylists();
export const createPlaylist = (name: string) => bindings().CreatePlaylist(name);
export const createPlaylistFromQueue = (name: string, videos: QueueVideo[]) => bindings().CreatePlaylistFromQueue(name, videos);
export const updatePlaylistFromQueue = (id: number, videos: QueueVideo[]) => bindings().UpdatePlaylistFromQueue(id, videos);
export const renamePlaylist = (id: number, name: string) => bindings().RenamePlaylist(id, name);
export const deletePlaylist = (id: number) => bindings().DeletePlaylist(id);
export const addPlaylistVideos = (id: number, videos: QueueVideo[]) => bindings().AddPlaylistVideos(id, videos);
export const removePlaylistVideo = (id: number, itemId: number) => bindings().RemovePlaylistVideo(id, itemId);
export const reorderPlaylist = (id: number, itemIds: number[]) => bindings().ReorderPlaylist(id, itemIds);
export const loadSelectedPlaylistId = () => bindings().LoadSelectedPlaylistID();
export const saveSelectedPlaylistId = (id: number) => bindings().SaveSelectedPlaylistID(id);
export const previewYouTubePlaylist = (url: string, accountIndex = '') => bindings().PreviewYouTubePlaylist(url, accountIndex);
export const importYouTubePlaylist = (preview: YouTubePlaylistPreview) => bindings().ImportYouTubePlaylist(preview);

export const enqueueDownloads = (items: DownloadRequest[]) => bindings().EnqueueDownloads(items);
export const listDownloads = () => bindings().ListDownloads();
export const clearCompletedDownloads = () => bindings().ClearCompletedDownloads();
export const cancelDownload = (id: string) => bindings().CancelDownload(id);
export const cancelAllDownloads = () => bindings().CancelAllDownloads();
export const retryDownload = (id: string) => bindings().RetryDownload(id);

export const getAuthenticationSettings = () => bindings().GetAuthenticationSettings();
export const updateAuthenticationSettings = (value: AuthenticationSettings) => bindings().UpdateAuthenticationSettings(value);
export const listRemotePlaylists = (videoId: string, accountIndex: string) => bindings().ListRemotePlaylists(videoId, accountIndex);
export const copyRemotePlaylistVideos = (accountIndex: string, account: string, targetId: string, videos: string[]) =>
  bindings().CopyRemotePlaylistVideos(accountIndex, account, targetId, videos);
export const cancelRemotePlaylistCopy = () => bindings().CancelRemotePlaylistCopy();
