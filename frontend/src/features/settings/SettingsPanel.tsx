import { Alert, Button, Card, Form, Input, InputNumber, Select, Space, Tag, Typography, message } from 'antd';
import { useEffect, useState } from 'react';

import { getToolchainStatus, saveSettings, selectDownloadDirectory } from '../../lib/backend';
import type { AppSettings, Bootstrap, ToolchainStatus } from '../../types/app';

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
  useEffect(() => { form.setFieldsValue(bootstrap.settings); }, [bootstrap.settings, form]);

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
        <Form<AppSettings> form={form} layout="horizontal" labelCol={{flex:'145px'}} wrapperCol={{flex:'1'}} labelAlign="left" className="settings-inline-form" initialValues={bootstrap.settings} onFinish={value => void handleSave(value)}>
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
          <Form.Item name="vodOutputFormat" label="VOD 출력 포맷" rules={[{required:true,type:'enum',enum:['mp4','mkv','webm']}]}>
            <Select options={['mp4','mkv','webm'].map(value => ({value,label:value.toUpperCase()}))} />
          </Form.Item>
          <Form.Item name="downloadFragments" label="다운로드 가속" rules={[{required:true,type:'enum',enum:[1,2,4,8]}]}>
            <Select options={[1,2,4,8].map(value => ({value,label:`${value}배 (${value}개 조각)`}))} />
          </Form.Item>
          <Form.Item name="downloadRateLimitKiB" label="속도 제한" rules={[{required:true,type:'integer',min:0,max:1048576}]} extra="KiB/s 단위 · 0은 무제한">
            <InputNumber min={0} max={1048576} step={512} precision={0} className="full-width" aria-label="다운로드 속도 제한 (KiB/s)" />
          </Form.Item>
          <div className="settings-save-row"><Button type="primary" htmlType="submit" loading={saving}>설정 저장</Button></div>
        </Form>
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
