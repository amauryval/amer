import { addressOf } from './address'
import { getJson, getText, sendJson } from './http'

export interface Migration {
    name: string
    applied_at: string
    origin: 'file' | 'admin'
    // What it opened to the public: a table, or a table and a field.
    opened: string[]
    missing: boolean
}

export interface MigrationList {
    given: boolean
    written: boolean
    // Latest first.
    applied: Migration[]
}

const migrationUrl = (name: string) => `/api/migrations/${encodeURIComponent(name)}`

export const migrationLink = (name: string) => addressOf(migrationUrl(name))

export const getMigrations = (signal?: AbortSignal): Promise<MigrationList> =>
    getJson('/api/migrations', signal)

export const getMigrationText = (name: string, signal?: AbortSignal) =>
    getText(migrationUrl(name), signal)

export const gatherMigrations = (from: string) =>
    sendJson<{ name: string }>('POST', '/api/migrations/gather', { from })
