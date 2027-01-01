import { addressOf } from './address'
import { getJson, sendJson } from './http'

export const ARCHIVE_JOB = '_archive'
export const RESTORE_JOB = '_restore'

export interface Archive {
    name: string
    made_at: string
    reason: 'night' | 'asked' | 'restore' | 'change'
    bytes: number
    pinned: boolean
    label: string
    on_disk: boolean
    on_storage: boolean
}

export interface ArchiveList {
    retention?: { days: number; weeks: number; others: number }
    // Latest first.
    archives: Archive[]
    storage: boolean
    storage_error: boolean
    next_at: string | null
}

const archiveUrl = (name: string) => `/api/archives/${encodeURIComponent(name)}`

export const getArchives = (signal?: AbortSignal): Promise<ArchiveList> =>
    getJson('/api/archives', signal)

export const makeArchive = () => sendJson('POST', '/api/archives')

export const archiveContentUrl = (name: string) => addressOf(`${archiveUrl(name)}/content`)

export const pinArchive = (name: string, label: string) =>
    sendJson('PUT', `${archiveUrl(name)}/pin`, { label })

export const unpinArchive = (name: string) => sendJson('DELETE', `${archiveUrl(name)}/pin`)

export const removeArchive = (name: string) => sendJson('DELETE', archiveUrl(name))

export const restoreArchive = (name: string) => sendJson('POST', `${archiveUrl(name)}/restore`)
