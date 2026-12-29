import type { ApiVersion } from '@/api/versions'
import { formatAgo } from '@/i18n/formats'
import { t } from '@/i18n/text'

export const lastUseText = ({ last_used_at }: Pick<ApiVersion, 'last_used_at'>): string =>
    last_used_at
        ? t('versions.lastUsed', { time: formatAgo(last_used_at) })
        : t('versions.neverUsed')
