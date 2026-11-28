import { Button, Popover, Typography } from 'antd';

const { Text } = Typography;

export default function AccountIndexLabel() {
  return (
    <div className="playlist-account-index-label">
      <Text strong>Google 로그인 계정 인덱스 (미선택시 자동 선택)</Text>
      <Popover
        title="계정 인덱스 확인 방법"
        trigger="click"
        placement="topRight"
        content={
          <div className="playlist-account-index-help">
            <Text>cookies.txt를 추출한 브라우저에서 Gmail에 접속한 후, 원하는 Google 계정으로 전환해 주세요.</Text>
            <Text>주소창의 <Text code>/u/</Text> 다음 숫자가 해당 로그인 세션의 계정 인덱스입니다.</Text>
            <div className="playlist-account-index-example">
              <Text code>https://mail.google.com/mail/u/<Text strong type="success">2</Text>/</Text>
            </div>
            <Text>위 예시에서는 계정 인덱스에 <Text strong>2</Text>를 입력하시면 됩니다.</Text>
            <Text type="secondary">브라우저의 로그인 세션이나 계정 순서가 달라지면 인덱스도 달라질 수 있습니다.</Text>
          </div>
        }
      >
        <Button type="link" size="small" className="playlist-account-index-help-button"
          icon={<svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="9"/><path d="M9.5 9a2.5 2.5 0 1 1 4.1 1.9c-1 .8-1.6 1.3-1.6 2.6M12 16.5h.01"/></svg>}>
          인덱스 확인 방법
        </Button>
      </Popover>
    </div>
  );
}
