import { forwardRef, useEffect, useImperativeHandle, useRef } from 'react';
import { loadYouTubeAPI, youtubeErrorMessage } from './youtubeIframe';
import type { YouTubePlayerApi } from './youtubeIframe';

export interface FrameHandle {
  play(): void;
  pause(): void;
  seek(seconds: number): void;
  setVolume(volume: number): void;
  currentTime(): number;
  duration(): number;
  videoTitle(): string;
}

interface Props {
  videoId: string;
  selectionKey: string;
  autoplay: boolean;
  startSeconds: number;
  volume: number;
  onStatus: (status: number, videoId: string) => void;
  onError: (message: string) => void;
  onTitle: (videoId: string, title: string) => void;
  onReady: () => void;
}

const YouTubeFrame = forwardRef<FrameHandle, Props>(function YouTubeFrame(props, ref) {
  const mountRef = useRef<HTMLDivElement>(null);
  const playerRef = useRef<YouTubePlayerApi | null>(null);
  const propsRef = useRef(props);
  const activeSelectionRef = useRef('');
  const readyRef = useRef(false);
  propsRef.current = props;

  useImperativeHandle(ref, () => ({
    play: () => playerRef.current?.playVideo(),
    pause: () => playerRef.current?.pauseVideo(),
    seek: seconds => playerRef.current?.seekTo(seconds, true),
    setVolume: volume => playerRef.current?.setVolume(volume),
    currentTime: () => playerRef.current?.getCurrentTime() ?? 0,
    duration: () => playerRef.current?.getDuration() ?? 0,
    videoTitle: () => playerRef.current?.getVideoData()?.title ?? '',
  }), []);

  useEffect(() => {
    let disposed = false;
    const mount = mountRef.current;
    if (!mount) return;
    const element = document.createElement('div');
    mount.replaceChildren(element);
    loadYouTubeAPI().then(api => {
      if (disposed) return;
      const initial = propsRef.current;
      const origin = window.location.origin;
      const playerVars: Record<string, string | number> = { controls: 1, playsinline: 1, enablejsapi: 1, rel: 0 };
      if (origin.startsWith('https://') || origin.startsWith('http://')) playerVars.origin = origin;
      const player = new api.Player(element, {
        videoId: initial.videoId,
        width: '100%', height: '100%',
        playerVars,
        events: {
          onReady: event => {
            if (disposed) return;
            readyRef.current = true;
            playerRef.current = event.target;
            const current = propsRef.current;
            activeSelectionRef.current = current.selectionKey;
            if (current.autoplay) event.target.loadVideoById({ videoId: current.videoId, startSeconds: current.startSeconds });
            else event.target.cueVideoById({ videoId: current.videoId, startSeconds: current.startSeconds });
            event.target.setVolume(current.volume);
            current.onReady();
          },
          onStateChange: event => {
            if (disposed) return;
            const activeId = playerRef.current?.getVideoData()?.video_id ?? '';
            propsRef.current.onStatus(event.data, activeId);
            const video = playerRef.current?.getVideoData();
            if (video?.title && video.video_id) propsRef.current.onTitle(video.video_id, video.title);
          },
          onError: event => { if (!disposed) propsRef.current.onError(youtubeErrorMessage(event.data)); },
        },
      });
      playerRef.current = player;
    }).catch(error => { if (!disposed) propsRef.current.onError(error instanceof Error ? error.message : String(error)); });
    return () => {
      disposed = true;
      readyRef.current = false;
      activeSelectionRef.current = '';
      try { playerRef.current?.destroy(); } catch { /* webview may already be gone */ }
      playerRef.current = null;
      mount.replaceChildren();
    };
  }, []);

  useEffect(() => {
    if (!readyRef.current || !playerRef.current || activeSelectionRef.current === props.selectionKey) return;
    activeSelectionRef.current = props.selectionKey;
    playerRef.current.loadVideoById({ videoId: props.videoId, startSeconds: props.startSeconds });
  }, [props.videoId, props.selectionKey]);

  useEffect(() => { if (readyRef.current) playerRef.current?.setVolume(props.volume); }, [props.volume]);

  return <div className="youtube-frame" ref={mountRef} aria-label="YouTube 영상 재생기" />;
});

export default YouTubeFrame;
