export type RepeatMode = 'off' | 'one' | 'all';
export interface QueueVideo { id: string; title: string }
export interface PlaybackState {
  queue: QueueVideo[];
  sourcePlaylistId?: number;
  directVideo?: QueueVideo;
  currentIndex: number;
  positionSeconds: number;
  repeatMode: RepeatMode;
  shuffle: boolean;
  volume: number;
}

export const defaultPlaybackState: PlaybackState = {
  queue: [], currentIndex: -1, positionSeconds: 0, repeatMode: 'off', shuffle: false, volume: 70,
};
export const MAX_QUEUE_SIZE = 500;
const VIDEO_ID = /^[a-zA-Z0-9_-]{11}$/;

// URL parsing is intentionally strict: arbitrary web addresses and lookalike hosts are rejected.
export function parseYouTubeVideoUrl(raw: string): QueueVideo {
  let url: URL;
  try { url = new URL(raw.trim()); } catch { throw new Error('유효한 YouTube 영상 URL을 입력해 주세요.'); }
  if (!['https:', 'http:'].includes(url.protocol) || url.username || url.password || url.port) {
    throw new Error('YouTube의 HTTP(S) 영상 URL만 사용할 수 있습니다.');
  }
  const host = url.hostname.toLowerCase();
  const path = url.pathname.split('/').filter(Boolean);
  let id: string | null = null;
  if (host === 'youtu.be') {
    if (path.length === 1) id = path[0];
  } else if (['youtube.com', 'www.youtube.com', 'm.youtube.com', 'music.youtube.com', 'www.youtube-nocookie.com', 'youtube-nocookie.com'].includes(host)) {
    if (url.pathname === '/watch') id = url.searchParams.get('v');
    else if (path.length === 2 && ['shorts', 'live', 'embed', 'v'].includes(path[0])) id = path[1];
    else if (url.pathname === '/playlist' || url.searchParams.has('list')) {
      throw new Error('플레이리스트 URL 일괄 가져오기는 Phase 3에서 지원합니다. 영상 URL을 입력해 주세요.');
    }
  }
  if (!id || !VIDEO_ID.test(id)) throw new Error('지원하지 않는 주소입니다. YouTube 영상 URL을 확인해 주세요.');
  return { id, title: id };
}

export const canonicalVideoUrl = (id: string): string => `https://www.youtube.com/watch?v=${id}`;

export function appendToQueue(state: PlaybackState, item: QueueVideo): PlaybackState {
  if (state.queue.length >= MAX_QUEUE_SIZE) throw new Error(`재생 큐에는 최대 ${MAX_QUEUE_SIZE}개까지 추가할 수 있습니다.`);
  return { ...state, directVideo: undefined, queue: [...state.queue, item], currentIndex: state.queue.length, positionSeconds: 0 };
}

export function removeFromQueue(state: PlaybackState, index: number): PlaybackState {
  if (index < 0 || index >= state.queue.length) return state;
  const queue = state.queue.filter((_, i) => i !== index);
  if (!queue.length) return { ...state, queue: [], currentIndex: -1, positionSeconds: state.directVideo ? state.positionSeconds : 0 };
  const currentIndex = index < state.currentIndex ? state.currentIndex - 1
    : index === state.currentIndex ? Math.min(index, queue.length - 1) : state.currentIndex;
  return { ...state, queue, currentIndex, positionSeconds: !state.directVideo && index === state.currentIndex ? 0 : state.positionSeconds };
}

// Reordering uses positions, not video IDs: the queue may contain duplicate videos.
export function moveQueueIndex(index: number, from: number, to: number): number {
  if (index === from) return to;
  if (from < to && index > from && index <= to) return index - 1;
  if (from > to && index >= to && index < from) return index + 1;
  return index;
}

export function reorderQueue(state: PlaybackState, from: number, to: number): PlaybackState {
  const count = state.queue.length;
  if (!Number.isInteger(from) || !Number.isInteger(to) || from < 0 || to < 0 || from >= count || to >= count || from === to) return state;
  const queue = [...state.queue];
  const [item] = queue.splice(from, 1);
  queue.splice(to, 0, item);
  return { ...state, queue, currentIndex: moveQueueIndex(state.currentIndex, from, to) };
}

