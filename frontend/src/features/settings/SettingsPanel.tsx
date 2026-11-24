import { Alert, Button, Card, Form, Input, InputNumber, Popconfirm, Select, Space, Tag, Typography, message } from 'antd';
import { useEffect, useState } from 'react';

import { createAuthProfile, deleteAuthProfile, getToolchainStatus, listAuthProfiles, saveSettings, selectCookiesFile, selectDownloadDirectory } from '../../lib/backend';
import type { AppSettings, AuthProfile, Bootstrap, ToolchainStatus } from '../../types/app';

const { Text, Title } = Typography;

type Props = {
  bootstrap: Bootstrap;
  onSaved: (settings: AppSettings) => void;
};

export default function SettingsPanel({ bootstrap, onSaved }: Props) {
  const [form] = Form.useForm<AppSettings>();
  const [saving, setSaving] = useState(false);
  const [selecting, setSelecting] = useState(false);
  const [tools, setTools] = useState<ToolchainStatus>(bootstrap.tools);
  const [refreshing, setRefreshing] = useState(false);
  const [profiles, setProfiles] = useState<AuthProfile[]>([]);
  const [authName, setAuthName] = useState('');
  const [authKind, setAuthKind] = useState<'cookies'|'browser'>('cookies');
  const [cookiesFile, setCookiesFile] = useState('');
  const [browser, setBrowser] = useState<'chrome'|'edge'|'firefox'|'brave'>('chrome');
  const [authBusy, setAuthBusy] = useState(false);

  useEffect(() => { form.setFieldsValue(bootstrap.settings); }, [bootstrap.settings, form]);
  useEffect(() => {
    let active = true;
    void listAuthProfiles().then(items => { if (active) setProfiles(items); })
      .catch(reason => { if (active) message.error(reason instanceof Error ? reason.message : String(reason)); });
    return () => { active = false; };
  }, []);

  const addAuth = async () => {
    setAuthBusy(true);
    try {
      await createAuthProfile(authName, authKind, authKind==='cookies'?cookiesFile:'', authKind==='browser'?browser:'');
      setProfiles(await listAuthProfiles());
      setAuthName(''); setCookiesFile('');
      message.success('인증 프로필을 추가했습니다.');
    } catch (reason) {
      message.error(reason instanceof Error ? reason.message : String(reason));
    } finally { setAuthBusy(false); }
  };
  const removeAuth = async (id: string) => {
    setAuthBusy(true);
    try {
      await deleteAuthProfile(id);
      setProfiles(previous => previous.filter(p => p.id!==id));
      message.success('인증 프로필을 삭제했습니다.');
    } catch (reason) {
      message.error(reason instanceof Error ? reason.message : String(reason));
    } finally { setAuthBusy(false); }
  };
  const chooseCookies = async () => {
    try {
      const file = await selectCookiesFile();
      if (file) setCookiesFile(file);
    } catch (reason) {
      message.error(reason instanceof Error ? reason.message : String(reason));
    }
  };

  const handleSave = async (value: AppSettings) => {
    setSaving(true);
    try {
      const next = await saveSettings(value);
      onSaved(next);
      message.success('설정을 저장했습니다.');
    } catch (error) {
      message.error(error instanceof Error ? error.message : String(error));
    } finally {
      setSaving(false);
    }
  };

  const handleChooseFolder = async () => {
    setSelecting(true);
    try {
      const folder = await selectDownloadDirectory();
      if (folder) form.setFieldValue('downloadDir', folder);
    } catch (error) {
      message.error(error instanceof Error ? error.message : String(error));
    } finally {
      setSelecting(false);
    }
  };

  const handleRefresh = async () => {
    setRefreshing(true);
    try { setTools(await getToolchainStatus()); }
    catch (error) { message.error(error instanceof Error ? error.message : String(error)); }
    finally { setRefreshing(false); }
  };

  return (
    <div className="settings-grid">
      <Card title="애플리케이션 설정" className="content-card">
        <Form<AppSettings> form={form} layout="vertical" initialValues={bootstrap.settings} onFinish={value => void handleSave(value)}>
          <Form.Item name="theme" label="테마" rules={[{ required: true }]}>
            <Select options={[
              {value: 'system', label:'시스템 설정 사용'},
              {value: 'light', label:'라이트'},
              {value: 'dark', label:'다크'},
            ]} />
          </Form.Item>
          <Form.Item label="기본 다운로드 폴더" required>
            <Space.Compact block>
              <Form.Item name="downloadDir" noStyle rules={[{ required:true, message:'다운로드 폴더를 선택해 주세요.' }]}>
                <Input readOnly placeholder="다운로드 폴더를 선택해 주세요" />
              </Form.Item>
              <Button loading={selecting} onClick={() => void handleChooseFolder()}>폴더 선택</Button>
            </Space.Compact>
          </Form.Item>
          <Form.Item name="concurrentDownloads" label="동시 다운로드 수" rules={[{ required:true, type:'number', min:1, max:8 }]}>
            <InputNumber min={1} max={8} className="full-width" />
          </Form.Item>
          <Button type="primary" htmlType="submit" loading={saving}>설정 저장</Button>
        </Form>
      </Card>
      <Card title="YouTube 인증 프로필" className="content-card">
        <Space direction="vertical" size={12} className="full-width">
          <Alert type="info" showIcon
            message="본인 계정의 접근 권한이 있는 콘텐츠에만 인증을 사용해 주세요."
            description="쿠키 값이나 비밀번호를 앱 데이터베이스에 저장하지 않습니다. 파일 경로 또는 로컬 브라우저 종류만 저장하며, 브라우저에서 쿠키 추출 시 브라우저를 종료해야 할 수 있습니다." />
          <Input aria-label="인증 프로필 이름" maxLength={80} placeholder="프로필 이름"
            value={authName} onChange={event => setAuthName(event.target.value)} />
          <Select aria-label="인증 방식" value={authKind} onChange={setAuthKind}
            options={[{value:'cookies',label:'cookies.txt 파일'},{value:'browser',label:'브라우저 쿠키 사용'}]} />
          {authKind === 'cookies' ?
            <Space.Compact block>
              <Input aria-label="쿠키 파일 경로" readOnly placeholder="Netscape 형식 cookies.txt 파일"
                value={cookiesFile} />
              <Button onClick={() => void chooseCookies()} disabled={authBusy}>파일 선택</Button>
            </Space.Compact> :
            <Select aria-label="브라우저 선택" value={browser} onChange={setBrowser}
              options={[
                {value:'chrome',label:'Chrome'}, {value:'edge',label:'Microsoft Edge'},
                {value:'firefox',label:'Firefox'}, {value:'brave',label:'Brave'}
              ]} />
          }
          <Button type="primary" loading={authBusy}
            disabled={!authName.trim() || (authKind==='cookies' && !cookiesFile)}
            onClick={() => void addAuth()}>인증 프로필 추가</Button>
          {profiles.length ? profiles.map(profile => (
            <div className="tool-row" key={profile.id}>
              <div>
                <Text strong>{profile.name}</Text>
                <div><Text type="secondary" className="tool-detail">
                  {profile.kind==='cookies' ? 'cookies.txt 파일' : `브라우저: ${profile.browser}`}
                </Text></div>
              </div>
              <Popconfirm title="인증 프로필을 삭제하시겠습니까?"
                description="등록된 다운로드 작업은 프로필을 찾지 못하면 실패합니다."
                okText="삭제" cancelText="취소" onConfirm={() => void removeAuth(profile.id)}>
                <Button danger size="small" disabled={authBusy}>삭제</Button>
              </Popconfirm>
            </div>
          )) : <Text type="secondary">등록된 인증 프로필이 없습니다.</Text>}
        </Space>
      </Card>
      <Card title="실행 도구 상태" className="content-card" extra={<Button size="small" loading={refreshing} onClick={() => void handleRefresh()}>새로고침</Button>}>
        <Space direction="vertical" size={14} className="full-width">
          {([tools.ytDlp,tools.deno,tools.ffmpeg,tools.ffprobe]).map(tool => (
            <div className="tool-row" key={tool.name}>
              <div>
                <Text strong>{tool.name}</Text>
                <div><Text type="secondary" className="tool-detail">{tool.available ? (tool.version || tool.path) : (tool.error || '준비되지 않음')}</Text></div>
              </div>
              <Tag color={tool.available ? 'success' : 'warning'}>{tool.available ? '정상' : '미준비'}</Tag>
            </div>
          ))}
        </Space>
        <div className="card-note">
          <Alert type={tools.downloadReady ? 'success' : 'info'} showIcon
            message={tools.downloadReady ? '다운로드 실행 도구가 준비되었습니다.' : '일부 도구가 준비되지 않았습니다.'}
            description="개발 환경에서는 scripts/prepare-windows-tools.ps1로 도구를 준비할 수 있습니다. 영상 다운로드에는 yt-dlp 및 FFmpeg가 필요합니다." />
        </div>
      </Card>
      <Card title="로컬 데이터 저장소" className="content-card">
        <Title level={5}>SQLite</Title>
        <Text>{bootstrap.dbReady ? '연결됨' : '연결되지 않음'}</Text>
        <div className="card-note"><Text type="secondary" copyable={bootstrap.dbPath ? {text:bootstrap.dbPath}:false}>{bootstrap.dbPath || '데이터 파일 경로를 확인할 수 없습니다.'}</Text></div>
      </Card>
    </div>
  );
}
