import { Alert, Button, Card, Input, Space, Switch, Tag, Typography, message } from 'antd';
import { useRef, useState } from 'react';
import { selectCookiesFile, updateAuthenticationSettings } from '../../lib/backend';
import type { AuthenticationSettings } from '../../types/app';

const { Text, Paragraph } = Typography;

export default function AuthenticationPanel({value,onSaved}: {value:AuthenticationSettings;onSaved:(value:AuthenticationSettings)=>void}) {
  const [busy,setBusy]=useState<'file'|'switch'|null>(null);
  const busyRef=useRef(false);
  const [error,setError]=useState('');
  const persist=async(kind:'file'|'switch', getNext:()=>Promise<AuthenticationSettings|null>)=>{
    if (busyRef.current) return;
    busyRef.current=true;
    setBusy(kind);setError('');
    try {
      const next=await getNext();
      if (!next) return;
      const updated=await updateAuthenticationSettings(next);
      onSaved(updated);
      message.success(kind==='file' ? 'cookies.txt 경로를 저장했습니다.' : updated.enabled ? '인증 기능을 사용합니다.' : '인증 기능을 사용하지 않습니다.');
    } catch(cause) {
      setError(cause instanceof Error ? cause.message : String(cause));
    } finally {busyRef.current=false;setBusy(null);}
  };
  const choose=()=>void persist('file',async()=>{
    const path=await selectCookiesFile();
    return path ? {...value,cookiesFilePath:path} : null;
  });
  const toggle=(enabled:boolean)=>{
    if (enabled && !value.cookiesFilePath) {
      setError('인증 기능을 사용하려면 cookies.txt 파일을 먼저 선택해 주세요.');
      return;
    }
    void persist('switch',async()=>({...value,enabled}));
  };
  return <div className="settings-grid">
    <Card className="content-card" title="인증파일 사용" extra={<Tag color={value.enabled?'success':'default'}>{value.enabled?'인증 사용':'인증 미사용'}</Tag>}>
      <Paragraph type="secondary">로그인이 필요한 다운로드와 YouTube 재생목록 내보내기에 사용할 cookies.txt 파일을 선택합니다.</Paragraph>
      <div className="authentication-setting-row">
        <Text strong>인증기능 사용</Text>
        <Switch checked={value.enabled} checkedChildren="ON" unCheckedChildren="OFF" loading={busy==='switch'} disabled={busy!==null} onChange={toggle} />
      </div>
      <div className="authentication-setting-row authentication-file-row">
        <Text strong>cookies.txt 경로 설정</Text>
        <Space.Compact block>
          <Input aria-label="cookies.txt 파일 경로" readOnly value={value.cookiesFilePath} placeholder="cookies.txt 파일을 선택해 주세요." />
          <Button loading={busy==='file'} disabled={busy!==null} onClick={choose}>파일 선택</Button>
        </Space.Compact>
      </div>
      {error ? <Alert showIcon type="error" message={error} className="card-note" /> : null}
      <Alert type="info" showIcon className="card-note" message="cookies.txt 생성 방법" description={
        <ol className="authentication-help-list">
          <li>브라우저에서 본인의 YouTube 계정에 로그인합니다.</li>
          <li>영상 페이지를 열고 브라우저의 신뢰할 수 있는 쿠키 내보내기 기능을 이용합니다.</li>
          <li>Mozilla/Netscape 형식의 cookies.txt로 저장한 후 위에서 파일을 선택합니다.</li>
        </ol>
      } />
      <Alert type="warning" showIcon className="card-note" message="주의사항" description={
        <ul className="authentication-help-list">
          <li>인증 상태 태그는 사용 설정을 표시하며 실제 로그인 성공을 보장하지 않습니다.</li>
          <li>세션이 만료되면 cookies.txt를 다시 생성해 주세요. 인증 파일은 다른 사람과 공유하지 마세요.</li>
          <li>재생목록 내보내기는 비공식 API를 사용하며 YouTube의 정책이나 API 변경에 따라 제한될 수 있습니다.</li>
        </ul>
      } />
    </Card>
  </div>;
}
