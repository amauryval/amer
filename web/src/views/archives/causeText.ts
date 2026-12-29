import type { MessageKey } from '@/i18n/keys'
import { t } from '@/i18n/text'

// The causes a run of the archives names at the head of its error.
const CAUSES: Partial<Record<string, MessageKey>> = {
    unreadable: 'archives.unreadable',
    damaged: 'archives.damaged',
    key: 'archives.key',
    newer: 'archives.newer',
    disk_full: 'error.disk_full',
    migrations_refused: 'error.migrations_refused'
}

export const causeText = (error: string): string => {
    const code = error.split(':', 1)[0] ?? ''
    const detail = error.slice(code.length + 1).trim()
    if (code === 'migrations_refused' && detail) {
        return t('archives.migrationsRefused', { detail })
    }
    const cause = CAUSES[code]
    return cause ? t(cause) : error
}
