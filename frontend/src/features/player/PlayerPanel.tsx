import { Alert, Button, Card, Dropdown, Empty, Input, List, Modal, Select, Slider, Space, Switch, Typography, message } from 'antd';
import { useCallback, useEffect, useRef, useState } from 'react';
import { createPortal } from 'react-dom';

import { createPlaylistFromQueue, enqueueDownloads, getPlaybackState, listPlaylists, savePlaybackState, updatePlaylistFromQueue } from '../../lib/backend';
import { appendToQueue, canonicalVideoUrl, defaultPlaybackState, formatSeconds, makeShufflePool,
  moveQueueIndex, nextQueueIndex, parseYouTubeVideoUrl, removeFromQueue, reorderQueue, MAX_QUEUE_SIZE, playlistQueueChanged, linkPlaybackToPlaylist, activeVideo, playDirectVideo, addDirectVideoToQueue, resumeQueueIndex, clearPlaybackQueue } from './playerModel';
import type { PlaybackState, QueueVideo, RepeatMode } from './playerModel';
import YouTubeFrame from './YouTubeFrame';
import type { FrameHandle } from './YouTubeFrame';
import { toQueueVideos } from '../playlists/playlistModel';
import type { LocalPlaylist, PlaylistPlayRequest } from '../playlists/playlistModel';
import { buildQueueDownloadRequests, withPlaylistName } from '../downloads/downloadModel';
import type { DownloadMode, DownloadVideo } from '../downloads/downloadModel';

const { Text } = Typography;

type PlaybackIconName = 'previous' | 'play' | 'pause' | 'next' | 'volume' | 'muted' | 'download' | 'remove';

