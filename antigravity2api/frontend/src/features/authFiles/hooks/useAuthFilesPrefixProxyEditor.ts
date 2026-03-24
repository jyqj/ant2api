import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { authFilesApi } from '@/services/api';
import type { AuthFileItem } from '@/types';
import { useNotificationStore } from '@/stores';
import { parsePriorityValue } from '@/features/authFiles/constants';

export type PrefixProxyEditorField = 'prefix' | 'proxyUrl' | 'priority';

export type PrefixProxyEditorFieldValue = string;

export type PrefixProxyEditorState = {
  fileName: string;
  loading: boolean;
  saving: boolean;
  error: string | null;
  prefix: string;
  proxyUrl: string;
  priority: string;
  /** Original values for dirty check */
  originalPrefix: string;
  originalProxyUrl: string;
  originalPriority: string;
};

export type UseAuthFilesPrefixProxyEditorOptions = {
  disableControls: boolean;
  loadFiles: () => Promise<void>;
  loadKeyStats: () => Promise<void>;
};

export type UseAuthFilesPrefixProxyEditorResult = {
  prefixProxyEditor: PrefixProxyEditorState | null;
  prefixProxyDirty: boolean;
  openPrefixProxyEditor: (file: Pick<AuthFileItem, 'name' | 'type' | 'provider'>) => Promise<void>;
  closePrefixProxyEditor: () => void;
  handlePrefixProxyChange: (
    field: PrefixProxyEditorField,
    value: PrefixProxyEditorFieldValue
  ) => void;
  handlePrefixProxySave: () => Promise<void>;
};

export function useAuthFilesPrefixProxyEditor(
  options: UseAuthFilesPrefixProxyEditorOptions
): UseAuthFilesPrefixProxyEditorResult {
  const { disableControls, loadFiles, loadKeyStats } = options;
  const { t } = useTranslation();
  const showNotification = useNotificationStore((state) => state.showNotification);

  const [prefixProxyEditor, setPrefixProxyEditor] = useState<PrefixProxyEditorState | null>(null);

  const prefixProxyDirty = Boolean(prefixProxyEditor) && (
    prefixProxyEditor!.prefix !== prefixProxyEditor!.originalPrefix ||
    prefixProxyEditor!.proxyUrl !== prefixProxyEditor!.originalProxyUrl ||
    prefixProxyEditor!.priority !== prefixProxyEditor!.originalPriority
  );

  const closePrefixProxyEditor = () => {
    setPrefixProxyEditor(null);
  };

  const openPrefixProxyEditor = async (file: Pick<AuthFileItem, 'name' | 'type' | 'provider'>) => {
    const name = file.name;

    if (disableControls) return;
    if (prefixProxyEditor?.fileName === name) {
      setPrefixProxyEditor(null);
      return;
    }

    setPrefixProxyEditor({
      fileName: name,
      loading: true,
      saving: false,
      error: null,
      prefix: '',
      proxyUrl: '',
      priority: '',
      originalPrefix: '',
      originalProxyUrl: '',
      originalPriority: '',
    });

    try {
      const rawText = await authFilesApi.downloadText(name);
      const trimmed = rawText.trim();

      let parsed: unknown;
      try {
        parsed = JSON.parse(trimmed) as unknown;
      } catch {
        setPrefixProxyEditor((prev) => {
          if (!prev || prev.fileName !== name) return prev;
          return {
            ...prev,
            loading: false,
            error: t('auth_files.prefix_proxy_invalid_json'),
          };
        });
        return;
      }

      if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
        setPrefixProxyEditor((prev) => {
          if (!prev || prev.fileName !== name) return prev;
          return {
            ...prev,
            loading: false,
            error: t('auth_files.prefix_proxy_invalid_json'),
          };
        });
        return;
      }

      const json = parsed as Record<string, unknown>;
      const prefix = typeof json.prefix === 'string' ? json.prefix : '';
      const proxyUrl = typeof json.proxy_url === 'string' ? json.proxy_url : '';
      const priorityVal = parsePriorityValue(json.priority);
      const priority = priorityVal !== undefined ? String(priorityVal) : '';

      setPrefixProxyEditor((prev) => {
        if (!prev || prev.fileName !== name) return prev;
        return {
          ...prev,
          loading: false,
          prefix,
          proxyUrl,
          priority,
          originalPrefix: prefix,
          originalProxyUrl: proxyUrl,
          originalPriority: priority,
          error: null,
        };
      });
    } catch (err: unknown) {
      const errorMessage = err instanceof Error ? err.message : t('notification.download_failed');
      setPrefixProxyEditor((prev) => {
        if (!prev || prev.fileName !== name) return prev;
        return { ...prev, loading: false, error: errorMessage };
      });
      showNotification(`${t('notification.download_failed')}: ${errorMessage}`, 'error');
    }
  };

  const handlePrefixProxyChange = (
    field: PrefixProxyEditorField,
    value: PrefixProxyEditorFieldValue
  ) => {
    setPrefixProxyEditor((prev) => {
      if (!prev) return prev;
      if (field === 'prefix') return { ...prev, prefix: value };
      if (field === 'proxyUrl') return { ...prev, proxyUrl: value };
      return { ...prev, priority: value };
    });
  };

  const handlePrefixProxySave = async () => {
    if (!prefixProxyEditor) return;
    if (!prefixProxyDirty) return;

    const name = prefixProxyEditor.fileName;

    setPrefixProxyEditor((prev) => {
      if (!prev || prev.fileName !== name) return prev;
      return { ...prev, saving: true };
    });

    try {
      const fields: { prefix?: string; proxy_url?: string; priority?: number } = {};
      if (prefixProxyEditor.prefix !== prefixProxyEditor.originalPrefix) {
        fields.prefix = prefixProxyEditor.prefix;
      }
      if (prefixProxyEditor.proxyUrl !== prefixProxyEditor.originalProxyUrl) {
        fields.proxy_url = prefixProxyEditor.proxyUrl;
      }
      const parsedPriority = parsePriorityValue(prefixProxyEditor.priority);
      if (parsedPriority !== undefined) {
        fields.priority = parsedPriority;
      } else if (prefixProxyEditor.originalPriority !== '') {
        fields.priority = 0;
      }

      if (Object.keys(fields).length === 0) {
        setPrefixProxyEditor((prev) => {
          if (!prev || prev.fileName !== name) return prev;
          return { ...prev, saving: false };
        });
        return;
      }

      await authFilesApi.updateFields(name, fields);
      showNotification(t('auth_files.prefix_proxy_saved_success', { name }), 'success');
      await loadFiles();
      await loadKeyStats();
      setPrefixProxyEditor(null);
    } catch (err: unknown) {
      const errorMessage = err instanceof Error ? err.message : '';
      showNotification(`${t('notification.upload_failed')}: ${errorMessage}`, 'error');
      setPrefixProxyEditor((prev) => {
        if (!prev || prev.fileName !== name) return prev;
        return { ...prev, saving: false };
      });
    }
  };

  return {
    prefixProxyEditor,
    prefixProxyDirty,
    openPrefixProxyEditor,
    closePrefixProxyEditor,
    handlePrefixProxyChange,
    handlePrefixProxySave,
  };
}
