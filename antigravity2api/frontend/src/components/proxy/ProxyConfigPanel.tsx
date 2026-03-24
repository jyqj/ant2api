import { useState, useCallback, useEffect, useRef } from 'react';
import { useTranslation } from 'react-i18next';
import { Input } from '@/components/ui/Input';
import { Select } from '@/components/ui/Select';
import { Button } from '@/components/ui/Button';
import { proxyTestApi, type ProxyTestResult } from '@/services/api/proxyTest';
import { useNotificationStore } from '@/stores';
import styles from './ProxyConfigPanel.module.scss';

const PROXY_TYPES = [
  { value: 'socks5', label: 'SOCKS5' },
  { value: 'http', label: 'HTTP' },
  { value: 'https', label: 'HTTPS' },
] as const;

interface ProxyFields {
  scheme: string;
  host: string;
  port: string;
  username: string;
  password: string;
}

function parseProxyUrl(raw: string): ProxyFields {
  const trimmed = raw.trim();
  if (!trimmed) return { scheme: 'socks5', host: '', port: '', username: '', password: '' };

  let scheme = 'socks5';
  let rest = trimmed;

  const schemeMatch = trimmed.match(/^(socks5|https?):\/\//i);
  if (schemeMatch) {
    scheme = schemeMatch[1].toLowerCase();
    rest = trimmed.slice(schemeMatch[0].length);
  }

  // ip:port:user:pass or user:pass:ip:port (no scheme, no @)
  if (!schemeMatch && !rest.includes('@')) {
    const parts = rest.split(':');
    if (parts.length === 4 && /^\d+$/.test(parts[1])) {
      return { scheme, host: parts[0], port: parts[1], username: parts[2], password: parts[3] };
    }
    if (parts.length === 4 && /^\d+$/.test(parts[3])) {
      return { scheme, host: parts[2], port: parts[3], username: parts[0], password: parts[1] };
    }
  }

  let username = '';
  let password = '';
  let hostPort = rest;

  const lastAt = rest.lastIndexOf('@');
  if (lastAt !== -1) {
    const authPart = rest.slice(0, lastAt);
    hostPort = rest.slice(lastAt + 1);
    const colonIdx = authPart.indexOf(':');
    if (colonIdx !== -1) {
      username = decodeURIComponent(authPart.slice(0, colonIdx));
      password = decodeURIComponent(authPart.slice(colonIdx + 1));
    } else {
      username = decodeURIComponent(authPart);
    }
  }

  let host = '';
  let port = '';
  if (hostPort.startsWith('[')) {
    const bracketEnd = hostPort.indexOf(']');
    if (bracketEnd !== -1) {
      host = hostPort.slice(1, bracketEnd);
      const afterBracket = hostPort.slice(bracketEnd + 1);
      if (afterBracket.startsWith(':')) {
        port = afterBracket.slice(1).replace(/\/+$/, '');
      }
    } else {
      host = hostPort;
    }
  } else {
    const lastColon = hostPort.lastIndexOf(':');
    if (lastColon !== -1) {
      host = hostPort.slice(0, lastColon);
      port = hostPort.slice(lastColon + 1).replace(/\/+$/, '');
    } else {
      host = hostPort.replace(/\/+$/, '');
    }
  }

  return { scheme, host, port, username, password };
}

function assembleProxyUrl(fields: ProxyFields): string {
  const { scheme, host, port, username, password } = fields;
  if (!host && !port) return '';

  let auth = '';
  if (username) {
    auth = password
      ? `${encodeURIComponent(username)}:${encodeURIComponent(password)}@`
      : `${encodeURIComponent(username)}@`;
  }

  const hostStr = host.includes(':') ? `[${host}]` : host;
  const portStr = port ? `:${port}` : '';

  return `${scheme}://${auth}${hostStr}${portStr}`;
}

export interface ProxyConfigPanelProps {
  value: string;
  onChange: (fullUrl: string) => void;
  disabled?: boolean;
  showTestButton?: boolean;
}

export function ProxyConfigPanel({ value, onChange, disabled, showTestButton = true }: ProxyConfigPanelProps) {
  const { t } = useTranslation();
  const showNotification = useNotificationStore((s) => s.showNotification);

  const [fields, setFields] = useState<ProxyFields>(() => parseProxyUrl(value));
  const [fullUrl, setFullUrl] = useState(value || '');
  const [proxyTesting, setProxyTesting] = useState(false);
  const [proxyTestResult, setProxyTestResult] = useState<ProxyTestResult | null>(null);

  const lastExternalValue = useRef(value);

  useEffect(() => {
    if (value !== lastExternalValue.current) {
      lastExternalValue.current = value;
      const parsed = parseProxyUrl(value);
      setFields(parsed);
      setFullUrl(value || '');
    }
  }, [value]);

  const handleFieldChange = useCallback(
    (key: keyof ProxyFields, val: string) => {
      setFields((prev) => {
        const next = { ...prev, [key]: val };
        const url = assembleProxyUrl(next);
        setFullUrl(url);
        setProxyTestResult(null);
        onChange(url);
        return next;
      });
    },
    [onChange],
  );

  const handleFullUrlChange = useCallback(
    (raw: string) => {
      setFullUrl(raw);
      setProxyTestResult(null);
      const parsed = parseProxyUrl(raw);
      setFields(parsed);
      const normalized = assembleProxyUrl(parsed);
      onChange(normalized || raw);
    },
    [onChange],
  );

  const handleProxyTest = async () => {
    const url = fullUrl.trim();
    if (!url) {
      showNotification(t('proxy_test.empty_url', { defaultValue: '请输入代理 URL' }), 'warning');
      return;
    }
    setProxyTesting(true);
    setProxyTestResult(null);
    try {
      const result = await proxyTestApi.test(url);
      setProxyTestResult(result);
      if (result.ok) {
        showNotification(
          t('proxy_test.success', { defaultValue: '代理可用 · IP: {{ip}} · 延迟: {{ms}}ms', ip: result.ip, ms: result.latency_ms }),
          'success',
        );
      } else {
        showNotification(
          t('proxy_test.failed', { defaultValue: '代理不可用: {{error}}', error: result.error }),
          'error',
        );
      }
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : String(err);
      setProxyTestResult({ ok: false, error: msg });
      showNotification(
        t('proxy_test.error', { defaultValue: '代理测试失败: {{error}}', error: msg }),
        'error',
      );
    } finally {
      setProxyTesting(false);
    }
  };

  return (
    <div className={styles.panel}>
      <div className={styles.fieldsGrid}>
        <div className={styles.fieldTypeCol}>
          <label className={styles.fieldLabel}>
            {t('proxy_config.type_label', { defaultValue: '协议' })}
          </label>
          <Select
            value={fields.scheme}
            options={[...PROXY_TYPES]}
            onChange={(v) => handleFieldChange('scheme', v)}
            disabled={disabled}
            ariaLabel={t('proxy_config.type_label', { defaultValue: '协议' })}
          />
        </div>
        <div className={styles.fieldHostCol}>
          <Input
            label={t('proxy_config.host_label', { defaultValue: '主机' })}
            value={fields.host}
            onChange={(e) => handleFieldChange('host', e.target.value)}
            placeholder="127.0.0.1"
            disabled={disabled}
          />
        </div>
        <div className={styles.fieldPortCol}>
          <Input
            label={t('proxy_config.port_label', { defaultValue: '端口' })}
            value={fields.port}
            onChange={(e) => handleFieldChange('port', e.target.value)}
            placeholder="1080"
            disabled={disabled}
          />
        </div>
      </div>

      <div className={styles.authRow}>
        <div className={styles.fieldHalf}>
          <Input
            label={t('proxy_config.username_label', { defaultValue: '用户名' })}
            value={fields.username}
            onChange={(e) => handleFieldChange('username', e.target.value)}
            placeholder={t('proxy_config.username_placeholder', { defaultValue: '可选' })}
            disabled={disabled}
          />
        </div>
        <div className={styles.fieldHalf}>
          <Input
            label={t('proxy_config.password_label', { defaultValue: '密码' })}
            value={fields.password}
            onChange={(e) => handleFieldChange('password', e.target.value)}
            placeholder={t('proxy_config.password_placeholder', { defaultValue: '可选' })}
            disabled={disabled}
            type="password"
          />
        </div>
      </div>

      <div className={styles.fullUrlSection}>
        <div className={styles.fullUrlRow}>
          <div className={styles.fullUrlInput}>
            <Input
              label={t('proxy_config.full_url_label', { defaultValue: '完整代理地址（可直接粘贴）' })}
              value={fullUrl}
              onChange={(e) => handleFullUrlChange(e.target.value)}
              placeholder="ip:port:user:pass"
              hint={t('proxy_test.format_hint', { defaultValue: '支持 ip:port:user:pass、socks5://user:pass@ip:port 等格式，协议在上方下拉栏选择' })}
              disabled={disabled}
            />
          </div>
          {showTestButton && (
            <div className={styles.testBtnWrap}>
              <Button
                variant="secondary"
                size="sm"
                onClick={handleProxyTest}
                loading={proxyTesting}
                disabled={disabled || !fullUrl.trim()}
              >
                {t('proxy_test.button', { defaultValue: '测试' })}
              </Button>
            </div>
          )}
        </div>
        {proxyTestResult && (
          <div className={proxyTestResult.ok ? styles.testOk : styles.testFail}>
            {proxyTestResult.ok
              ? `✓ IP: ${proxyTestResult.ip} · ${proxyTestResult.latency_ms}ms`
              : `✗ ${proxyTestResult.error}`}
          </div>
        )}
      </div>
    </div>
  );
}
