import { ARCHIVE_JOB, RESTORE_JOB } from '@/api/archives'
import type { Run, RunState, Schedule } from '@/api/jobs'
import { TABLE_JOB } from '@/api/tableCopy'
import type { MessageKey } from '@/i18n/keys'
import { formatElapsed, formatNumber } from '@/i18n/formats'
import { countText, t } from '@/i18n/text'

// The jobs of Amer itself are named in words, and not started from their card.
const AMER_JOBS: Partial<Record<string, MessageKey>> = {
    [ARCHIVE_JOB]: 'jobs.archiveJob',
    [RESTORE_JOB]: 'jobs.restoreJob',
    [TABLE_JOB]: 'jobs.tableJob'
}

export const isAmerJob = (name: string): boolean => Object.hasOwn(AMER_JOBS, name)

// Those of the archives, told on their page, count bytes.
export const isArchiveWork = (name: string): boolean => name === ARCHIVE_JOB || name === RESTORE_JOB

export const jobTitle = (name: string): string => {
    const key = AMER_JOBS[name]
    return key ? t(key) : name
}

// The steps of Amer's jobs are codes, those of a project its own words.
const AMER_STEPS: Partial<Record<string, MessageKey>> = {
    archive: 'jobs.stepArchive',
    send: 'jobs.stepSend',
    fetch: 'jobs.stepFetch',
    unpack: 'jobs.stepUnpack',
    check: 'jobs.stepCheck',
    replace: 'jobs.stepReplace',
    reading: 'jobs.stepReading',
    copying: 'jobs.stepCopying',
    copied: 'jobs.stepCopied'
}

export const stepText = (name: string, step: string): string => {
    const key = isAmerJob(name) ? AMER_STEPS[step] : undefined
    return key ? t(key) : step
}

// From the longest: an interval is said in the first unit that divides it.
const INTERVALS = [
    { seconds: 86_400, key: 'jobs.everyDays' },
    { seconds: 3600, key: 'jobs.everyHours' },
    { seconds: 60, key: 'jobs.everyMinutes' }
] as const

const dailyText = (time: string, days: number): string =>
    days === 1
        ? t('jobs.daily', { time })
        : t('jobs.everyDaysAt', { count: formatNumber(days), time })

export const scheduleText = (schedule: Schedule | null): string => {
    if (!schedule) return t('jobs.byHand')
    if ('daily' in schedule) return dailyText(schedule.daily, schedule.days ?? 1)
    const every = schedule.every_seconds
    const unit = INTERVALS.find(({ seconds }) => every % seconds === 0)
    return unit ? countText(unit.key, every / unit.seconds) : countText('jobs.everySeconds', every)
}

export const RUN_STATES: Record<RunState, { key: MessageKey; tone: string }> = {
    running: { key: 'jobs.running', tone: 'badge-info' },
    done: { key: 'jobs.done', tone: 'badge-success' },
    failed: { key: 'jobs.failed', tone: 'badge-error' },
    canceled: { key: 'jobs.canceled', tone: 'badge-warning' },
    interrupted: { key: 'jobs.interrupted', tone: 'badge-warning' }
}

export const STARTERS: Record<Run['started_by'], MessageKey> = {
    schedule: 'jobs.bySchedule',
    administrator: 'jobs.byAdministrator',
    project: 'jobs.byProject'
}

export const runDuration = ({ started_at, finished_at }: Run): string =>
    finished_at ? formatElapsed(Date.parse(finished_at) - Date.parse(started_at)) : '—'