function PlaybackIcon({ name }: { name: PlaybackIconName }) {
  return (
    <svg className="player-control-icon" viewBox="0 0 24 24" width="20" height="20" aria-hidden="true" focusable="false" fill="currentColor">
      {name === 'previous' && <path d="M5 5h2v14H5zM19 5v14L8 12z" />}
      {name === 'play' && <path d="M8 4v16l13-8z" />}
      {name === 'pause' && <path d="M7 5h4v14H7zM14 5h4v14h-4z" />}
      {name === 'next' && <path d="M17 5h2v14h-2zM5 5v14l11-7z" />}
      {name === 'download' && <path d="M12 3v12m-5-5 5 5 5-5M4 16v4h16v-4" fill="none" stroke="currentColor" strokeWidth="1.7" strokeLinecap="round" strokeLinejoin="round" />}
      {name === 'remove' && <path d="m6 6 12 12M18 6 6 18" fill="none" stroke="currentColor" strokeWidth="1.7" strokeLinecap="round" />}
      {(name === 'volume' || name === 'muted') && <>
        <path d="M3 9h4l5-4v14l-5-4H3z" />
        {name === 'volume'
          ? <path d="M15 9a4 4 0 0 1 0 6m3-9a8 8 0 0 1 0 12" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" />
          : <path d="m16 9 5 6m0-6-5 6" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" />}
      </>}
    </svg>
  );
}
const REPEAT_OPTIONS: { label: string; value: RepeatMode }[] = [
  { label: '반복 없음', value: 'off' },
  { label: '한 곡 반복', value: 'one' },
  { label: '전체 반복', value: 'all' },
];

export default function PlayerPanel({ playRequest, onDownload, urlTarget, onPlaylistSaved, playlistRevision = 0, showDirectUrl = false }: { playRequest?: PlaylistPlayRequest | null; onDownload?: (videos: DownloadVideo[]) => void; urlTarget: HTMLDivElement | null; onPlaylistSaved: () => void; playlistRevision?: number; showDirectUrl?: boolean }) {
  const [state, setState] = useState<PlaybackState>(defaultPlaybackState);
  const [hydrated, setHydrated] = useState(false);
  const [url, setUrl] = useState('');
  const [inputError, setInputError] = useState('');
  const [saveVideos, setSaveVideos] = useState<QueueVideo[] | null>(null);
  const [saveName, setSaveName] = useState('');
  const [saveError, setSaveError] = useState('');
  const [saving, setSaving] = useState(false);
  const savingRef = useRef(false);
  const [sourcePlaylist, setSourcePlaylist] = useState<LocalPlaylist | null>(null);
  const [sourceError, setSourceError] = useState('');
  const [updateError, setUpdateError] = useState('');
  const queueSession = useRef(0);
  const [batchDownloading, setBatchDownloading] = useState(false);
  const [batchDownloadError, setBatchDownloadError] = useState('');
  const batchDownloadingRef = useRef(false);
  const [playerError, setPlayerError] = useState('');
  const [storageError, setStorageError] = useState('');
  const [status, setStatus] = useState(-1);
  const [ready, setReady] = useState(false);
  const [autoPlayNew, setAutoPlayNew] = useState(false);
  const [loadNonce, setLoadNonce] = useState(0);
  const handledRequestRef = useRef<number | null>(null);
  const [currentTime, setCurrentTime] = useState(0);
  const [duration, setDuration] = useState(0);
  const playerRef = useRef<FrameHandle>(null);
  const stateRef = useRef(state);
  const hydratedRef = useRef(false);
  const shufflePoolRef = useRef<number[]>([]);
  const historyRef = useRef<number[]>([]);
  const draggedQueueIndex = useRef<number | null>(null);
  const [queueDropIndex, setQueueDropIndex] = useState<number | null>(null);
  const lastRecordedSecond = useRef(-1);
  const saveChainRef = useRef<Promise<void>>(Promise.resolve());

  const update = useCallback((next: PlaybackState) => {
    stateRef.current = next;
    setState(next);
  }, []);

  const queueSave = useCallback((next: PlaybackState) => {
    saveChainRef.current = saveChainRef.current.catch(() => undefined).then(() => savePlaybackState(next));
    void saveChainRef.current.catch(error => setStorageError(error instanceof Error ? error.message : String(error)));
  }, []);

  useEffect(() => {
    let disposed = false;
    getPlaybackState().then(saved => {
      if (disposed) return;
      const safe = saved.queue?.length ? saved : { ...saved, queue: [], currentIndex: -1, positionSeconds: saved.directVideo ? saved.positionSeconds : 0 };
      update(safe);
      shufflePoolRef.current = makeShufflePool(safe.queue.length, safe.currentIndex);
      setCurrentTime(safe.positionSeconds);
      hydratedRef.current = true;
      setHydrated(true);
    }).catch(error => {
      if (disposed) return;
      setStorageError(error instanceof Error ? error.message : String(error));
      hydratedRef.current = true;
      setHydrated(true);
    });
    return () => { disposed = true; };
  }, [update]);

  // Keep the queue independent until the user explicitly saves to its linked local list.
  useEffect(() => {
    if (!hydrated || !playRequest || handledRequestRef.current === playRequest.token || !playRequest.videos.length) return;
    handledRequestRef.current = playRequest.token;
    queueSession.current++;
    setSaveVideos(null);
    setUpdateError('');
    const previous = stateRef.current;
    const next: PlaybackState = {
      ...previous, directVideo: undefined, queue: playRequest.videos, sourcePlaylistId: playRequest.playlistId,
      currentIndex: Math.max(0, Math.min(playRequest.startIndex, playRequest.videos.length - 1)),
      positionSeconds: 0,
    };
    historyRef.current = [];
    shufflePoolRef.current = makeShufflePool(next.queue.length, next.currentIndex);
    lastRecordedSecond.current = -1;
    setAutoPlayNew(true);
    setLoadNonce(value => value + 1);
    setStatus(-1); setCurrentTime(0); setDuration(0); setPlayerError('');
    update(next);
  }, [hydrated, playRequest, update]);

  useEffect(() => {
    if (!hydrated) return;
    const id = state.sourcePlaylistId;
    setSourceError('');
    if (!id) {
      setSourcePlaylist(null);
      return;
    }
    let disposed = false;
    listPlaylists().then(lists => {
      if (disposed || stateRef.current.sourcePlaylistId !== id) return;
      const source = lists.find(item => item.id === id) ?? null;
      setSourcePlaylist(source);
      // A removed local playlist becomes an independent queue; never write to another ID.
      if (!source) update({ ...stateRef.current, sourcePlaylistId: undefined });
    }).catch(error => {
      if (!disposed) setSourceError(error instanceof Error ? error.message : String(error));
    });
    return () => { disposed = true; };
  }, [hydrated, state.sourcePlaylistId, playlistRevision, update]);

  useEffect(() => {
    if (!hydrated) return;
    const timer = window.setTimeout(() => queueSave(state), 650);
    return () => window.clearTimeout(timer);
  }, [state, hydrated, queueSave]);

  // Preserve the timestamp if the persistent player is unmounted.
  useEffect(() => () => {
    if (!hydratedRef.current) return;
    const position = playerRef.current?.currentTime() ?? stateRef.current.positionSeconds;
    queueSave({ ...stateRef.current, positionSeconds: Math.max(0, position) });
  }, [queueSave]);

  useEffect(() => {
    if (!ready || !activeVideo(state)) return;
    const timer = window.setInterval(() => {
      const position = playerRef.current?.currentTime() ?? 0;
      const total = playerRef.current?.duration() ?? 0;
      if (Number.isFinite(position) && position >= 0) {
        setCurrentTime(position);
        const slot = Math.floor(position / 5);
        if (status === 1 && slot !== lastRecordedSecond.current) {
          lastRecordedSecond.current = slot;
          update({ ...stateRef.current, positionSeconds: position });
        }
      }
      if (Number.isFinite(total) && total >= 0) setDuration(total);
    }, 1000);
    return () => window.clearInterval(timer);
  }, [ready, state.currentIndex, state.directVideo?.id, status, update]);

  const select = (index: number, backtrack = true) => {
    const current = stateRef.current;
    if (index < 0 || index >= current.queue.length) return;
    if (!current.directVideo && current.currentIndex === index) {
      playerRef.current?.seek(0);
      playerRef.current?.play();
      return;
    }
    if (backtrack && !current.directVideo && current.currentIndex >= 0 && current.currentIndex !== index) historyRef.current.push(current.currentIndex);
    setLoadNonce(value => value + 1);
    lastRecordedSecond.current = -1;
    setPlayerError('');
    setCurrentTime(0);
    setDuration(0);
    update({ ...current, directVideo: undefined, currentIndex: index, positionSeconds: 0 });
  };

  const handleNext = (automatic: boolean) => {
    const current = stateRef.current;
    if (current.directVideo) {
      if (automatic && current.repeatMode === 'one') {
        playerRef.current?.seek(0);
        playerRef.current?.play();
        return;
      }
      const index = resumeQueueIndex(current);
      if (index >= 0) select(index, false);
      else if (!automatic) message.info('재생목록에 영상이 없습니다.');
      return;
    }
    const next = nextQueueIndex(current, shufflePoolRef.current, automatic);
    if (next.index === -1) {
      if (!automatic) message.info('다음 영상이 없습니다.');
      return;
    }
    if (next.index === current.currentIndex) {
      playerRef.current?.seek(0);
      playerRef.current?.play();
      return;
    }
    shufflePoolRef.current = next.pool;
    select(next.index);
  };

  const handlePrevious = () => {
    if (currentTime > 3) {
      playerRef.current?.seek(0);
      setCurrentTime(0);
      return;
    }
    const current = stateRef.current;
    if (current.directVideo) {
      const index = resumeQueueIndex(current);
      if (index >= 0) select(index, false);
      else { playerRef.current?.seek(0); setCurrentTime(0); }
      return;
    }
    const previous = current.shuffle && historyRef.current.length
      ? historyRef.current.pop()! : current.currentIndex > 0
        ? current.currentIndex - 1 : current.repeatMode === 'all' ? current.queue.length - 1 : current.currentIndex;
    select(previous, false);
    shufflePoolRef.current = makeShufflePool(current.queue.length, previous);
  };

  const handleURL = (direct = false) => {
    try {
      const video = parseYouTubeVideoUrl(url);
      const next = direct ? playDirectVideo(stateRef.current, video) : appendToQueue(stateRef.current, video);
      setLoadNonce(value => value + 1);
      update(next);
      historyRef.current = [];
      shufflePoolRef.current = makeShufflePool(next.queue.length, next.currentIndex);
      setInputError('');
      setPlayerError('');
      setAutoPlayNew(true);
      setUrl('');
      setCurrentTime(0);
      setDuration(0);
      setStatus(-1);
    } catch (error) {
      setInputError(error instanceof Error ? error.message : String(error));
    }
  };

  const addCurrentVideo = () => {
    try {
      const current = stateRef.current;
      if (!current.directVideo || current.queue.some(item => item.id === current.directVideo?.id)) return;
      const position = playerRef.current?.currentTime() ?? current.positionSeconds;
      const next = addDirectVideoToQueue({ ...current, positionSeconds: Number.isFinite(position) ? Math.max(0, position) : current.positionSeconds });
      update(next);
      queueSave(next);
      historyRef.current = [];
      shufflePoolRef.current = makeShufflePool(next.queue.length, next.currentIndex);
      message.success('재생목록에 영상을 추가했습니다.');
    } catch (error) {
      message.error(error instanceof Error ? error.message : String(error));
    }
  };

  const changeSelection = (index: number) => {
    historyRef.current = [];
    shufflePoolRef.current = makeShufflePool(stateRef.current.queue.length, index);
    select(index, false);
  };

  const remove = (index: number) => {
    const wasCurrent = !stateRef.current.directVideo && index === stateRef.current.currentIndex;
    const next = removeFromQueue(stateRef.current, index);
    update(next);
    historyRef.current = [];
    shufflePoolRef.current = makeShufflePool(next.queue.length, next.currentIndex);
    if (wasCurrent) {
      setLoadNonce(value => value + 1);
      setCurrentTime(0);
      setDuration(0);
      if (!next.queue.length) setReady(false);
    }
  };

  const moveQueueItem = (from: number, to: number) => {
    const previous = stateRef.current;
    const next = reorderQueue(previous, from, to);
    if (next === previous) return;
    // Keep the active selection, shuffle progress and previous-video history intact.
    historyRef.current = historyRef.current.map(index => moveQueueIndex(index, from, to));
    shufflePoolRef.current = shufflePoolRef.current.map(index => moveQueueIndex(index, from, to));
    update(next);
  };

  const clearQueueDrag = () => {
    draggedQueueIndex.current = null;
    setQueueDropIndex(null);
  };

  const handleStatus = (code: number, eventVideoId: string) => {
    const active = activeVideo(stateRef.current);
    if (active && eventVideoId && active.id !== eventVideoId) return;
    setStatus(code);
    if (code === 0) handleNext(true);
    if (code === 2) {
      const position = playerRef.current?.currentTime() ?? 0;
      update({ ...stateRef.current, positionSeconds: position });
    }
  };

  const handleTitle = (videoId: string, title: string) => {
    const current = stateRef.current;
    const clean = title.trim();
    if (!clean || [...clean].length > 200) return;
    if (current.directVideo) {
      if (current.directVideo.id === videoId && current.directVideo.title !== clean) {
        update({ ...current, directVideo: { ...current.directVideo, title: clean } });
      }
      return;
    }
    const i = current.currentIndex;
    if (i < 0 || current.queue[i]?.id !== videoId || current.queue[i]?.title === clean) return;
    update({ ...current, queue: current.queue.map((video, index) => index === i ? { ...video, title: title.trim() } : video) });
  };

  const handleVolume = (volume: number) => {
    update({ ...stateRef.current, volume });
    playerRef.current?.setVolume(volume);
  };

  const linked = !!state.sourcePlaylistId;
  const activeSource = sourcePlaylist?.id === state.sourcePlaylistId ? sourcePlaylist : null;
  const changed = !!activeSource && playlistQueueChanged(state.queue, toQueueVideos(activeSource));

  const saveExistingQueue = async () => {
    const id = stateRef.current.sourcePlaylistId;
    if (!id || !activeSource || !changed || savingRef.current) return;
    const session = queueSession.current;
    const videos = stateRef.current.queue.map(video => ({ ...video }));
    savingRef.current = true;
    setSaving(true);
    setUpdateError('');
    try {
      const saved = await updatePlaylistFromQueue(id, videos);
      if (session === queueSession.current && stateRef.current.sourcePlaylistId === id) setSourcePlaylist(saved);
      onPlaylistSaved();
      message.success(`재생목록 '${saved.name}'을 업데이트했습니다.`);
    } catch (error) {
      if (session === queueSession.current) setUpdateError(error instanceof Error ? error.message : String(error));
    } finally {
      savingRef.current = false;
      setSaving(false);
    }
  };

  const openSaveAs = () => {
    if (savingRef.current || !stateRef.current.queue.length) return;
    setSaveName(''); setSaveError(''); setSaveVideos(stateRef.current.queue.map(video => ({ ...video })));
  };

  const saveQueue = async () => {
    if (!saveVideos?.length || !saveName.trim() || savingRef.current) return;
    const session = queueSession.current;
    savingRef.current = true;
    setSaving(true);
    setSaveError('');
    try {
      const saved = await createPlaylistFromQueue(saveName.trim(), saveVideos);
      if (session === queueSession.current) {
        const next = linkPlaybackToPlaylist(stateRef.current, saved.id);
        setSourcePlaylist(saved);
        update(next);
        queueSave(next);
        setSaveVideos(null);
        setUpdateError('');
      }
      onPlaylistSaved();
      message.success(`재생목록 '${saved.name}'에 영상 ${saved.items.length}개를 저장했습니다.`);
    } catch (error) {
      if (session === queueSession.current) setSaveError(error instanceof Error ? error.message : String(error));
    } finally {
      savingRef.current = false;
      setSaving(false);
    }
  };

  // Resolve the actual linked list, not the currently selected list in the sidebar.
  const resolveDownloadVideos = async (videos: QueueVideo[], playlistId?: number) => {
    const name = playlistId ? (await listPlaylists()).find(list => list.id === playlistId)?.name : undefined;
    return withPlaylistName(videos, name);
  };
  const downloadVideo = async (video: QueueVideo, direct = false) => {
    try {
      onDownload?.(await resolveDownloadVideos([video], direct ? undefined : stateRef.current.sourcePlaylistId));
    } catch (error) {
      message.error(error instanceof Error ? error.message : String(error));
    }
  };
  const downloadQueue = async (mode: DownloadMode) => {
    if (!hydratedRef.current || batchDownloadingRef.current || !stateRef.current.queue.length) return;
    batchDownloadingRef.current = true;
    setBatchDownloading(true);
    setBatchDownloadError('');
    try {
      const { queue, sourcePlaylistId } = stateRef.current;
      const videos = mode === 'mp3' ? await resolveDownloadVideos(queue, sourcePlaylistId) : queue;
      const requests = buildQueueDownloadRequests(videos, mode);
      const tasks = await enqueueDownloads(requests);
      message.success(`${mode === 'video' ? 'VOD' : 'MP3'} 다운로드 ${tasks.length}개를 등록했습니다. 다운로드 메뉴에서 확인할 수 있습니다.`);
    } catch (error) {
      setBatchDownloadError(error instanceof Error ? error.message : String(error));
    } finally {
      batchDownloadingRef.current = false;
      setBatchDownloading(false);
    }
  };

  const current = activeVideo(state);
  const canAddCurrent = !!state.directVideo && !state.queue.some(item => item.id === current?.id);
  const urlControl = (direct: boolean) => <>
    <Space.Compact className={`player-url-control${direct ? ' player-direct-url-control' : ''}`} block>
      <Input value={url} onChange={event => setUrl(event.target.value)} onPressEnter={() => { if (hydrated) handleURL(direct); }}
        disabled={!hydrated} aria-label="YouTube 영상 URL" placeholder="https://www.youtube.com/watch?v=..." />
      <Button type="primary" onClick={() => handleURL(direct)} disabled={!hydrated || !url.trim()}>{direct ? '재생' : '영상 추가·재생'}</Button>
    </Space.Compact>
    {inputError ? <Alert className="player-alert" showIcon type="warning" message={inputError} /> : null}
  </>;
  return (
    <div className="player-layout">
      {urlTarget && !showDirectUrl ? createPortal(urlControl(false), urlTarget) : null}
      <section className="player-current-region" aria-label="현재 재생 중">
        <Card className="content-card player-card">
          {showDirectUrl ? urlControl(true) : null}
          {storageError ? <Alert className="player-alert" showIcon type="error" message="재생 상태 저장소 오류" description={storageError} /> : null}
          {playerError ? <Alert className="player-alert" showIcon type="error" message="영상 재생에 실패했습니다" description={playerError} /> : null}
          {!hydrated ? <div className="player-empty"><Text type="secondary">마지막 재생 상태를 불러오는 중입니다.</Text></div> : null}
          {hydrated && !current ? <div className="player-empty"><Empty description="YouTube 영상 주소를 입력하여 재생을 시작해 주세요." /></div> : null}
          {hydrated && current ? (
            <>
              <div className="player-video-shell">
                <YouTubeFrame ref={playerRef} videoId={current.id} selectionKey={`${loadNonce}:${current.id}`} autoplay={autoPlayNew} startSeconds={state.positionSeconds}
                  volume={state.volume} onStatus={handleStatus} onError={setPlayerError}
                  onTitle={handleTitle} onReady={() => setReady(true)} />
              </div>
              <div className="player-video-details">
                <Text strong className="player-video-title">{current.title === current.id ? `영상 ${current.id}` : current.title}</Text>
                <Space wrap>
                  {canAddCurrent ? <Button size="small" type="primary" onClick={addCurrentVideo} disabled={state.queue.length >= MAX_QUEUE_SIZE}
                    title={state.queue.length >= MAX_QUEUE_SIZE ? '재생목록에 최대 500개까지 추가할 수 있습니다.' : undefined}>재생목록에 추가</Button> : null}
                  <Button size="small" onClick={() => void downloadVideo(current, !!state.directVideo)}>이 영상 다운로드</Button>
                  <a href={canonicalVideoUrl(current.id)} target="_blank" rel="noreferrer">YouTube에서 보기</a>
                </Space>
              </div>
              <div className="player-timeline">
                <Text type="secondary">{formatSeconds(currentTime)}</Text>
                <Slider value={Math.min(currentTime, Math.max(duration, 0))} min={0} max={Math.max(duration, 1)}
                  disabled={!ready || duration <= 0} tooltip={{ formatter: value => formatSeconds(value ?? 0) }}
                  onChange={time => { playerRef.current?.seek(time); setCurrentTime(time); }}
                  onChangeComplete={time => update({ ...stateRef.current, positionSeconds: time })} />
                <Text type="secondary">{formatSeconds(duration)}</Text>
              </div>
              <div className="player-controls">
                <Space size={6} className="player-transport">
                  <Button icon={<PlaybackIcon name="previous" />} title="이전" aria-label="이전 영상" onClick={handlePrevious} disabled={!ready} />
                  <Button type="primary" icon={<PlaybackIcon name={status === 1 ? 'pause' : 'play'} />}
                    title={status === 1 ? '일시정지' : '재생'} aria-label={status === 1 ? '일시정지' : '재생'}
                    disabled={!ready} onClick={() => status === 1 ? playerRef.current?.pause() : playerRef.current?.play()} />
                  <Button icon={<PlaybackIcon name="next" />} title="다음" aria-label="다음 영상" onClick={() => handleNext(false)} disabled={!ready} />
                </Space>
                <div className="player-volume">
                  <span className="player-volume-icon" title={`볼륨 ${state.volume}%`}><PlaybackIcon name={state.volume === 0 ? 'muted' : 'volume'} /></span>
                  <Slider min={0} max={100} value={state.volume} onChange={handleVolume} aria-label="볼륨" />
                </div>
              </div>
            </>
          ) : null}
        </Card>
      </section>
      <aside className="player-queue-region" aria-label="재생목록">
        <Card title={<div className="player-queue-heading">재생목록 <span className="player-queue-count">{state.queue.length}</span></div>} className="content-card player-queue-card"
          extra={<Space size={2} className="player-queue-header-actions">
            <Dropdown trigger={['click']} disabled={!hydrated || !state.queue.length || batchDownloading}
              menu={{
                items: [
                  { key: 'video', label: 'VOD 다운로드 (MP4)' },
                  { key: 'mp3', label: 'MP3 다운로드' },
                ],
                onClick: ({key}) => { if (key === 'video' || key === 'mp3') void downloadQueue(key); },
              }}>
              <Button size="small" type="text" className="player-queue-download-all"
                loading={batchDownloading}
                disabled={!hydrated || !state.queue.length || batchDownloading} aria-label="전체 다운로드 형식 선택"
                title="전체 영상 다운로드 형식 선택">
                전체 다운로드
                <svg className="player-queue-dropdown-arrow" viewBox="0 0 16 16" width="12" height="12" aria-hidden="true" focusable="false">
                  <path d="m4 6 4 4 4-4" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round" />
                </svg>
              </Button>
            </Dropdown>
            <Button size="small" type="text" className="player-queue-save"
              disabled={!hydrated || saving || (linked ? !changed || !!sourceError : !state.queue.length)}
              onClick={() => linked ? void saveExistingQueue() : openSaveAs()}>목록 저장</Button>
            {linked ? <Button size="small" type="text" className="player-queue-save-as"
              disabled={!hydrated || saving || !state.queue.length} onClick={openSaveAs}>새 목록으로 저장</Button>
            : <Button size="small" type="text" className="player-queue-clear" disabled={!state.queue.length || saving} onClick={() => {
              queueSession.current++;
              const next = clearPlaybackQueue(stateRef.current);
              update(next);
              historyRef.current = []; shufflePoolRef.current = [];
              if (!next.directVideo) { setReady(false); setPlayerError(''); setStatus(-1); }
            }}>전체 비우기</Button>}</Space>}>
          {linked ? <div className="player-queue-source">
            <Text strong ellipsis={{ tooltip: activeSource?.name }}>{activeSource?.name ?? '저장된 재생목록'}</Text>
            {changed ? <Text type="secondary" className="player-queue-unsaved">저장되지 않은 변경사항</Text> : null}
          </div> : null}
          {sourceError || updateError ? <Alert className="player-queue-batch-error" type="error" showIcon message={sourceError || updateError} /> : null}
          {batchDownloadError ? <Alert className="player-queue-batch-error" type="error" showIcon closable message={batchDownloadError} onClose={() => setBatchDownloadError('')} /> : null}
          <div className="player-modes" role="group" aria-label="재생목록 재생 설정">
            <div className="player-repeat-control">
              <Text type="secondary">반복 재생</Text>
              <Select<RepeatMode> aria-label="반복 재생" size="small" value={state.repeatMode} options={REPEAT_OPTIONS}
                onChange={value => update({ ...stateRef.current, repeatMode: value })} />
            </div>
            <div className="player-shuffle-control">
              <Text type="secondary">셔플</Text>
              <Switch size="small" aria-label="셔플" checked={state.shuffle} onChange={enabled => {
                shufflePoolRef.current = makeShufflePool(stateRef.current.queue.length, stateRef.current.currentIndex);
                historyRef.current = [];
                update({ ...stateRef.current, shuffle: enabled });
              }} />
            </div>
          </div>
          <List className="player-queue-list" split={false} dataSource={state.queue} locale={{ emptyText: '재생 대기 중인 영상이 없습니다.' }}
            renderItem={(video, index) => {
              const isCurrent = !state.directVideo && state.currentIndex === index;
              const title = !video.title || video.title === video.id ? `제목 미확인 영상 ${index + 1}` : video.title;
              return (
                <List.Item className={`player-queue-item ${isCurrent ? 'is-current' : ''}`}
                  style={queueDropIndex === index ? {outline:'2px solid #4a72cb', outlineOffset:-2} : undefined}
                  onDragOver={event => {
                    if (draggedQueueIndex.current === null) return;
                    event.preventDefault();
                    event.dataTransfer.dropEffect = 'move';
                    setQueueDropIndex(index === draggedQueueIndex.current ? null : index);
                  }}
                  onDrop={event => {
                    const from = draggedQueueIndex.current;
                    if (from === null) return;
                    event.preventDefault();
                    clearQueueDrag();
                    moveQueueItem(from, index);
                  }}>
                  <Button type="text" size="small" draggable={hydrated && state.queue.length > 1}
                    disabled={!hydrated || state.queue.length < 2}
                    title="드래그 또는 방향키(↑/↓)로 순서 변경" aria-label={`${title} 순서 변경`}
                    style={{cursor:state.queue.length > 1 ? 'grab' : 'default', flexShrink:0, paddingInline:2}}
                    onDragStart={event => {
                      draggedQueueIndex.current = index;
                      event.dataTransfer.effectAllowed = 'move';
                      event.dataTransfer.setData('text/plain', String(index));
                    }}
                    onDragEnd={clearQueueDrag}
                    onKeyDown={event => {
                      if (event.key !== 'ArrowUp' && event.key !== 'ArrowDown') return;
                      event.preventDefault();
                      moveQueueItem(index, index + (event.key === 'ArrowUp' ? -1 : 1));
                    }}>⋮⋮</Button>
                  <Button type="text" className="player-queue-play"
                    icon={<PlaybackIcon name="play" />} title={isCurrent ? '처음부터 재생' : '재생'}
                    aria-label={`${title} ${isCurrent ? '처음부터 재생' : '재생'}`} onClick={() => changeSelection(index)} />
                  <div className="player-queue-video">
                    <Text className="player-queue-title" title={title}>{title}</Text>
                    {isCurrent ? <span className="player-queue-status"><span className="player-queue-status-dot" />{status === 1 ? '재생 중' : '선택됨'}</span> : null}
                  </div>
                  <div className="player-queue-item-actions">
                    <Button type="text" size="small" className="player-queue-action" icon={<PlaybackIcon name="download" />}
                      title="다운로드" aria-label={`${title} 다운로드`} onClick={() => void downloadVideo(video)} />
                    <Button type="text" size="small" danger className="player-queue-action" icon={<PlaybackIcon name="remove" />}
                      title="제거" aria-label={`${title} 제거`} onClick={() => remove(index)} />
                  </div>
                </List.Item>
              );
            }} />
        </Card>
      </aside>
      <Modal title="새 목록으로 저장" open={saveVideos !== null} okText="저장" cancelText="취소"
        onCancel={() => { if (!savingRef.current) setSaveVideos(null); }}
        onOk={() => void saveQueue()} confirmLoading={saving} closable={!saving} maskClosable={!saving}
        cancelButtonProps={{disabled:saving}} okButtonProps={{disabled:!saveName.trim() || saving}}>
        <Text type="secondary">현재 순서대로 영상 {new Set(saveVideos?.map(video => video.id) ?? []).size}개를 새 로컬 플레이리스트에 저장합니다. 중복 영상은 제외됩니다.</Text>
        <Input className="player-save-name" autoFocus value={saveName} maxLength={100} disabled={saving}
          aria-label="저장할 재생목록 이름" placeholder="재생목록 이름"
          onChange={event => setSaveName(event.target.value)} onPressEnter={() => void saveQueue()} />
        {saveError ? <Alert type="error" showIcon message={saveError} /> : null}
      </Modal>
    </div>
  );
}
