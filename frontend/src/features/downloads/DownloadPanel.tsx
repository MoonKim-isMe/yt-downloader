import { Alert, Button, Card, Checkbox, Empty, Input, List, Popconfirm, Progress, Select, Space, Tag, Typography, message } from 'antd';
import { useCallback, useEffect, useMemo, useRef, useState } from 'react';

import {
  cancelAllDownloads, cancelDownload, clearCompletedDownloads, enqueueDownloads, listDownloads, listPlaylists, retryDownload,
} from '../../lib/backend';
import { parseYouTubeVideoUrl } from '../player/playerModel';
import type { LocalPlaylist } from '../playlists/playlistModel';
import { appendUnique, buildRequests, formatBytes, parseSegment } from './downloadModel';
import type { DownloadMode, DownloadSelection, DownloadTask, DownloadVideo } from './downloadModel';

const { Text } = Typography;
const STATUS: Record<DownloadTask['status'], { text: string; color: string }> = {
  queued: {text:'대기',color:'default'}, running: {text:'진행',color:'processing'},
  completed: {text:'완료',color:'success'}, failed: {text:'실패',color:'error'},
  cancelled: {text:'취소',color:'warning'},
};
const errorText = (error: unknown) => error instanceof Error ? error.message : String(error);

export default function DownloadPanel({ selection, authenticationEnabled }: {
  selection?: DownloadSelection | null; authenticationEnabled: boolean;
}) {
  const [items, setItems] = useState<DownloadVideo[]>([]);
  const [inputURL, setInputURL] = useState('');
  const [playlists, setPlaylists] = useState<LocalPlaylist[]>([]);
  const [selectedPlaylistID, setSelectedPlaylistID] = useState<number | undefined>();
  const [selectedVideoIds, setSelectedVideoIds] = useState<string[]>([]);
  const [submitting, setSubmitting] = useState<DownloadMode | null>(null);
  const submitLock = useRef(false);
  const [useSegment, setUseSegment] = useState(false);
  const [start, setStart] = useState('00:00');
  const [end, setEnd] = useState('01:00');
  const [tasks, setTasks] = useState<DownloadTask[]>([]);
  const removedTaskIds = useRef(new Set<string>());
  const [loading, setLoading] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const playlist = playlists.find(item => item.id === selectedPlaylistID);
  const count = useMemo(() => ({
    queued: tasks.filter(t => t.status === 'queued').length,
    running: tasks.filter(t => t.status === 'running').length,
    completed: tasks.filter(t => t.status === 'completed').length,
    failed: tasks.filter(t => t.status === 'failed').length,
  }), [tasks]);

  const refresh = useCallback(async () => {
    const list = await listDownloads();
    setTasks(list.filter(task => !removedTaskIds.current.has(task.id)));
  }, []);

  useEffect(() => {
    let alive = true;
    setLoading(true);
    Promise.all([listDownloads(), listPlaylists()]).then(([jobs, lists]) => {
      if (!alive) return;
      setTasks(jobs.filter(task => !removedTaskIds.current.has(task.id)));setPlaylists(lists);
      if (lists.length) setSelectedPlaylistID(lists[0].id);
    }).catch(reason => { if (alive) setError(errorText(reason)); })
      .finally(() => {if (alive) setLoading(false);});
    const events = (window as Window & {runtime?: {EventsOn?: (name: string, callback: (task: DownloadTask) => void) => (() => void)}}).runtime;
    const cancelEvents = events?.EventsOn?.('download:task', (incoming: DownloadTask) => {
      if (!alive || !incoming?.id || removedTaskIds.current.has(incoming.id)) return;
      setTasks(prev => {
        const current = prev.find(t => t.id === incoming.id);
        if (current && current.revision > incoming.revision) return prev;
        return current ? prev.map(t => t.id === incoming.id ? incoming : t)
          : [incoming, ...prev];
      });
    });
    // Poll as a fallback in case events are missed while the view is unmounted.
    const timer = window.setInterval(() => void refresh().catch(() => undefined), 3000);
    return () => {alive=false;window.clearInterval(timer);cancelEvents?.();};
  }, [refresh]);

  useEffect(() => {
    if (!selection?.videos.length) return;
    setItems(previous => {
      try { return appendUnique(previous, selection.videos); }
      catch (reason) { setError(errorText(reason));return previous; }
    });
  }, [selection?.token]);

  const execute = async (action: () => Promise<void>, success?: string) => {
    setBusy(true);setError('');
    try { await action();if (success) message.success(success); }
    catch (reason) {setError(errorText(reason));}
    finally {setBusy(false);}
  };
  const clearCompleted = () => void execute(async () => {
    const ids = await clearCompletedDownloads();
    for (const id of ids) removedTaskIds.current.add(id);
    setTasks(previous => previous.filter(task => !removedTaskIds.current.has(task.id)));
    message.success(`완료된 다운로드 이력 ${ids.length}개를 삭제했습니다.`);
    await refresh();
  });
  const addURL = () => {
    try {setItems(previous => appendUnique(previous,[parseYouTubeVideoUrl(inputURL)]));setInputURL('');setError('');}
    catch (reason) {setError(errorText(reason));}
  };
  const appendPlaylist = () => {
    if (!playlist) return;
    const chosen = playlist.items.filter(item => selectedVideoIds.includes(item.videoId));
    try {setItems(previous => appendUnique(previous,chosen.map(item => ({id:item.videoId,title:item.title,playlistName:playlist.name}))));setError('');}
    catch (reason) {setError(errorText(reason));}
  };
  const submit = async (mode: DownloadMode) => {
    if (busy || submitLock.current || !items.length) return;
    submitLock.current = true;
    setSubmitting(mode);
    try {
      await execute(async () => {
        const segment = useSegment ? parseSegment(start,end) : undefined;
        const reqs = buildRequests(items,{mode,format:'mp4',segment});
        await enqueueDownloads(reqs);
        setItems([]);
        await refresh();
      },`${items.length}개의 ${mode==='video'?'VOD':'MP3'} 다운로드 작업을 등록했습니다.`);
    } finally {
      submitLock.current = false;
      setSubmitting(null);
    }
  };

  return <div className="download-layout">
    {error ? <Alert showIcon type="error" className="download-alert" message="다운로드 작업 오류" description={error} closable onClose={() => setError('')} /> : null}
    <div className="download-setup">
      <Card className="content-card" title="다운로드할 영상 선택">
        <Space.Compact block className="download-spacing">
          <Input aria-label="YouTube 영상 URL" placeholder="YouTube 영상 URL을 입력해 주세요" value={inputURL}
            disabled={busy} onChange={event => setInputURL(event.target.value)} onPressEnter={addURL} />
          <Button disabled={!inputURL.trim() || busy} onClick={addURL}>추가</Button>
        </Space.Compact>
        <Text type="secondary" className="download-subtitle">로컬 플레이리스트에서 여러 영상을 선택할 수도 있습니다.</Text>
        <Select aria-label="로컬 플레이리스트 선택" className="full-width" value={selectedPlaylistID}
          options={playlists.map(item => ({value:item.id,label:`${item.name} (${item.items.length}개)`}))}
          onChange={value => {setSelectedPlaylistID(value);setSelectedVideoIds([]);}} placeholder="로컬 플레이리스트 없음" />
        {playlist ? <>
          <Space className="download-selection-actions" wrap>
            <Button size="small" onClick={() => setSelectedVideoIds(playlist.items.map(item=>item.videoId))}>전체 선택</Button>
            <Button size="small" onClick={() => setSelectedVideoIds([])}>선택 해제</Button>
            <Button size="small" type="primary" disabled={!selectedVideoIds.length || busy} onClick={appendPlaylist}>선택한 {selectedVideoIds.length}개 추가</Button>
          </Space>
          <div className="download-playlist-scroll">
            {playlist.items.map(item => <div className="download-playlist-item" key={item.id}>
              <Checkbox checked={selectedVideoIds.includes(item.videoId)} onChange={event => setSelectedVideoIds(prev => event.target.checked ? [...prev,item.videoId] : prev.filter(id => id !== item.videoId))}>
                <Text ellipsis title={item.title}>{item.title}</Text>
              </Checkbox>
            </div>)}
          </div>
        </> : null}
      </Card>
      <Card className="content-card" title={`대기열에 추가할 영상 (${items.length})`}
        extra={<Space size={6}><Tag color={authenticationEnabled?'success':'default'}>{authenticationEnabled?'인증 사용':'인증 미사용'}</Tag><Button size="small" disabled={!items.length||busy} onClick={() => setItems([])}>비우기</Button></Space>}>
        {!items.length ? <Empty description="URL 또는 플레이리스트에서 영상을 추가해 주세요" /> :
          <List size="small" className="download-pending-list" dataSource={items} renderItem={item => <List.Item key={item.id}
            actions={[<Button key="remove" danger type="text" size="small" onClick={() => setItems(prev=>prev.filter(v=>v.id!==item.id))}>제거</Button>]}>
            <div className="download-title-wrap"><Text ellipsis title={item.title}>{item.title}</Text><Text type="secondary">{item.id}</Text></div>
          </List.Item>}/>
        }
        <div className="download-queue-footer">
          <Checkbox checked={useSegment} disabled={busy} onChange={event => setUseSegment(event.target.checked)}>구간 다운로드</Checkbox>
          {useSegment ? <Space className="download-segment-controls" wrap>
            <Input aria-label="구간 시작" placeholder="시작 MM:SS" value={start} disabled={busy} onChange={event=>setStart(event.target.value)} />
            <Input aria-label="구간 종료" placeholder="종료 MM:SS" value={end} disabled={busy} onChange={event=>setEnd(event.target.value)} />
            <Text type="secondary">구간 다운로드는 한 번에 한 영상만 지원합니다.</Text>
          </Space> : null}
          <div className="download-submit-actions">
            <Button type="primary" loading={submitting==='video'} disabled={!items.length || busy} onClick={() => void submit('video')}>VOD 다운로드</Button>
            <Button type="primary" loading={submitting==='mp3'} disabled={!items.length || busy} onClick={() => void submit('mp3')}>MP3 다운로드</Button>
          </div>
        </div>
      </Card>
    </div>
    <Card className="content-card" title="다운로드 작업 및 이력"
      extra={<Space wrap><Tag>대기 {count.queued}</Tag><Tag color="processing">진행 {count.running}</Tag><Tag color="success">완료 {count.completed}</Tag><Tag color="error">실패 {count.failed}</Tag>
        <Button size="small" loading={loading} onClick={() => void refresh().catch(reason => setError(errorText(reason)))}>새로고침</Button>
        <Popconfirm title="완료된 다운로드 이력을 삭제하시겠습니까?" description="다운로드한 파일은 삭제하지 않습니다."
          okText="삭제" cancelText="취소" disabled={busy || count.completed===0} onConfirm={clearCompleted}>
          <Button size="small" disabled={busy || count.completed===0}>완료 목록 삭제</Button>
        </Popconfirm>
        <Button size="small" danger disabled={busy||count.queued+count.running===0} onClick={() => void execute(async () => {await cancelAllDownloads();await refresh();},'대기 및 진행 중인 작업을 취소했습니다.')}>전체 취소</Button></Space>}>
      <List dataSource={tasks} pagination={{pageSize:12,showSizeChanger:false}} locale={{emptyText:'다운로드 이력이 없습니다.'}} renderItem={task => <List.Item key={task.id} className="download-task-row" actions={[
        ...(['running','queued'].includes(task.status) ? [<Button key="cancel" size="small" danger disabled={busy} onClick={() => void execute(async()=>{await cancelDownload(task.id);await refresh();})}>취소</Button>] : []),
        ...(['failed','cancelled'].includes(task.status) ? [<Button key="retry" size="small" disabled={busy} onClick={() => void execute(async()=>{await retryDownload(task.id);await refresh();},'재시도 작업을 등록했습니다.')}>재시도</Button>] : []),
      ]}>
        <div className="download-task-details">
          <Space wrap size={8}>
            <Tag color={STATUS[task.status]?.color}>{STATUS[task.status]?.text ?? task.status}</Tag>
            <Text strong ellipsis title={task.request.title}>{task.request.title||task.request.videoId}</Text>
            <Text type="secondary">{task.request.mode==='mp3'?'MP3':task.request.format?.toUpperCase()}</Text>
            {task.request.profileId ? <Tag>인증 사용</Tag> : null}
          </Space>
          {task.status==='running'?<div className="download-task-progress">
            <Progress percent={Math.round(task.progress.percent*10)/10} size="small" />
            <Text type="secondary">{formatBytes(task.progress.downloadedBytes)} / {task.progress.totalBytes ? formatBytes(task.progress.totalBytes):'크기 확인 중'} · {formatBytes(task.progress.speedBytes)}/s · ETA {task.progress.etaSeconds||'-'}초</Text>
          </div>:null}
          {task.finalPath ? <Text type="secondary" className="download-task-path" copyable={{text:task.finalPath}}>{task.finalPath}</Text>:null}
          {task.error ? <Text type="danger" className="download-task-error">{task.error}</Text>:null}
        </div>
      </List.Item>}/>
      <Alert type="info" showIcon className="download-notice" message="다운로드 권한을 보유한 영상만 이용해 주세요."
        description="로그인 필요·접근 거부·요청 제한은 별도로 표시하며, HLS 조각 전송 오류에만 제한적으로 다른 전송 방식을 시도합니다. 일부 콘텐츠는 다운로드할 수 없습니다." />
    </Card>
  </div>;
}
