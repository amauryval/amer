import { MAIN_API, type Api } from '@/api/apis'
import { formatAgo } from '@/i18n/formats'
import { t } from '@/i18n/text'

export const lastUseText = ({ last_used_at }: { last_used_at: string | null }): string =>
    last_used_at ? t('apis.lastUsed', { time: formatAgo(last_used_at) }) : t('apis.neverUsed')

// A version read since then still has applications.
const RECENT_MS = 30 * 24 * 3600 * 1000

export const usedRecently = (lastUsedAt: string | null, now = Date.now()): boolean =>
    !!lastUsedAt && now - Date.parse(lastUsedAt) < RECENT_MS

export const apiLabel = (name: string): string => (name === MAIN_API ? t('apis.mainName') : name)

// A version as a refusal names it: `v1` of the main API, `shop/v1` of another.
export const versionLabel = (api: string, version: string): string =>
    api === MAIN_API ? version : `${api}/${version}`

// The last use of each version of an API, the current one first.
export const apiUses = ({ current, current_used_at, versions }: Api): string =>
    [
        { name: t('apis.currentOption', { name: current }), last_used_at: current_used_at },
        ...[...versions].reverse()
    ]
        .map((one) => t('apis.useLine', { name: one.name, use: lastUseText(one) }))
        .join(' · ')
