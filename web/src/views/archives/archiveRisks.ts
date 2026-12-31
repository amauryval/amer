import type { ArchiveList } from '@/api/archives'
import type { Run } from '@/api/jobs'
import { t } from '@/i18n/text'
import { causeText } from './causeText'

export type ArchiveRisk = 'failed' | 'none' | 'noStorage' | 'storageError' | 'noCopy'

// The list is newest first. A failed storage read cannot establish a recovery point.
export const latestRemoteArchive = (list: ArchiveList) =>
    list.storage && !list.storage_error
        ? list.archives.find(({ on_storage }) => on_storage)
        : undefined

// What keeps the data from being safe: the archive itself, then its copy away from the server.
export const archiveRisks = (
    { archives, storage, storage_error }: ArchiveList,
    lastRun: Run | undefined
): ArchiveRisk[] => {
    const risks: ArchiveRisk[] = []
    if (lastRun?.state === 'failed') risks.push('failed')
    else if (archives.length === 0) risks.push('none')
    if (!storage) risks.push('noStorage')
    else if (storage_error) risks.push('storageError')
    else if (archives.length > 0 && !archives.some(({ on_storage }) => on_storage)) {
        risks.push('noCopy')
    }
    return risks
}

export const riskText = (risk: ArchiveRisk, lastRun: Run | undefined): string => {
    if (risk === 'failed') {
        return t('archives.lastFailed', { cause: causeText(lastRun?.error ?? '') })
    }
    if (risk === 'none') return t('archives.never')
    if (risk === 'noCopy') return t('archives.noCopy')
    return t(risk === 'noStorage' ? 'archives.noStorage' : 'archives.storageError')
}
