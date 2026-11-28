import { Alert, Button, Card, Empty, Input, List, Modal, Space, Spin, Tag, Typography, message } from 'antd';
import { useCallback, useEffect, useMemo, useRef, useState } from 'react';

import {
  addPlaylistVideos, deletePlaylist, importYouTubePlaylist, listPlaylists,
  loadSelectedPlaylistId, previewYouTubePlaylist, removePlaylistVideo, renamePlaylist,
  reorderPlaylist, saveSelectedPlaylistId,
} from '../../lib/backend';
import { parseYouTubeVideoUrl } from '../player/playerModel';
import type { DownloadVideo } from '../downloads/downloadModel';
import type { LocalPlaylist, YouTubePlaylistPreview } from './playlistModel';
import RemotePlaylistExport from './RemotePlaylistExport';
import AccountIndexLabel from './AccountIndexLabel';
import { comparePlaylistSource, reorderItemIds } from './playlistModel';

const { Text, Title } = Typography;

type Props = { authenticationEnabled?: boolean; revision?: number; onChanged?: () => void; onPlay: (playlist: LocalPlaylist, index: number) => void; onDownload?: (videos: DownloadVideo[]) => void };
type EditorMode = 'rename' | null;

function errorText(error: unknown) { return error instanceof Error ? error.message : String(error); }

