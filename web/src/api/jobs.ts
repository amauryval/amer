import { getJson, sendJson } from './http'

export type RunState = 'running' | 'done' | 'failed' | 'canceled' | 'interrupted'

export interface Run {
    id: number | string
    started_at: string
    finished_at: string | null
    started_by: 'schedule' | 'administrator' | 'project'
    state: RunState
    step: string
    done: number
    total: number
    error: string
    summary?: string
    canceling: boolean
}

export type Schedule = { every_seconds: number } | { daily: string; days?: number }

export interface Job {
    name: string
    schedule: Schedule | null
    next_at: string | null
    running: Run | null
    // The ended ones, latest first.
    runs: Run[]
}

const jobUrl = (name: string) => `/api/jobs/${encodeURIComponent(name)}`

export const getJobs = async (signal?: AbortSignal): Promise<Job[]> =>
    (await getJson<{ jobs: Job[] }>('/api/jobs', signal)).jobs

export const startJob = (name: string) => sendJson('POST', `${jobUrl(name)}/start`)

export const cancelJob = (name: string) => sendJson('POST', `${jobUrl(name)}/cancel`)
