import type { CredentialInfo, SourceInfo } from '@/types/sourceInfo';
import { normalizeAuthIndex } from '@/utils/usage';

/**
 * Builds an empty source info map. Credential display names are resolved
 * exclusively from auth files (Antigravity) via authFileMap in resolveSourceDisplay.
 */
export function buildSourceInfoMap(): Map<string, SourceInfo> {
  return new Map();
}

export function resolveSourceDisplay(
  sourceRaw: string,
  authIndex: unknown,
  sourceInfoMap: Map<string, SourceInfo>,
  authFileMap: Map<string, CredentialInfo>
): SourceInfo {
  const source = sourceRaw.trim();
  const matched = sourceInfoMap.get(source);
  if (matched) return matched;

  const authIndexKey = normalizeAuthIndex(authIndex);
  if (authIndexKey) {
    const authInfo = authFileMap.get(authIndexKey);
    if (authInfo) {
      return { displayName: authInfo.name || authIndexKey, type: authInfo.type };
    }
  }

  return {
    displayName: source.startsWith('t:') ? source.slice(2) : source || '-',
    type: '',
  };
}
