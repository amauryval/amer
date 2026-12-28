import type { Run, RunState, Schedule } from '@/api/jobs'
import type { MessageKey } from '@/i18n/keys'
import { formatElapsed } from '@/i18n/formats'
import { countText, t } from '@/i18n/text'

// From the longest: an interval is said in the first unit that divides it.
const INTERVALS = [
    { seconds: 86_400, key: 'jobs.everyDays' },
    { seconds: 3600, key: 'jobs.everyHours' },
    { seconds: 60, key: 'jobs.everyMinutes' }
] as const

export const scheduleText = (schedule: Schedule | null): string => {
    if (!schedule) return t('jobs.byHand')
    if ('daily' in schedule) return t('jobs.daily', { time: schedule.daily })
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
