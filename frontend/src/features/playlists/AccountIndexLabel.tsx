import { Button, Typography, theme } from 'antd';
import { useEffect, useId, useState } from 'react';
import type { ReactNode } from 'react';

const { Text } = Typography;

export default function AccountIndexLabel({ children, active = true }: { children: ReactNode; active?: boolean }) {
  const [expanded, setExpanded] = useState(false);
  const helpId = useId();
  const titleId = useId();
  const { token } = theme.useToken();

  useEffect(() => {
    if (!active) setExpanded(false);
  }, [active]);

  return (
    <div className="playlist-account-index-field">
      <div className="playlist-account-index-label">
        <Text strong>Google 로그인 계정 인덱스 (미선택시 자동 선택)</Text>
        <Button type="link" size="small" className="playlist-account-index-help-button"
          aria-expanded={expanded} aria-controls={helpId}
          onClick={() => setExpanded(value => !value)}
          icon={<svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="9"/><path d="M9.5 9a2.5 2.5 0 1 1 4.1 1.9c-1 .8-1.6 1.3-1.6 2.6M12 16.5h.01"/></svg>}>
          {expanded ? '안내 접기' : '인덱스 확인 방법'}
        </Button>
      </div>
      {children}
      <section id={helpId} aria-labelledby={titleId} hidden={!expanded}
        className="playlist-account-index-help" style={{background:token.colorFillAlter,borderColor:token.colorBorderSecondary}}>
        <div className="playlist-account-index-help-heading" style={{borderColor:token.colorBorderSecondary}}>
          <Text strong id={titleId}>계정 인덱스 확인 방법</Text>
        </div>
        <ol className="playlist-account-index-steps">
          <li>
            <Text strong>원하는 Google 계정으로 전환</Text>
            <div>cookies.txt를 추출한 브라우저에서 Gmail에 접속하고, 사용할 계정을 선택해 주세요.</div>
          </li>
          <li>
            <Text strong>주소창에서 계정 인덱스 확인</Text>
            <div>Gmail 주소의 <Text code>/u/</Text> 뒤에 있는 숫자를 확인해 주세요.</div>
            <div className="playlist-account-index-example" style={{background:token.colorBgContainer,borderColor:token.colorBorderSecondary}}>
              <span>https://mail.google.com/mail/u/<strong style={{color:token.colorPrimaryText,background:token.colorPrimaryBg}}>2</strong>/</span>
              <Text strong>계정 인덱스: 2</Text>
            </div>
          </li>
        </ol>
        <Text type="secondary" className="playlist-account-index-note">로그인 세션이나 계정 순서가 달라지면 인덱스도 달라질 수 있습니다.</Text>
      </section>
    </div>
  );
}
