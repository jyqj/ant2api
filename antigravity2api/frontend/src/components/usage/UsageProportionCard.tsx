import { useMemo } from 'react';
import { useTranslation } from 'react-i18next';
import { Card } from '@/components/ui/Card';
import { collectUsageDetails, formatCompactNumber } from '@/utils/usage';
import type { UsagePayload } from './hooks/useUsageData';
import styles from '@/pages/UsagePage.module.scss';

export interface UsageProportionCardProps {
  usage: UsagePayload | null;
  loading: boolean;
  windowHours?: number;
}

interface CategoryRow {
  key: string;
  labelKey: string;
  count: number;
  percent: number;
  color: string;
}

interface ModelSection {
  modelName: string;
  categories: CategoryRow[];
  total: number;
  ratePerHour: number;
}

const CATEGORY_KEYS = ['input', 'output', 'reasoning', 'cache_creation', 'cache_read'] as const;

const CATEGORY_DEFS: { key: string; labelKey: string; color: string }[] = [
  { key: 'input',          labelKey: 'usage_stats.input_tokens',          color: '#8b8680' },
  { key: 'output',         labelKey: 'usage_stats.output_tokens',         color: '#22c55e' },
  { key: 'reasoning',      labelKey: 'usage_stats.reasoning_tokens',      color: '#8b5cf6' },
  { key: 'cache_creation', labelKey: 'usage_stats.cache_creation_tokens', color: '#f97316' },
  { key: 'cache_read',     labelKey: 'usage_stats.cache_read_tokens',     color: '#f59e0b' },
];

function newSums(): Record<string, number> {
  return { input: 0, output: 0, reasoning: 0, cache_creation: 0, cache_read: 0 };
}

function addDetail(sums: Record<string, number>, tk: Record<string, unknown>) {
  sums.input += Math.max(Number(tk.input_tokens) || 0, 0);
  sums.output += Math.max(Number(tk.output_tokens) || 0, 0);
  sums.reasoning += Math.max(Number(tk.reasoning_tokens) || 0, 0);

  const creation = Math.max(Number(tk.cache_creation_tokens) || 0, 0);
  const read = Math.max(Number(tk.cache_read_tokens) || 0, 0);
  if (creation > 0 || read > 0) {
    sums.cache_creation += creation;
    sums.cache_read += read;
  } else {
    const legacy = Math.max(Number(tk.cached_tokens) || 0, Number(tk.cache_tokens) || 0, 0);
    sums.cache_read += legacy;
  }
}

function sumsTotal(sums: Record<string, number>): number {
  return CATEGORY_KEYS.reduce((acc, k) => acc + (sums[k] ?? 0), 0);
}

function buildRows(sums: Record<string, number>, total: number): CategoryRow[] {
  return CATEGORY_DEFS.map((def) => ({
    key: def.key,
    labelKey: def.labelKey,
    count: sums[def.key] ?? 0,
    percent: total > 0 ? ((sums[def.key] ?? 0) / total) * 100 : 0,
    color: def.color,
  }));
}

