import { useState, useEffect } from 'react';
import { useTranslation } from 'react-i18next';
import { Modal } from '@/components/ui/Modal';
import { Button } from '@/components/ui/Button';
import { LoadingSpinner } from '@/components/ui/LoadingSpinner';
import { Input } from '@/components/ui/Input';
import { ToggleSwitch } from '@/components/ui/ToggleSwitch';
import { ProxyConfigPanel } from '@/components/proxy/ProxyConfigPanel';
import type {
  PrefixProxyEditorField,
  PrefixProxyEditorFieldValue,
  PrefixProxyEditorState,
} from '@/features/authFiles/hooks/useAuthFilesPrefixProxyEditor';
import styles from '@/pages/AuthFilesPage.module.scss';

export type AuthFilesPrefixProxyEditorModalProps = {
  disableControls: boolean;
  editor: PrefixProxyEditorState | null;
  dirty: boolean;
  onClose: () => void;
  onSave: () => void;
  onChange: (field: PrefixProxyEditorField, value: PrefixProxyEditorFieldValue) => void;
};

export function AuthFilesPrefixProxyEditorModal(props: AuthFilesPrefixProxyEditorModalProps) {
  const { t } = useTranslation();
  const { disableControls, editor, dirty, onClose, onSave, onChange } = props;

  const [proxyEnabled, setProxyEnabled] = useState(false);

  useEffect(() => {
    if (editor && !editor.loading) {
      setProxyEnabled(Boolean(editor.proxyUrl));
    }
  }, [editor?.loading, editor?.fileName]);

  const handleProxyToggle = (enabled: boolean) => {
    setProxyEnabled(enabled);
    if (!enabled) {
      onChange('proxyUrl', '');
    }
  };

  const handleProxyChange = (url: string) => {
    onChange('proxyUrl', url);
    if (url && !proxyEnabled) {
      setProxyEnabled(true);
    }
  };

  return (
    <Modal
      open={Boolean(editor)}
      onClose={onClose}
      closeDisabled={editor?.saving === true}
      width={720}
      title={
        editor?.fileName
          ? t('auth_files.config_modal_title', {
              name: editor.fileName,
              defaultValue: '配置 — {{name}}',
            })
          : t('auth_files.prefix_proxy_button')
      }
      footer={
        <>
          <Button variant="secondary" onClick={onClose} disabled={editor?.saving === true}>
            {t('common.cancel')}
          </Button>
          <Button
            onClick={onSave}
            loading={editor?.saving === true}
            disabled={disableControls || editor?.saving === true || !dirty}
          >
            {t('common.save')}
          </Button>
        </>
      }
    >
      {editor && (
        <div className={styles.prefixProxyEditor}>
          {editor.loading ? (
            <div className={styles.prefixProxyLoading}>
              <LoadingSpinner size={14} />
              <span>{t('auth_files.prefix_proxy_loading')}</span>
            </div>
          ) : (
            <>
              {editor.error && <div className={styles.prefixProxyError}>{editor.error}</div>}
              <div className={styles.prefixProxyFields}>
                {/* Prefix / Rename */}
                <div className={styles.editorSection}>
                  <h4 className={styles.editorSectionTitle}>
                    {t('auth_files.config_section_naming', { defaultValue: '命名' })}
                  </h4>
                  <Input
                    label={t('auth_files.prefix_label')}
                    value={editor.prefix}
                    disabled={disableControls || editor.saving}
                    onChange={(e) => onChange('prefix', e.target.value)}
                    hint={t('auth_files.prefix_hint', {
                      defaultValue: '用于区分不同账号的模型命名前缀',
                    })}
                  />
                </div>

                {/* Proxy toggle + config */}
                <div className={styles.editorSection}>
                  <h4 className={styles.editorSectionTitle}>
                    {t('auth_files.config_section_proxy', { defaultValue: '代理' })}
                  </h4>
                  <div className={styles.proxyToggleRow}>
                    <div>
                      <div className={styles.proxyToggleLabel}>
                        {t('auth_files.proxy_toggle_label', { defaultValue: '启用代理' })}
                      </div>
                      <div className={styles.proxyToggleHint}>
                        {t('auth_files.proxy_toggle_hint', {
                          defaultValue: '为此认证文件单独配置代理',
                        })}
                      </div>
                    </div>
                    <ToggleSwitch
                      checked={proxyEnabled}
                      onChange={handleProxyToggle}
                      disabled={disableControls || editor.saving}
                      ariaLabel={t('auth_files.proxy_toggle_label', { defaultValue: '启用代理' })}
                    />
                  </div>
                  {proxyEnabled && (
                    <ProxyConfigPanel
                      value={editor.proxyUrl}
                      onChange={handleProxyChange}
                      disabled={disableControls || editor.saving}
                    />
                  )}
                </div>

                {/* Priority */}
                <div className={styles.editorSection}>
                  <h4 className={styles.editorSectionTitle}>
                    {t('auth_files.config_section_priority', { defaultValue: '优先级' })}
                  </h4>
                  <Input
                    label={t('auth_files.priority_label')}
                    value={editor.priority}
                    placeholder={t('auth_files.priority_placeholder')}
                    hint={t('auth_files.priority_hint')}
                    disabled={disableControls || editor.saving}
                    onChange={(e) => onChange('priority', e.target.value)}
                  />
                </div>
              </div>
            </>
          )}
        </div>
      )}
    </Modal>
  );
}
