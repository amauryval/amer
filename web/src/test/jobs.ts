import type { Job, Run } from '@/api/jobs'

export const aRun = (given: Partial<Run> = {}): Run => ({
    id: 1,
    started_at: '2026-12-27T13:00:00Z',
    finished_at: '2026-12-27T13:03:12Z',
    started_by: 'schedule',
    state: 'done',
    step: '',
    done: 0,
    total: 0,
    error: '',
    canceling: false,
    ...given
})

export const aJob = (given: Partial<Job> = {}): Job => ({
    name: 'backup',
    schedule: null,
    next_at: null,
    running: null,
    runs: [],
    ...given
})

export const runningJob = (given: Partial<Run> = {}, job: Partial<Job> = {}) =>
    aJob({ ...job, running: aRun({ state: 'running', finished_at: null, ...given }) })
