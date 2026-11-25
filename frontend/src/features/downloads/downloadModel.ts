import type { QueueVideo } from '../player/playerModel';

export type DownloadMode = 'video' | 'mp3';
export type VideoFormat = 'mp4' | 'mkv' | 'webm';
export type DownloadStatus = 'queued' | 'running' | 'completed' | 'failed' | 'cancelled';

export interface Segment { startSeconds: number; endSeconds: number }
export interface DownloadVideo extends QueueVideo { playlistName?: string }
export interface DownloadRequest {
  videoId: string; title: string; playlistName?: string; publishDate?: string; profileId?: string;
  mode: DownloadMode; format?: VideoFormat | 'mp3'; outputDir?: string;
  fragments: 1 | 2 | 4 | 8; rateLimitKiB: number; segment?: Segment;
}
export interface DownloadProgress {
  percent: number; downloadedBytes: number; totalBytes: number;
  speedBytes: number; etaSeconds: number;
}
export interface DownloadTask {
  id: string; request: DownloadRequest; status: DownloadStatus;
  progress: DownloadProgress; finalPath?: string; error?: string;
  createdAt: string; updatedAt: string; revision: number;
}
export interface DownloadSelection { token: number; videos: DownloadVideo[] }

export function parseTimestamp(value: string): number {
  const parts = value.trim().split(':');
  if (parts.length < 2 || parts.length > 3 || parts.some(part => !/^\d{1,3}$/.test(part))) {
    throw new Error('시각은 MM:SS 또는 HH:MM:SS 형식으로 입력해 주세요.');
  }
  const nums = parts.map(Number);
  if (nums.slice(1).some(v => v >= 60) || nums.some(v => !Number.isSafeInteger(v))) {
    throw new Error('분과 초는 0~59 범위여야 합니다.');
  }
  return nums.reduce((sum, item) => sum * 60 + item, 0);
}
export function parseSegment(start: string, end: string): Segment {
  const startSeconds = parseTimestamp(start);
  const endSeconds = parseTimestamp(end);
  if (endSeconds <= startSeconds || endSeconds > 86400 * 24) {
    throw new Error('종료 시각은 시작 시각보다 커야 하며 24일을 초과할 수 없습니다.');
  }
  return { startSeconds, endSeconds };
}
export function withPlaylistName(videos: QueueVideo[], playlistName?: string): DownloadVideo[] {
  const name = playlistName?.trim();
  return videos.map(video => ({ id: video.id, title: video.title, ...(name ? { playlistName: name } : {}) }));
}
export function appendUnique(items: DownloadVideo[], incoming: DownloadVideo[]): DownloadVideo[] {
  const added = new Map(items.map(item => [item.id, item]));
  for (const item of incoming) {
    if (!/^[\w-]{11}$/.test(item.id)) throw new Error('유효하지 않은 YouTube 영상 ID가 포함되어 있습니다.');
    const existing = added.get(item.id);
    if (!existing) added.set(item.id, item);
    else if (!existing.playlistName && item.playlistName) added.set(item.id, { ...existing, playlistName: item.playlistName });
  }
  if (added.size > 500) throw new Error('한 번에 최대 500개 영상만 다운로드할 수 있습니다.');
  return [...added.values()];
}
export function buildRequests(items: DownloadVideo[], options: {
  mode: DownloadMode; format: VideoFormat; fragments: 1 | 2 | 4 | 8;
  rateLimitKiB: number; segment?: Segment; profileId?: string;
}): DownloadRequest[] {
  if (!items.length) throw new Error('다운로드할 영상을 추가해 주세요.');
  if (items.length > 1 && options.segment) throw new Error('구간 다운로드는 한 번에 한 영상만 선택해 주세요.');
  return items.map(item => ({videoId:item.id,title:item.title,mode:options.mode,
    format: options.mode === 'video' ? options.format : 'mp3', fragments:options.fragments,
    rateLimitKiB:options.rateLimitKiB, ...(options.mode === 'mp3' && item.playlistName?.trim() ? {playlistName:item.playlistName.trim()} : {}), ...(options.profileId ? {profileId:options.profileId} : {}), ...(options.segment ? {segment:options.segment} : {})}));
}
// Quick downloads use the same defaults as a fresh download options page.
export function buildQueueDownloadRequests(videos: DownloadVideo[], mode: DownloadMode): DownloadRequest[] {
  return buildRequests(appendUnique([], videos), {
    mode, format: 'mp4', fragments: 2, rateLimitKiB: 0,
  });
}
export function formatBytes(value: number): string {
  if (!Number.isFinite(value) || value <= 0) return '0 B';
  const units = ['B','KiB','MiB','GiB','TiB'];
  let i=0;let result=value;
  while (result >= 1024 && i < units.length-1) {result/=1024;i++;}
  return `${result.toFixed(i===0?0:1)} ${units[i]}`;
}
