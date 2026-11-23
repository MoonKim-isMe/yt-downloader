import { Alert, Button, Card, Empty, Input, List, Select, Slider, Space, Switch, Tag, Typography, message } from 'antd';
import { useCallback, useEffect, useRef, useState } from 'react';

import { getPlaybackState, savePlaybackState } from '../../lib/backend';
import { appendToQueue, canonicalVideoUrl, defaultPlaybackState, formatSeconds, makeShufflePool,
  nextQueueIndex, parseYouTubeVideoUrl, removeFromQueue } from './playerModel';
import type { PlaybackState, QueueVideo, RepeatMode } from './playerModel';
import YouTubeFrame from './YouTubeFrame';
import type { FrameHandle } from './YouTubeFrame';
import type { PlaylistPlayRequest } from '../playlists/playlistModel';

const { Text, Title } = Typography;
const REPEAT_OPTIONS: { label: string; value: RepeatMode }[] = [
  { label: '반복 없음', value: 'off' },
  { label: '한 곡 반복', value: 'one' },
  { label: '전체 반복', value: 'all' },
];

export default function PlayerPanel({ playRequest, onDownload }: { playRequest?: PlaylistPlayRequest | null; onDownload?: (videos: QueueVideo[]) => void }) {
  const [state, setState] = useState<PlaybackState>(defaultPlaybackState);
  const [hydrated, setHydrated] = useState(false);
  const [url, setUrl] = useState('');
  const [inputError, setInputError] = useState('');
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
      const safe = saved.queue?.length ? saved : { ...saved, queue: [], currentIndex: -1, positionSeconds: 0 };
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

  // Loading a saved list replaces only the temporary queue; playlist contents remain independent.
  useEffect(() => {
    if (!hydrated || !playRequest || handledRequestRef.current === playRequest.token || !playRequest.videos.length) return;
    handledRequestRef.current = playRequest.token;
    const previous = stateRef.current;
    const next: PlaybackState = {
      ...previous, queue: playRequest.videos,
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
    const timer = window.setTimeout(() => queueSave(state), 650);
    return () => window.clearTimeout(timer);
  }, [state, hydrated, queueSave]);

  // Preserve the current timestamp when navigating to a different app section.
  useEffect(() => () => {
    if (!hydratedRef.current) return;
    const position = playerRef.current?.currentTime() ?? stateRef.current.positionSeconds;
    queueSave({ ...stateRef.current, positionSeconds: Math.max(0, position) });
  }, [queueSave]);

  useEffect(() => {
    if (!ready || state.currentIndex < 0) return;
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
  }, [ready, state.currentIndex, status, update]);

  const select = (index: number, backtrack = true) => {
    const current = stateRef.current;
    if (index < 0 || index >= current.queue.length) return;
    if (current.currentIndex === index) {
      playerRef.current?.seek(0);
      playerRef.current?.play();
      return;
    }
    if (backtrack && current.currentIndex !== index) historyRef.current.push(current.currentIndex);
    lastRecordedSecond.current = -1;
    setPlayerError('');
    setCurrentTime(0);
    setDuration(0);
    update({ ...current, currentIndex: index, positionSeconds: 0 });
  };

  const handleNext = (automatic: boolean) => {
    const current = stateRef.current;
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
    const previous = current.shuffle && historyRef.current.length
      ? historyRef.current.pop()! : current.currentIndex > 0
        ? current.currentIndex - 1 : current.repeatMode === 'all' ? current.queue.length - 1 : current.currentIndex;
    select(previous, false);
    shufflePoolRef.current = makeShufflePool(current.queue.length, previous);
  };

  const handleURL = () => {
    try {
      const video = parseYouTubeVideoUrl(url);
      const next = appendToQueue(stateRef.current, video);
      update(next);
      historyRef.current = [];
      shufflePoolRef.current = makeShufflePool(next.queue.length, next.currentIndex);
      setInputError('');
      setPlayerError('');
      setAutoPlayNew(true);
      setUrl('');
      setCurrentTime(0);
      setDuration(0);
    } catch (error) {
      setInputError(error instanceof Error ? error.message : String(error));
    }
  };

  const changeSelection = (index: number) => {
    historyRef.current = [];
    shufflePoolRef.current = makeShufflePool(stateRef.current.queue.length, index);
    select(index, false);
  };

  const remove = (index: number) => {
    const wasCurrent = index === stateRef.current.currentIndex;
    const next = removeFromQueue(stateRef.current, index);
    update(next);
    historyRef.current = [];
    shufflePoolRef.current = makeShufflePool(next.queue.length, next.currentIndex);
    if (wasCurrent) {
      setCurrentTime(0);
      setDuration(0);
      if (!next.queue.length) setReady(false);
    }
  };

  const handleStatus = (code: number, eventVideoId: string) => {
    const active = stateRef.current.queue[stateRef.current.currentIndex];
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
    const i = current.currentIndex;
    if (i < 0 || current.queue[i]?.id !== videoId || !title.trim() || current.queue[i]?.title === title || title.length > 200) return;
    update({ ...current, queue: current.queue.map((video, index) => index === i ? { ...video, title: title.trim() } : video) });
  };

  const handleVolume = (volume: number) => {
    update({ ...stateRef.current, volume });
    playerRef.current?.setVolume(volume);
  };

  const current = state.queue[state.currentIndex];
  return (
    <div className="player-layout">
      <Card className="content-card player-card" title="YouTube 영상 플레이어">
        <Space.Compact className="player-url-control" block>
          <Input value={url} onChange={event => setUrl(event.target.value)} onPressEnter={handleURL}
            aria-label="YouTube 영상 URL" placeholder="https://www.youtube.com/watch?v=..." />
          <Button type="primary" onClick={handleURL} disabled={!url.trim()}>영상 추가·재생</Button>
        </Space.Compact>
        {inputError ? <Alert className="player-alert" showIcon type="warning" message={inputError} /> : null}
        {storageError ? <Alert className="player-alert" showIcon type="error" message="재생 상태 저장소 오류" description={storageError} /> : null}
        {playerError ? <Alert className="player-alert" showIcon type="error" message="영상 재생에 실패했습니다" description={playerError} /> : null}
        {!hydrated ? <div className="player-empty"><Text type="secondary">마지막 재생 상태를 불러오는 중입니다.</Text></div> : null}
        {hydrated && !current ? <div className="player-empty"><Empty description="YouTube 영상 주소를 입력하여 재생을 시작해 주세요." /></div> : null}
        {hydrated && current ? (
          <>
            <div className="player-video-shell">
              <YouTubeFrame ref={playerRef} videoId={current.id} selectionKey={`${loadNonce}:${state.currentIndex}:${current.id}`} autoplay={autoPlayNew} startSeconds={state.positionSeconds}
                volume={state.volume} onStatus={handleStatus} onError={setPlayerError}
                onTitle={handleTitle} onReady={() => setReady(true)} />
            </div>
            <div className="player-video-details">
              <Text strong className="player-video-title">{current.title === current.id ? `영상 ${current.id}` : current.title}</Text>
              <Space wrap><Button size="small" onClick={() => onDownload?.([current])}>이 영상 다운로드</Button><a href={canonicalVideoUrl(current.id)} target="_blank" rel="noreferrer">YouTube에서 보기</a></Space>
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
              <Space wrap>
                <Button onClick={handlePrevious} disabled={!ready}>이전</Button>
                <Button type="primary" disabled={!ready} onClick={() => status === 1 ? playerRef.current?.pause() : playerRef.current?.play()}>
                  {status === 1 ? '일시정지' : '재생'}
                </Button>
                <Button onClick={() => handleNext(false)} disabled={!ready}>다음</Button>
              </Space>
              <div className="player-volume"><Text type="secondary">볼륨</Text><Slider min={0} max={100} value={state.volume} onChange={handleVolume} aria-label="볼륨" /></div>
            </div>
          </>
        ) : null}
        <div className="player-modes">
          <Space wrap align="center">
            <Text>반복 재생</Text>
            <Select<RepeatMode> value={state.repeatMode} options={REPEAT_OPTIONS} style={{ width: 135 }}
              onChange={value => update({ ...stateRef.current, repeatMode: value })} />
            <Text>셔플</Text>
            <Switch checked={state.shuffle} onChange={enabled => {
              shufflePoolRef.current = makeShufflePool(stateRef.current.queue.length, stateRef.current.currentIndex);
              historyRef.current = [];
              update({ ...stateRef.current, shuffle: enabled });
            }} />
          </Space>
        </div>
      </Card>
      <Card title={`재생 큐 (${state.queue.length})`} className="content-card player-queue-card"
        extra={<Button size="small" disabled={!state.queue.length} onClick={() => {
          update({ ...stateRef.current, queue: [], currentIndex: -1, positionSeconds: 0 });
          historyRef.current = []; shufflePoolRef.current = [];
          setReady(false); setPlayerError(''); setStatus(-1);
        }}>전체 비우기</Button>}>
        <Text type="secondary" className="player-queue-note">이 목록은 임시 재생 큐입니다. 로컬 플레이리스트는 왼쪽 ‘플레이리스트’ 메뉴에서 관리할 수 있습니다.</Text>
        <List dataSource={state.queue} locale={{ emptyText: '재생 대기 중인 영상이 없습니다.' }}
          renderItem={(video, index) => (
            <List.Item className={`player-queue-item ${state.currentIndex === index ? 'is-current' : ''}`}
              actions={[
                <Button key="play" type="link" size="small" onClick={() => changeSelection(index)}>{state.currentIndex === index ? '선택됨' : '재생'}</Button>,
                <Button key="download" type="text" size="small" onClick={() => onDownload?.([video])}>다운로드</Button>,
                <Button key="remove" type="text" size="small" danger onClick={() => remove(index)}>제거</Button>,
              ]}>
              <List.Item.Meta title={<Space size={6}><Text ellipsis className="player-queue-title">{video.title === video.id ? `영상 ${video.id}` : video.title}</Text>{state.currentIndex === index ? <Tag color="processing">재생 중</Tag> : null}</Space>}
                description={<Text type="secondary" className="player-id">{video.id}</Text>} />
            </List.Item>
          )} />
      </Card>
    </div>
  );
}
