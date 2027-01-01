import { getJson, sendJson } from './http'

export const numericDefaults = {
    tile_rate: 1200,
    export_rate: 10,
    export_concurrent: 5,
    socket_concurrent: 100,
    archive_keep_days: 7,
    archive_keep_weeks: 4,
    archive_keep_others: 5,
    unheld_days: 1,
    job_history: 20
}

export type NumericSetting = keyof typeof numericDefaults
export const numericSettings = Object.keys(numericDefaults) as NumericSetting[]
export const retentionSettings = [
    'archive_keep_days',
    'archive_keep_weeks',
    'archive_keep_others'
] as const

export interface Settings extends Record<NumericSetting, number> {
    map_view: string
    max_file_mb: number
    // Days between two archives.
    archive_every: number
    archive_at: string
    // Requests a minute for one address, 0 for no limit.
    rate_limit: number
    // The background of the maps: the address of a style or of image tiles, '' for none.
    map_style: string
}

export const getSettings = (signal?: AbortSignal): Promise<Settings> =>
    getJson('/api/settings', signal)

export const updateSettings = (changes: Partial<Settings>): Promise<Settings> =>
    sendJson('PATCH', '/api/settings', changes)

export interface RetentionPreview {
    disk: string[]
    storage: string[]
    storage_error: boolean
}

export const previewRetention = (changes: Partial<Settings>): Promise<RetentionPreview> =>
    sendJson('POST', '/api/settings/retention', changes)

export interface SettingsInfo {
    time_zone: string
    disk_reserve: number
    disk_free: number | null
}

export const getSettingsInfo = (signal?: AbortSignal): Promise<SettingsInfo> =>
    getJson('/api/settings/info', signal)