export function UsageProportionCard({ usage, loading, windowHours = 5 }: UsageProportionCardProps) {
  const { t } = useTranslation();

  const { sections, grandTotal, grandRate } = useMemo(() => {
    if (!usage) return { sections: [] as ModelSection[], grandTotal: 0, grandRate: 0 };

    const details = collectUsageDetails(usage);
    const byModel = new Map<string, Record<string, number>>();

    for (const d of details) {
      const model = d.__modelName || 'Unknown';
      if (!byModel.has(model)) byModel.set(model, newSums());
      addDetail(byModel.get(model)!, d.tokens as unknown as Record<string, unknown>);
    }

    const hours = Math.max(windowHours, 0.1);
    const sections: ModelSection[] = [];
    let grandTotal = 0;

    for (const [modelName, sums] of byModel) {
      const total = sumsTotal(sums);
      if (total === 0) continue;
      grandTotal += total;
      sections.push({
        modelName,
        categories: buildRows(sums, total),
        total,
        ratePerHour: total / hours,
      });
    }

    sections.sort((a, b) => b.total - a.total);

    return { sections, grandTotal, grandRate: grandTotal / hours };
  }, [usage, windowHours]);

  const formatRate = (rate: number) => `${formatCompactNumber(rate)}/h`;

  return (
    <Card title={t('usage_stats.usage_proportion_title')} className={styles.tableWrapper}>
      {loading ? (
        <div className={styles.hint}>{t('common.loading')}</div>
      ) : sections.length > 0 ? (
        <table className={styles.table}>
          <thead>
            <tr>
              <th>{t('usage_stats.category')}</th>
              <th style={{ textAlign: 'right' }}>Tokens</th>
              <th style={{ textAlign: 'right', minWidth: 100 }}>{t('usage_stats.proportion')}</th>
              <th style={{ textAlign: 'right', minWidth: 80 }}>{t('usage_stats.rate')}</th>
            </tr>
          </thead>
          <tbody>
            {sections.map((section) => (
              <ModelGroup
                key={section.modelName}
                section={section}
                t={t}
                formatRate={formatRate}
              />
            ))}
            <tr style={{ fontWeight: 600, borderTop: '2px solid var(--border-color)' }}>
              <td>{t('usage_stats.total')}</td>
              <td style={{ textAlign: 'right', fontVariantNumeric: 'tabular-nums' }}>
                {grandTotal.toLocaleString()}
              </td>
              <td />
              <td style={{ textAlign: 'right', fontVariantNumeric: 'tabular-nums' }}>
                {formatRate(grandRate)}
              </td>
            </tr>
          </tbody>
        </table>
      ) : (
        <div className={styles.hint}>{t('usage_stats.no_data')}</div>
      )}
    </Card>
  );
}

function ModelGroup({
  section,
  t,
  formatRate,
}: {
  section: ModelSection;
  t: (key: string) => string;
  formatRate: (rate: number) => string;
}) {
  return (
    <>
      <tr style={{ backgroundColor: 'var(--bg-secondary)' }}>
        <td style={{ fontWeight: 600 }} colSpan={2}>{section.modelName}</td>
        <td style={{ textAlign: 'right', fontVariantNumeric: 'tabular-nums', fontWeight: 500, fontSize: 11, color: 'var(--text-secondary)' }}>
          {t('usage_stats.subtotal')}: {section.total.toLocaleString()}
        </td>
        <td style={{ textAlign: 'right', fontVariantNumeric: 'tabular-nums', fontWeight: 600 }}>
          {formatRate(section.ratePerHour)}
        </td>
      </tr>
      {section.categories.map((row) =>
        row.count > 0 ? (
          <tr key={`${section.modelName}-${row.key}`}>
            <td style={{ paddingLeft: 28 }}>
              <span
                style={{
                  display: 'inline-block',
                  width: 8,
                  height: 8,
                  borderRadius: 2,
                  backgroundColor: row.color,
                  marginRight: 6,
                  verticalAlign: 'middle',
                }}
              />
              {t(row.labelKey)}
            </td>
            <td style={{ textAlign: 'right', fontVariantNumeric: 'tabular-nums' }}>
              {row.count.toLocaleString()}
            </td>
            <td style={{ textAlign: 'right' }}>
              <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'flex-end', gap: 6 }}>
                <div
                  style={{
                    width: 48,
                    height: 5,
                    borderRadius: 3,
                    backgroundColor: 'var(--bg-tertiary)',
                    overflow: 'hidden',
                    flexShrink: 0,
                  }}
                >
                  <div
                    style={{
                      width: `${Math.min(row.percent, 100)}%`,
                      height: '100%',
                      borderRadius: 3,
                      backgroundColor: row.color,
                      transition: 'width 0.3s ease',
                    }}
                  />
                </div>
                <span style={{ fontVariantNumeric: 'tabular-nums', minWidth: 44, textAlign: 'right', fontSize: 11 }}>
                  {row.percent.toFixed(1)}%
                </span>
              </div>
            </td>
            <td />
          </tr>
        ) : null
      )}
    </>
  );
}
