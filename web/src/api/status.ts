import { getJson } from './http'
import type { Version } from './version'

export interface StorageStatus {
    database_bytes: number
    wal_bytes: number
    writes: number
    groups: number
    mean_group_size: number
    commit_median_ms: number
    commit_p99_ms: number
}

export interface Migration {
    component: string
    number: number
    title: string
    applied_at: string
}

export interface SchemaStatus {
    version: number
    epoch: string
    migrations: Migration[]
}

export interface Status {
    version: Version & { sqlite: string }
    storage: StorageStatus
    schema: SchemaStatus
}

export const getStatus = (signal: AbortSignal): Promise<Status> => getJson('/api/status', signal)