export function makeShufflePool(count: number, currentIndex: number): number[] {
  return Array.from({ length: count }, (_, i) => i).filter(i => i !== currentIndex);
}

export function nextQueueIndex(
  state: PlaybackState, pool: number[], automatic: boolean, random: () => number = Math.random,
): { index: number; pool: number[] } {
  const count = state.queue.length;
  if (!count || state.currentIndex < 0) return { index: -1, pool: [] };
  if (automatic && state.repeatMode === 'one') return { index: state.currentIndex, pool };
  if (!state.shuffle) {
    const index = state.currentIndex + 1;
    return { index: index < count ? index : (state.repeatMode === 'all' ? 0 : -1), pool };
  }
  let remaining = pool.filter(i => i >= 0 && i < count && i !== state.currentIndex);
  if (!remaining.length) {
    if (state.repeatMode !== 'all' || count === 1) return { index: -1, pool: [] };
    remaining = makeShufflePool(count, state.currentIndex);
  }
  const choice = Math.min(remaining.length - 1, Math.max(0, Math.floor(random() * remaining.length)));
  const index = remaining[choice];
  return { index, pool: remaining.filter(i => i !== index) };
}

export function formatSeconds(seconds: number): string {
  if (!Number.isFinite(seconds) || seconds < 0) return '00:00';
  const total = Math.floor(seconds);
  const h = Math.floor(total / 3600);
  const m = Math.floor((total % 3600) / 60).toString().padStart(2, '0');
  const s = (total % 60).toString().padStart(2, '0');
  return h ? `${h}:${m}:${s}` : `${m}:${s}`;
}

/** Match the storage model: ordered, unique video IDs with normalized titles. */
export function playlistQueueChanged(queue: QueueVideo[], saved: QueueVideo[]): boolean {
  const seen = new Set<string>();
  const unique = queue.filter(video => {
    if (seen.has(video.id)) return false;
    seen.add(video.id);
    return true;
  });
  return unique.length !== saved.length || unique.some((video, index) =>
    video.id !== saved[index].id || (video.title.trim() || video.id) !== (saved[index].title.trim() || saved[index].id));
}

export function linkPlaybackToPlaylist(state: PlaybackState, playlistId: number): PlaybackState {
  return { ...state, sourcePlaylistId: playlistId };
}

export function activeVideo(state: PlaybackState): QueueVideo | undefined {
  return state.directVideo ?? state.queue[state.currentIndex];
}

// Existing items retain their queue identity. External videos are independent
// of the queue until the user explicitly adds the currently playing video.
export function playDirectVideo(state: PlaybackState, video: QueueVideo): PlaybackState {
  const index = state.queue.findIndex(item => item.id === video.id);
  if (index >= 0) return { ...state, directVideo: undefined, currentIndex: index, positionSeconds: 0 };
  return { ...state, directVideo: video, positionSeconds: 0 };
}

export function addDirectVideoToQueue(state: PlaybackState): PlaybackState {
  const video = state.directVideo;
  if (!video) return state;
  const existing = state.queue.findIndex(item => item.id === video.id);
  if (existing >= 0) return { ...state, directVideo: undefined, currentIndex: existing };
  if (state.queue.length >= MAX_QUEUE_SIZE) throw new Error(`재생 큐에는 최대 ${MAX_QUEUE_SIZE}개까지 추가할 수 있습니다.`);
  // The selected video and its playback position stay unchanged.
  return { ...state, directVideo: undefined, queue: [...state.queue, video], currentIndex: state.queue.length };
}

export function resumeQueueIndex(state: PlaybackState): number {
  return state.queue.length ? Math.max(0, Math.min(state.currentIndex, state.queue.length - 1)) : -1;
}

export function clearPlaybackQueue(state: PlaybackState): PlaybackState {
  return { ...state, queue: [], currentIndex: -1, positionSeconds: state.directVideo ? state.positionSeconds : 0 };
}