export default function PlaylistPanel({ onPlay, onDownload, revision = 0, onChanged, authenticationEnabled = false }: Props) {
  const [exportSource, setExportSource] = useState<LocalPlaylist | null>(null);
  const [lists, setLists] = useState<LocalPlaylist[]>([]);
  const [selectedId, setSelectedId] = useState<number | null>(null);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [editorMode, setEditorMode] = useState<EditorMode>(null);
  const [editorName, setEditorName] = useState('');
  const [deleteOpen, setDeleteOpen] = useState(false);
  const [videoURL, setVideoURL] = useState('');
  const [sourceURL, setSourceURL] = useState('');
  const [accountIndex, setAccountIndex] = useState('');
  const [importOpen, setImportOpen] = useState(false);
  const [preview, setPreview] = useState<YouTubePlaylistPreview | null>(null);
  const [reviewOpen, setReviewOpen] = useState(false);
  const [analyzing, setAnalyzing] = useState(false);
  const draggedItemId = useRef<number | null>(null);
  const [dropItemId, setDropItemId] = useState<number | null>(null);

  const selected = useMemo(() => lists.find(item => item.id === selectedId) ?? null, [lists, selectedId]);
  const existingSource = useMemo(() => preview ? lists.find(item => item.sourceId && item.sourceId === preview.sourceId) ?? null : null, [lists, preview]);
  const changes = useMemo(() => preview && existingSource ? comparePlaylistSource(existingSource, preview) : null, [preview, existingSource]);

  useEffect(() => {
    let disposed = false;
    setLoading(true);
    Promise.all([listPlaylists(), loadSelectedPlaylistId()]).then(([saved, preferred]) => {
      if (disposed) return;
      const id = saved.some(item => item.id === preferred) ? preferred : (saved[0]?.id ?? null);
      setLists(saved);
      setSelectedId(current => saved.some(item => item.id === current) ? current : id);
    }).catch(reason => { if (!disposed) setError(errorText(reason)); })
      .finally(() => { if (!disposed) setLoading(false); });
    return () => { disposed = true; };
  }, [revision]);

  const select = (id: number) => {
    setSelectedId(id);
    void saveSelectedPlaylistId(id).catch(reason => setError(errorText(reason)));
  };

  const upsert = useCallback((item: LocalPlaylist) => {
    setLists(previous => previous.some(entry => entry.id === item.id)
      ? previous.map(entry => entry.id === item.id ? item : entry)
      : [item, ...previous]);
  }, []);

  const perform = async (operation: () => Promise<void>, successMessage?: string) => {
    setBusy(true); setError('');
    try {
      await operation();
      onChanged?.();
      if (successMessage) message.success(successMessage);
    } catch (reason) { setError(errorText(reason)); }
    finally { setBusy(false); }
  };

  const saveEditor = () => perform(async () => {
    const name = editorName.trim();
    if (!name || [...name].length > 100) throw new Error('이름은 1~100자로 입력해 주세요.');
    if (!selected) return;
    const saved = await renamePlaylist(selected.id, name);
    upsert(saved);
    select(saved.id);
    setEditorMode(null);
    setEditorName('');
  }, '재생목록을 저장했습니다.');

  const removeList = () => perform(async () => {
    if (!selected) return;
    await deletePlaylist(selected.id);
    const remaining = lists.filter(item => item.id !== selected.id);
    setLists(remaining);
    const next = remaining[0]?.id ?? null;
    setSelectedId(next);
    if (next !== null) await saveSelectedPlaylistId(next);
    setDeleteOpen(false);
  }, '재생목록을 삭제했습니다.');

  const addVideo = () => perform(async () => {
    if (!selected) return;
    const video = parseYouTubeVideoUrl(videoURL);
    const saved = await addPlaylistVideos(selected.id, [video]);
    upsert(saved);
    setVideoURL('');
  }, '영상을 추가했습니다.');

  const removeVideo = (itemId: number) => perform(async () => {
    if (!selected) return;
    upsert(await removePlaylistVideo(selected.id, itemId));
  });

  const applyOrder = (ids: number[]) => perform(async () => {
    if (!selected) return;
    upsert(await reorderPlaylist(selected.id, ids));
  });

  const move = (fromId: number, toId: number) => {
    if (!selected || busy || analyzing || loading || fromId === toId || !selected.items.some(item => item.id === fromId) || !selected.items.some(item => item.id === toId)) return;
    const ids = reorderItemIds(selected.items, fromId, toId);
    void applyOrder(ids);
  };

  const analyze = async (value: string) => {
    if (!value.trim() || busy || analyzing) return;
    setAnalyzing(true); setError('');
    try {
      const info = await previewYouTubePlaylist(value, authenticationEnabled ? accountIndex.trim() : '');
      setPreview(info);
      setImportOpen(false);
      setReviewOpen(true);
    } catch (reason) { setError(errorText(reason)); }
    finally { setAnalyzing(false); }
  };

  const importNew = () => perform(async () => {
    if (!preview) return;
    const saved = await importYouTubePlaylist(preview);
    upsert(saved);
    select(saved.id);
    setReviewOpen(false); setPreview(null); setSourceURL('');
  }, 'YouTube 재생목록을 로컬 목록으로 가져왔습니다.');

  const addFromSource = () => perform(async () => {
    if (!existingSource || !changes || !changes.additions.length) return;
    const saved = await addPlaylistVideos(existingSource.id, changes.additions);
    upsert(saved);
    select(saved.id);
    setReviewOpen(false); setPreview(null); setSourceURL('');
  }, '새 영상만 추가했습니다. 기존 순서와 로컬 변경사항은 유지됩니다.');

  const actionsDisabled = busy || analyzing || loading;
  const clearDrag = () => { draggedItemId.current = null; setDropItemId(null); };

  return (
    <div className="playlist-layout">
      <Card title={<div className="playlist-sidebar-heading">내 플레이리스트 <span className="playlist-sidebar-count">{lists.length}</span></div>} className="content-card playlist-sidebar">
        <Button block className="playlist-import-button" disabled={actionsDisabled}
          onClick={() => { setSourceURL(''); setAccountIndex(''); setError(''); setImportOpen(true); }}>재생목록 가져오기</Button>
        {loading ? <div className="playlist-loading"><Spin /></div> : null}
        {!loading && !lists.length ? (
          <Empty className="playlist-sidebar-empty" image={Empty.PRESENTED_IMAGE_SIMPLE}
            description={<Text type="secondary">저장된 재생목록이 없습니다.</Text>} />
        ) : null}
        {!loading && lists.length > 0 ? <div className="playlist-select-list">
          {lists.map(list => (
            <button type="button" key={list.id} className={`playlist-select ${selectedId === list.id ? 'active' : ''}`}
              aria-pressed={selectedId === list.id} onClick={() => select(list.id)}>
              <span className="playlist-select-title" title={list.name}>{list.name}</span>
              <span className="playlist-select-meta">{list.items.length}개 영상 {list.sourceId ? '· YouTube 가져옴' : ''}</span>
            </button>
          ))}
        </div> : null}
      </Card>
      <div className="playlist-details">
        {error && !importOpen ? <Alert showIcon type="error" message="작업을 완료하지 못했습니다" description={error} closable onClose={() => setError('')} /> : null}
        {selected ? (
          <Card className="content-card playlist-detail-card" title={<Space size={6} wrap><span className="playlist-detail-name" title={selected.name}>{selected.name}</span>{selected.sourceId ? <Tag color="blue" className="playlist-source-tag">{selected.sourceUrl ? <a className="playlist-source-link" href={selected.sourceUrl} target="_blank" rel="noopener noreferrer" title="원본 YouTube 재생목록 열기" onClick={event => {
                const runtime = (window as Window & {runtime?: {BrowserOpenURL?: (url: string) => void}}).runtime;
                if (runtime?.BrowserOpenURL) { event.preventDefault(); runtime.BrowserOpenURL(selected.sourceUrl!); }
              }}>YouTube 원본 연결<svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true"><path d="M10 13a5 5 0 0 0 7 .5l3-3a5 5 0 0 0-7-7l-1.5 1.5M14 11a5 5 0 0 0-7-.5l-3 3a5 5 0 0 0 7 7l1.5-1.5"/></svg></a> : 'YouTube 원본 연결'}</Tag> : null}</Space>}
            extra={<Space size={4}>
              <Button size="small" onClick={() => { setEditorMode('rename'); setEditorName(selected.name); }} disabled={actionsDisabled}>이름 변경</Button>
              <Button size="small" danger onClick={() => setDeleteOpen(true)} disabled={actionsDisabled}>삭제</Button>
            </Space>}>
            <div className="playlist-heading-row">
              <Text type="secondary" className="playlist-detail-count">영상 {selected.items.length}개</Text>
              <div className="playlist-batch-actions">
                <Button size="small" disabled={!selected.items.length || actionsDisabled} onClick={() => setExportSource(selected)}>YouTube로 내보내기</Button>
                <Button size="small" disabled={!selected.items.length || actionsDisabled} onClick={() => onDownload?.(selected.items.map(item => ({id:item.videoId,title:item.title,playlistName:selected.name})))}>전체 다운로드</Button>
                <Button size="small" type="primary" disabled={!selected.items.length || actionsDisabled} onClick={() => onPlay(selected, 0)}>전체 재생</Button>
              </div>
            </div>
            <Space.Compact block className="playlist-add-row">
              <Input value={videoURL} aria-label="추가할 YouTube 영상 URL" placeholder="YouTube 영상 주소를 붙여넣어 추가" onChange={event => setVideoURL(event.target.value)} onPressEnter={() => void addVideo()} disabled={actionsDisabled} />
              <Button onClick={() => void addVideo()} disabled={!videoURL.trim() || actionsDisabled} loading={busy}>영상 추가</Button>
            </Space.Compact>
            <List className="playlist-video-list" rowKey="id" split={false} locale={{emptyText:'이 목록에 영상이 없습니다.'}} dataSource={selected.items}
              renderItem={(item, index) => {
                const title = !item.title || item.title === item.videoId ? `제목 미확인 영상 ${index + 1}` : item.title;
                return (
                  <List.Item className={`playlist-video-item${dropItemId === item.id ? ' is-drop-target' : ''}`}
                    onDragOver={event => {
                      if (actionsDisabled || draggedItemId.current === null) return;
                      event.preventDefault();
                      event.dataTransfer.dropEffect = 'move';
                      setDropItemId(draggedItemId.current === item.id ? null : item.id);
                    }}
                    onDrop={event => {
                      const from = draggedItemId.current;
                      if (from === null) return;
                      event.preventDefault();
                      clearDrag();
                      move(from, item.id);
                    }}>
                    <Button type="text" className="playlist-drag-handle" size="small" draggable={!actionsDisabled && selected.items.length > 1}
                      disabled={actionsDisabled || selected.items.length < 2}
                      title="드래그 또는 방향키(↑/↓)로 순서 변경" aria-label={`${title} 순서 변경`}
                      onDragStart={event => {
                        draggedItemId.current = item.id;
                        event.dataTransfer.effectAllowed = 'move';
                        event.dataTransfer.setData('text/plain', String(item.id));
                      }}
                      onDragEnd={clearDrag}
                      onKeyDown={event => {
                        if (event.key !== 'ArrowUp' && event.key !== 'ArrowDown') return;
                        event.preventDefault();
                        const target = selected.items[index + (event.key === 'ArrowUp' ? -1 : 1)];
                        if (target) move(item.id, target.id);
                      }}>⋮⋮</Button>
                    <span className="playlist-position">{index + 1}</span>
                    <Text className="playlist-video-title" title={title}>{title}</Text>
                    <div className="playlist-video-actions">
                      <Button type="text" size="small" className="playlist-video-action playlist-video-play" title="재생" aria-label={`${title} 재생`}
                        icon={<svg viewBox="0 0 24 24" width="16" height="16" fill="currentColor" aria-hidden="true"><path d="M8 4v16l13-8z" /></svg>}
                        onClick={() => onPlay(selected, index)} />
                      <Button type="text" size="small" className="playlist-video-action" title="다운로드" aria-label={`${title} 다운로드`}
                        icon={<svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" strokeWidth="1.7" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true"><path d="M12 3v12m-5-5 5 5 5-5M4 16v4h16v-4" /></svg>}
                        onClick={() => onDownload?.([{id:item.videoId,title:item.title,playlistName:selected.name}])} />
                      <Button type="text" size="small" danger className="playlist-video-action" title="제거" aria-label={`${title} 제거`} disabled={actionsDisabled}
                        icon={<svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" strokeWidth="1.7" strokeLinecap="round" aria-hidden="true"><path d="m6 6 12 12M18 6 6 18" /></svg>}
                        onClick={() => void removeVideo(item.id)} />
                    </div>
                  </List.Item>
                );
              }} />
          </Card>
        ) : <Card className="content-card playlist-details-placeholder">
          <div className="playlist-details-empty">
            <Text strong>{loading ? '재생목록을 불러오는 중입니다' : '재생목록을 선택해 주세요'}</Text>
            {!loading ? <Text type="secondary">왼쪽에서 저장된 재생목록을 선택하거나 새 재생목록을 가져올 수 있습니다.</Text> : null}
          </div>
        </Card>}
      </div>

      {exportSource ? <RemotePlaylistExport source={exportSource} onClose={() => setExportSource(null)} /> : null}
      <Modal title="YouTube 재생목록 가져오기" open={importOpen} okText="분석" cancelText="취소"
        confirmLoading={analyzing} closable={!analyzing} maskClosable={!analyzing}
        cancelButtonProps={{disabled:analyzing}} okButtonProps={{disabled:!sourceURL.trim() || actionsDisabled}}
        onCancel={() => { if (!analyzing) { setImportOpen(false); setError(''); } }}
        onOk={() => void analyze(sourceURL)}>
        <Text type="secondary" className="playlist-import-note">{authenticationEnabled ? '인증된 계정이 접근할 수 있는 YouTube 재생목록의 영상 정보를 가져옵니다.' : '공개 YouTube 재생목록의 영상 정보를 가져옵니다.'} 영상 파일을 다운로드하지 않습니다.</Text>
        <div className="download-authentication-row playlist-import-authentication"><Text>인증 상태</Text><Tag color={authenticationEnabled ? 'success' : 'default'}>{authenticationEnabled ? '인증 사용' : '인증 미사용'}</Tag></div>
        {authenticationEnabled ? <div className="playlist-import-account">
          <AccountIndexLabel active={importOpen}>
            <Input aria-label="Google 로그인 계정 인덱스" value={accountIndex} maxLength={2} inputMode="numeric"
              placeholder="자동 감지 (복수 계정일 때 0, 1, 2...)" disabled={actionsDisabled}
              onChange={event => setAccountIndex(event.target.value.replace(/[^0-9]/g, ''))} />
          </AccountIndexLabel>
        </div> : null}
        <div className="playlist-import-url">
          <label htmlFor="playlist-import-url"><Text strong>YouTube 재생목록 URL</Text></label>
          <Input id="playlist-import-url" value={sourceURL} placeholder="https://www.youtube.com/playlist?list=..." aria-label="YouTube 재생목록 URL"
            disabled={actionsDisabled} onChange={event => setSourceURL(event.target.value)} onPressEnter={() => void analyze(sourceURL)} />
        </div>
        {error ? <Alert className="playlist-review-alert" showIcon type="error" message={error} /> : null}
      </Modal>
      <Modal title="플레이리스트 이름 변경" open={editorMode !== null}
        onCancel={() => setEditorMode(null)} onOk={() => void saveEditor()} confirmLoading={busy} okText="저장" okButtonProps={{disabled:!editorName.trim()}}>
        <Input autoFocus value={editorName} maxLength={100} aria-label="플레이리스트 이름" placeholder="재생목록 이름" onChange={event => setEditorName(event.target.value)} onPressEnter={() => void saveEditor()} />
      </Modal>
      <Modal title="재생목록 삭제" open={deleteOpen} onCancel={() => setDeleteOpen(false)} onOk={() => void removeList()}
        confirmLoading={busy} okText="삭제" okButtonProps={{danger:true}}>
        <p><strong>{selected?.name}</strong> 목록과 저장된 영상 항목을 삭제하시겠습니까?</p>
        <Text type="secondary">실제 YouTube 영상 및 계정의 원본 목록에는 영향이 없습니다.</Text>
      </Modal>
      <Modal title="YouTube 재생목록 변경사항 검토" open={reviewOpen} width={660} onCancel={() => {setReviewOpen(false);setPreview(null);}} footer={[
        <Button key="cancel" onClick={() => {setReviewOpen(false);setPreview(null);}}>취소</Button>,
        <Button key="new" disabled={busy} onClick={() => void importNew()}>새 로컬 목록으로 가져오기</Button>,
        ...(existingSource ? [<Button key="append" type="primary" disabled={busy || !changes?.additions.length} loading={busy} onClick={() => void addFromSource()}>신규 {changes?.additions.length ?? 0}개만 추가</Button>] : []),
      ]}>
        {preview ? <>
          <Title level={5}>{preview.name}</Title>
          <Text type="secondary">분석된 영상 {preview.videos.length}개 · 건너뛴 항목 {preview.skipped}개</Text>
          {preview.truncated ? <Alert className="playlist-review-alert" type="warning" message="목록이 길어 최대 500개만 분석했습니다. 원본 전체와 비교한 결과가 아닐 수 있습니다." showIcon /> : null}
          {existingSource && changes ? <Alert className="playlist-review-alert" type="info" showIcon message={`이미 가져온 목록: ${existingSource.name}`}
            description={`새 영상 ${changes.additions.length}개 · 원본에서 찾지 못한 로컬 영상 ${changes.missingFromSource.length}개. 기존 영상 삭제와 순서 변경은 자동 적용하지 않습니다.`} /> : null}
          <List size="small" className="playlist-preview-list" dataSource={preview.videos.slice(0, 30)}
            renderItem={(video, index) => <List.Item><Text ellipsis>{index+1}. {video.title}</Text>{existingSource?.items.some(item => item.videoId === video.id) ? <Tag>저장됨</Tag> : <Tag color="blue">신규</Tag>}</List.Item>} />
          {preview.videos.length > 30 ? <Text type="secondary">처음 30개만 표시합니다. 저장 시 분석된 전체 영상이 처리됩니다.</Text> : null}
          <div className="playlist-preview-bottom"><Text type="secondary">이 작업은 로컬 데이터만 변경하며 YouTube 원본을 수정하지 않습니다.</Text></div>
        </> : null}
      </Modal>
    </div>
  );
}
