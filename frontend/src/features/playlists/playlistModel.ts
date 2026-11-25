import type { QueueVideo } from '../player/playerModel';

export interface PlaylistItem {
  id: number;
  videoId: string;
  title: string;
  position: number;
}

export interface LocalPlaylist {
  id: number;
  name: string;
  sourceId?: string;
  sourceUrl?: string;
  createdAt: string;
  updatedAt: string;
  items: PlaylistItem[];
}

export interface YouTubePlaylistPreview {
  name: string;
  sourceId: string;
  sourceUrl: string;
  videos: QueueVideo[];
  skipped: number;
  truncated: boolean;
}

export interface PlaylistPlayRequest {
  token: number;
  playlistId: number;
  videos: QueueVideo[];
  startIndex: number;
}

export const MAX_PLAYLIST_VIDEOS = 500;

export function comparePlaylistSource(local: LocalPlaylist, remote: YouTubePlaylistPreview) {
  if (local.sourceId !== remote.sourceId) throw new Error('서로 다른 원본 재생목록입니다.');
  const ids = new Set(local.items.map(item => item.videoId));
  const incomingIds = new Set(remote.videos.map(item => item.id));
  return {
    additions: remote.videos.filter(video => !ids.has(video.id)),
    missingFromSource: local.items.filter(item => !incomingIds.has(item.videoId)),
  };
}

export function reorderItemIds(items: PlaylistItem[], fromId: number, toId: number): number[] {
  const ids = items.map(item => item.id);
  const from = ids.indexOf(fromId);
  const to = ids.indexOf(toId);
  if (from < 0 || to < 0 || from === to) return ids;
  const [moved] = ids.splice(from, 1);
  ids.splice(to, 0, moved);
  return ids;
}

export function toQueueVideos(playlist: LocalPlaylist): QueueVideo[] {
  return playlist.items.slice(0, MAX_PLAYLIST_VIDEOS).map(item => ({ id: item.videoId, title: item.title }));
}
