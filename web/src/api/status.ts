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

export interface RealtimeStatus {
    connections: number
}

export interface SchemaStatus {
    version: number
}

export interface FilesStatus {
    max_bytes: number
}

export interface Status {
    version: Version & { sqlite: string }
    storage: StorageStatus
    files?: FilesStatus
    schema: SchemaStatus
    realtime?: RealtimeStatus
}

export const getStatus = (signal?: AbortSignal): Promise<Status> => getJson('/api/status', signal)
