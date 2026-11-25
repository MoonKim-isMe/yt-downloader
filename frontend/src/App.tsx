import { Alert, Button, Card, ConfigProvider, Layout, Menu, Spin, Typography, theme } from 'antd';
import { useEffect, useState } from 'react';

import SettingsPanel from './features/settings/SettingsPanel';
import PlayerPanel from './features/player/PlayerPanel';
import PlaylistPanel from './features/playlists/PlaylistPanel';
import DownloadPanel from './features/downloads/DownloadPanel';
import type { DownloadSelection } from './features/downloads/downloadModel';
import type { QueueVideo } from './features/player/playerModel';
import type { LocalPlaylist, PlaylistPlayRequest } from './features/playlists/playlistModel';
import { toQueueVideos } from './features/playlists/playlistModel';
import { getBootstrap } from './lib/backend';
import type { Bootstrap } from './types/app';

const { Header, Sider, Content } = Layout;
const { Title, Text } = Typography;
type Section = 'player' | 'now-playing' | 'playlists' | 'downloads' | 'settings';
const sections: {key:Section,label:string,caption:string}[] = [
  {key:'now-playing',label:'현재 재생 중',caption:'현재 영상 및 재생목록'},
  {key:'player',label:'플레이어',caption:'YouTube 영상 재생'},
  {key:'playlists',label:'플레이리스트',caption:'로컬 재생목록 관리'},
  {key:'downloads',label:'다운로드',caption:'다운로드 작업 및 이력'},
  {key:'settings',label:'설정',caption:'앱 및 도구 관리'},
];

export default function App() {
  const [bootstrap,setBootstrap] = useState<Bootstrap | null>(null);
  const [error,setError] = useState('');
  const [section,setSection] = useState<Section>('player');
  const [playlistRequest, setPlaylistRequest] = useState<PlaylistPlayRequest | null>(null);
  const [downloadSelection, setDownloadSelection] = useState<DownloadSelection | null>(null);
  const [urlTarget, setUrlTarget] = useState<HTMLDivElement | null>(null);
  const [playlistRevision, setPlaylistRevision] = useState(0);

  useEffect(() => {
    let disposed = false;
    getBootstrap().then(result => { if (!disposed) setBootstrap(result); })
      .catch(cause => { if (!disposed) setError(cause instanceof Error ? cause.message : String(cause)); });
    return () => { disposed = true; };
  },[]);

  const scheme = bootstrap?.settings.theme ?? 'system';
  const systemDark = typeof window !== 'undefined' && window.matchMedia('(prefers-color-scheme: dark)').matches;
  const isDark = scheme === 'dark' || (scheme === 'system' && systemDark);
  const selection = sections.find(item => item.key === section) ?? sections[0];
  const isNowPlaying = section === 'now-playing' && !!bootstrap;

  const playPlaylist = (playlist: LocalPlaylist, startIndex: number) => {
    setPlaylistRequest(prev => ({ token: (prev?.token ?? 0) + 1, videos: toQueueVideos(playlist), playlistId: playlist.id, startIndex }));
  };

  const prepareDownload = (videos: QueueVideo[]) => {
    setDownloadSelection(previous => ({token:(previous?.token ?? 0) + 1,videos}));
    setSection('downloads');
  };

  return (
    <ConfigProvider theme={{algorithm:isDark ? theme.darkAlgorithm:theme.defaultAlgorithm,token:{fontSize:14,borderRadius:8,colorPrimary:'#4a72cb'}}}>
      <Layout className={`app-layout ${isDark ? 'theme-dark' : 'theme-light'}${isNowPlaying ? ' is-now-playing' : ''}`}>
        <Sider width={236} className="app-sider" theme={isDark?'dark':'light'}>
          <div className="app-brand"><span className="app-brand-mark">YT</span><span>YouTube Player</span></div>
          <Menu mode="inline" selectedKeys={[section]} items={sections.map(x=>({key:x.key,label:x.label}))}
            onClick={({key}) => setSection(key as Section)} />
          <div className="sider-version">Wails v2 · {bootstrap?.version ?? '0.1.0'}</div>
        </Sider>
        <Layout className="app-content-layout">
          <Header className="app-header">
            <div><Title level={4} className="app-heading">{selection.label}</Title><Text type="secondary">{selection.caption}</Text></div>
          </Header>
          <Content className="app-main">
            {error ? <Alert type="error" showIcon message="애플리케이션 초기화 실패" description={error} /> : null}
            {!bootstrap && !error ? <div className="loading"><Spin size="large" tip="애플리케이션 초기화 중"><div className="loading-inner" /></Spin></div> : null}
            {bootstrap?.error ? <Alert type="warning" showIcon message="초기화 중 일부 기능을 사용할 수 없습니다" description={bootstrap.error} className="startup-alert" /> : null}
            {bootstrap && section === 'settings' ? (
              <SettingsPanel bootstrap={bootstrap} onSaved={settings => setBootstrap(current => current ? {...current,settings}:current)} />
            ) : null}
            {bootstrap && section === 'player' ? (
              <Card className="content-card" title="YouTube 영상 추가">
                <div ref={setUrlTarget} />
                <Text type="secondary">추가한 영상은 오른쪽 재생목록에 쌓이며, 다른 메뉴에서도 재생이 유지됩니다.</Text>
                <div className="player-page-links"><Button onClick={() => setSection('playlists')}>플레이리스트 관리 및 YouTube 목록 가져오기</Button></div>
              </Card>
            ) : null}
            {bootstrap && section === 'playlists' ? <PlaylistPanel onPlay={playPlaylist} onDownload={prepareDownload} revision={playlistRevision} onChanged={() => setPlaylistRevision(value => value + 1)} /> : null}
            {bootstrap && section === 'downloads' ? (
              <DownloadPanel selection={downloadSelection} defaultFolder={bootstrap.settings.downloadDir}
                concurrentDownloads={bootstrap.settings.concurrentDownloads} />
            ) : null}
          </Content>
          <div className="app-player-sidebar">
            {bootstrap ? <PlayerPanel playRequest={playlistRequest} onDownload={prepareDownload}
              urlTarget={urlTarget} playlistRevision={playlistRevision} onPlaylistSaved={() => setPlaylistRevision(value => value + 1)} /> : null}
          </div>
        </Layout>
      </Layout>
    </ConfigProvider>
  );
}
