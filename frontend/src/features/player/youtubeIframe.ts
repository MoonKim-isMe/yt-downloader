export interface YouTubePlayerApi {
  cueVideoById(options: { videoId: string; startSeconds?: number }): void;
  loadVideoById(options: { videoId: string; startSeconds?: number }): void;
  playVideo(): void;
  pauseVideo(): void;
  seekTo(seconds: number, allowSeekAhead: boolean): void;
  setVolume(volume: number): void;
  getCurrentTime(): number;
  getDuration(): number;
  getVideoData(): { title?: string; video_id?: string };
  destroy(): void;
}
export interface YouTubeAPI {
  Player: new (element: HTMLElement, options: {
    videoId: string;
    width: string;
    height: string;
    playerVars: Record<string, string | number>;
    events: {
      onReady: (event: { target: YouTubePlayerApi }) => void;
      onStateChange: (event: { data: number }) => void;
      onError: (event: { data: number }) => void;
    };
  }) => YouTubePlayerApi;
}

declare global {
  interface Window {
    YT?: YouTubeAPI;
    onYouTubeIframeAPIReady?: () => void;
  }
}

let pending: Promise<YouTubeAPI> | null = null;

export function loadYouTubeAPI(): Promise<YouTubeAPI> {
  if (window.YT?.Player) return Promise.resolve(window.YT);
  if (pending) return pending;
  pending = new Promise<YouTubeAPI>((resolve, reject) => {
    const previous = window.onYouTubeIframeAPIReady;
    let timeout = 0;
    const fail = (message: string) => {
      window.clearTimeout(timeout);
      pending = null;
      reject(new Error(message));
    };
    window.onYouTubeIframeAPIReady = () => {
      window.clearTimeout(timeout);
      previous?.();
      if (window.YT?.Player) resolve(window.YT);
      else fail('YouTube Player API를 초기화하지 못했습니다.');
    };
    const existing = document.querySelector<HTMLScriptElement>('script[data-yt-iframe-api]');
    if (!existing) {
      const script = document.createElement('script');
      script.src = 'https://www.youtube.com/iframe_api';
      script.async = true;
      script.dataset.ytIframeApi = 'true';
      script.onerror = () => { script.remove(); fail('YouTube Player API 연결에 실패했습니다. 네트워크를 확인해 주세요.'); };
      document.head.appendChild(script);
    }
    timeout = window.setTimeout(() => fail('YouTube Player API 응답이 지연되고 있습니다.'), 15000);
  });
  return pending;
}

export function youtubeErrorMessage(code: number): string {
  switch (code) {
    case 2: return 'YouTube 영상 ID 또는 재생 매개변수가 올바르지 않습니다.';
    case 5: return 'HTML5 플레이어에서 이 영상을 재생할 수 없습니다.';
    case 100: return '삭제되었거나 비공개인 영상입니다.';
    case 101:
    case 150: return '영상 소유자가 외부 플레이어에서 재생하지 못하도록 설정했습니다.';
    case 153: return 'YouTube 플레이어 요청의 Referer/앱 식별 정보가 누락되었습니다. WebView2 환경 검증이 필요합니다.';
    default: return `YouTube 재생 오류가 발생했습니다. (코드 ${code})`;
  }
}
