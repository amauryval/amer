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

export interface Status {
    version: Version & { sqlite: string }
    storage: StorageStatus
    // The largest content a file may have.
    files?: { max_bytes: number }
    realtime?: RealtimeStatus
}

export const getStatus = (signal?: AbortSignal): Promise<Status> => getJson('/api/status', signal)
