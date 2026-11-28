import { Alert, Button, Input, Modal, Progress, Select, Space, Typography } from 'antd';
import { useEffect, useRef, useState } from 'react';
import { cancelRemotePlaylistCopy, copyRemotePlaylistVideos, listAuthProfiles, listRemotePlaylists } from '../../lib/backend';
import type { RemoteCopyResult, RemotePlaylists } from '../../lib/backend';
import type { AuthProfile } from '../../types/app';
import type { LocalPlaylist } from './playlistModel';

const { Text } = Typography;

export default function RemotePlaylistExport({ source, onClose }: { source: LocalPlaylist; onClose: () => void }) {
  const [profiles, setProfiles] = useState<AuthProfile[]>([]);
  const [profile, setProfile] = useState<string>();
  const [index, setIndex] = useState('');
  const [lists, setLists] = useState<RemotePlaylists>();
  const [target, setTarget] = useState<string>();
  const [loading, setLoading] = useState(true);
  const [copying, setCopying] = useState(false);
  const [stopping, setStopping] = useState(false);
  const [error, setError] = useState('');
  const [result, setResult] = useState<RemoteCopyResult>();
  const active = useRef(false);
  const videos = source.items.map(item => item.videoId);
  const selected = lists?.playlists.find(item => item.id === target);

  useEffect(() => {
    let disposed = false;
    listAuthProfiles().then(items => {
      if (disposed) return;
      const options = items.filter(item => item.kind === 'cookies');
      setProfiles(options);
      if (options.length === 1) setProfile(options[0].id);
    }).catch(reason => { if (!disposed) setError(String(reason)); })
      .finally(() => { if (!disposed) setLoading(false); });
    const events = (window as Window & {runtime?: {EventsOn?: (name: string, callback: (value: RemoteCopyResult) => void) => (() => void)}}).runtime;
    const off = events?.EventsOn?.('playlist:remote-copy-progress', incoming => {
      if (!disposed && active.current) setResult(incoming);
    });
    return () => { disposed = true; off?.(); };
  }, []);

  const reset = () => { setLists(undefined); setTarget(undefined); setResult(undefined); setError(''); };
  const load = async () => {
    if (!profile || !videos[0] || loading || copying) return;
    reset();
    setLoading(true);
    try { setLists(await listRemotePlaylists(profile, videos[0], index.trim())); }
    catch (reason) { setError(String(reason)); }
    finally { setLoading(false); }
  };
  const copy = async () => {
    if (!profile || !lists || !target || copying || active.current) return;
    active.current = true;
    setCopying(true); setError(''); setStopping(false);
    setResult({total:videos.length,added:0,skipped:0,remaining:videos.length});
    try {
      const completed = await copyRemotePlaylistVideos(profile, lists.accountIndex, lists.account, target, videos);
      setResult(completed);
      if (completed.error) setError(completed.error);
    } catch (reason) { setError(String(reason)); }
    finally { active.current = false; setCopying(false); setStopping(false); }
  };
  const stop = async () => {
    if (!copying || stopping) return;
    setStopping(true);
    try { await cancelRemotePlaylistCopy(); }
    catch (reason) { setError(String(reason)); setStopping(false); }
  };
  const locked = loading || copying;
  return (
    <Modal title="YouTube 재생목록으로 내보내기" open width={540}
      closable={!locked} maskClosable={!locked} keyboard={!locked}
      onCancel={() => { if (!locked) onClose(); }}
      footer={[
        copying ? <Button key="stop" danger loading={stopping} onClick={() => void stop()}>작업 중단</Button>
          : <Button key="close" disabled={loading} onClick={onClose}>닫기</Button>,
        <Button key="copy" type="primary" loading={copying} disabled={!selected || locked || (!!result && result.remaining===0)}
          onClick={() => void copy()}>{result && result.remaining>0 ? '다시 추가하기 (중복 제외)' : `영상 ${videos.length}개 추가하기`}</Button>,
      ]}>
      <Space direction="vertical" size={12} style={{width:'100%'}}>
        <div><Text type="secondary">원본 재생목록</Text><div><Text strong>{source.name}</Text> · 영상 {videos.length}개</div></div>
        <Alert type="warning" showIcon message="실험적 YouTube 연동"
          description="비공식 API를 사용합니다. 본인 계정의 cookies.txt만 사용해 주세요. YouTube 정책 및 API 변경으로 동작이 제한될 수 있습니다." />
        <div>
          <Text type="secondary">인증 프로필</Text>
          <Select style={{width:'100%',marginTop:4}} value={profile} placeholder="cookies.txt 인증 프로필 선택"
            options={profiles.map(item => ({value:item.id,label:item.name}))} disabled={locked}
            onChange={value => {setProfile(value);reset();}} />
          {!loading && !profiles.length ? <Text type="secondary">설정에서 cookies.txt 인증 프로필을 먼저 등록해 주세요.</Text> : null}
        </div>
        <div>
          <Text type="secondary">Google 로그인 계정 인덱스 (선택)</Text>
          <Input style={{marginTop:4}} value={index} maxLength={2} inputMode="numeric" placeholder="자동 감지 (복수 계정일 때 0, 1, 2...)"
            disabled={locked} onChange={event => {setIndex(event.target.value.replace(/[^0-9]/g,''));reset();}} />
        </div>
        <Button block onClick={() => void load()} loading={loading} disabled={!profile || copying || !videos.length}>내 재생목록 불러오기</Button>
        {lists ? <div>
          <Text type="secondary">추가할 대상 재생목록 · 로그인 인덱스 {lists.accountIndex}</Text>
          <Select style={{width:'100%',marginTop:4}} placeholder="대상 재생목록 선택" value={target} disabled={locked}
            options={lists.playlists.map(item => ({value:item.id,label:`${item.name}${item.privacy ? ' · '+item.privacy : ''}`}))}
            onChange={value => {setTarget(value);setResult(undefined);setError('');}} />
        </div> : null}
        {selected ? <Text type="secondary">선택한 계정의 ‘{selected.name}’에 원본 순서대로 추가합니다. 이미 포함된 영상은 건너뜁니다.</Text> : null}
        {result ? <div>
          <Progress percent={Math.round((result.added+result.skipped)/Math.max(1,result.total)*100)} status={error ? 'exception' : result.remaining===0 ? 'success' : 'active'} />
          <Text>추가 {result.added} · 중복 제외 {result.skipped} · 미처리 {result.remaining}</Text>
          {result.remaining===0 && !error ? <Alert style={{marginTop:8}} showIcon type="success" message="재생목록 추가를 완료했습니다." /> : null}
        </div> : null}
        {error ? <Alert type="error" showIcon message={error} description={result && result.remaining>0 ? '요청 결과가 불확실할 수 있습니다. 다시 실행하면 저장 여부부터 확인합니다.' : undefined} /> : null}
      </Space>
    </Modal>
  );
}
