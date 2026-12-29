import type { Problem } from '@/api/problems'
import type { Settings } from '@/api/settings'

export const DEFAULT_RATE_LIMIT = 300
const MIN_RATE_LIMIT = 60

export interface SettingsDraft {
    max_file_mb: string
    archive_every: string
    archive_at: string
    limited: boolean
    rate_limit: string
}

export const draftOf = ({
    max_file_mb,
    archive_every,
    archive_at,
    rate_limit
}: Settings): SettingsDraft => ({
    max_file_mb: String(max_file_mb),
    archive_every: String(archive_every),
    archive_at,
    limited: rate_limit > 0,
    rate_limit: rate_limit > 0 ? String(rate_limit) : ''
})

export const fingerprintOf = ({
    max_file_mb,
    archive_every,
    archive_at,
    limited,
    rate_limit
}: SettingsDraft) =>
    JSON.stringify([max_file_mb, archive_every, archive_at, limited ? rate_limit : null])

const WHOLE = /^-?\d+$/

const problem = (path: string, code: string, params: Problem['params'] = {}): Problem => ({
    path,
    code,
    params
})

// What is typed as a number, or why it is not one.
const wholeNumber = (path: string, typed: string): number | Problem => {
    const text = typed.trim()
    if (text === '') return problem(path, 'required')
    return WHOLE.test(text) ? Number(text) : problem(path, 'type', { type: 'integer' })
}

// A limit switched on cannot be 0, which would mean none.
const rateLimit = ({ limited, rate_limit }: SettingsDraft): number | Problem => {
    if (!limited) return 0
    const typed = wholeNumber('rate_limit', rate_limit)
    return typed === 0 ? problem('rate_limit', 'min', { min: MIN_RATE_LIMIT }) : typed
}

// The settings to send, only those changed, and what cannot be sent.
export const changesOf = (saved: Settings, draft: SettingsDraft) => {
    const values: Partial<Settings> = {}
    const problems: Problem[] = []

    const size = wholeNumber('max_file_mb', draft.max_file_mb)
    if (typeof size !== 'number') problems.push(size)
    else if (size !== saved.max_file_mb) values.max_file_mb = size

    const every = wholeNumber('archive_every', draft.archive_every)
    if (typeof every !== 'number') problems.push(every)
    else if (every !== saved.archive_every) values.archive_every = every

    if (draft.archive_at === '') problems.push(problem('archive_at', 'required'))
    else if (draft.archive_at !== saved.archive_at) values.archive_at = draft.archive_at

    const rate = rateLimit(draft)
    if (typeof rate !== 'number') problems.push(rate)
    else if (rate !== saved.rate_limit) values.rate_limit = rate

    return { values, problems }
}
