import type { MessageKey } from '@/i18n/keys'
import { t } from '@/i18n/text'

// The causes a run of the archives names at the head of its error.
const CAUSES: Partial<Record<string, MessageKey>> = {
    unreadable: 'archives.unreadable',
    damaged: 'archives.damaged',
    key: 'archives.key',
    newer: 'archives.newer',
    disk_full: 'error.disk_full'
}

export const causeText = (error: string): string => {
    const cause = CAUSES[error.split(':', 1)[0] ?? '']
    return cause ? t(cause) : error
}
