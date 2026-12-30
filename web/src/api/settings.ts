import { getJson, sendJson } from './http'

export interface Settings {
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
