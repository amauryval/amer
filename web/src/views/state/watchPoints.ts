import type { RouteLocationRaw } from 'vue-router'
import { ARCHIVE_JOB, type ArchiveList } from '@/api/archives'
import type { Job } from '@/api/jobs'
import type { MigrationList } from '@/api/migrations'
import { countText, t } from '@/i18n/text'
import { archiveRisks, riskText } from '@/views/archives/archiveRisks'
import { isArchiveWork, jobTitle } from '@/views/jobs/jobTexts'
import { waitingMigrations } from '@/views/migrations/migrationTexts'

export interface WatchPoint {
    key: string
    text: string
    // Without one, the point is this very page's.
    to?: RouteLocationRaw
}

// The archive job is told with the archives.
const jobPoints = (jobs: Job[]): WatchPoint[] =>
    jobs
        .filter(({ name, runs }) => name !== ARCHIVE_JOB && runs[0]?.state === 'failed')
        .map(({ name }) => ({
            key: `job ${name}`,
            text: t('state.jobFailed', { name: jobTitle(name) }),
            to: { name: isArchiveWork(name) ? 'archives' : 'jobs' }
        }))

const archivePoints = (list: ArchiveList, jobs: Job[]): WatchPoint[] => {
    const lastRun = jobs.find(({ name }) => name === ARCHIVE_JOB)?.runs[0]
    return archiveRisks(list, lastRun).map((risk) => ({
        key: risk,
        text: riskText(risk, lastRun),
        to: { name: 'archives' }
    }))
}

const migrationPoints = (list: MigrationList | null): WatchPoint[] => {
    const count = list ? waitingMigrations(list).length : 0
    if (count === 0) return []
    const text = countText('state.migrationsWaiting', count)
    return [{ key: 'migrations', text, to: { name: 'migrations' } }]
}

export const watchPoints = (
    read: { jobs: Job[]; list: ArchiveList; migrations: MigrationList | null } | null,
    serverDown: boolean
): WatchPoint[] => [
    ...(serverDown ? [{ key: 'server', text: t('state.serverDown') }] : []),
    ...(read
        ? [
              ...jobPoints(read.jobs),
              ...archivePoints(read.list, read.jobs),
              ...migrationPoints(read.migrations)
          ]
        : [])
]
