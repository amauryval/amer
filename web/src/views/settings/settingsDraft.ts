import type { Problem } from '@/api/problems'
import { numericSettings, type NumericSetting, type Settings } from '@/api/settings'
import { IGN_PHOTOS, IGN_PLAN, OPENFREEMAP } from '@/components/mapStyles'

export const DEFAULT_RATE_LIMIT = 300
const MIN_RATE_LIMIT = 60

// The backgrounds named by a choice; '' is none.
const NAMED = { openFreeMap: OPENFREEMAP, ignPlan: IGN_PLAN, ignPhotos: IGN_PHOTOS, none: '' }

export const BACKGROUNDS = ['openFreeMap', 'ignPlan', 'ignPhotos', 'none', 'other'] as const

export type Background = (typeof BACKGROUNDS)[number]

const backgroundOf = (address: string): Background =>
    BACKGROUNDS.find((one) => one !== 'other' && NAMED[one] === address) ?? 'other'

export interface SettingsDraft extends Record<NumericSetting, string> {
    map_view: string
    max_file_mb: string
    archive_every: string
    archive_at: string
    limited: boolean
    rate_limit: string
    background: Background
    // The address typed for another background.
    address: string
}

export const draftOf = ({
    max_file_mb,
    archive_every,
    archive_at,
    rate_limit,
    map_style,
    map_view,
    ...numbers
}: Settings): SettingsDraft => ({
    ...(Object.fromEntries(numericSettings.map((key) => [key, String(numbers[key])])) as Record<
        NumericSetting,
        string
    >),
    map_view,
    max_file_mb: String(max_file_mb),
    archive_every: String(archive_every),
    archive_at,
    limited: rate_limit > 0,
    rate_limit: rate_limit > 0 ? String(rate_limit) : '',
    background: backgroundOf(map_style),
    address: backgroundOf(map_style) === 'other' ? map_style : ''
})

export const fingerprintOf = ({
    max_file_mb,
    archive_every,
    archive_at,
    limited,
    rate_limit,
    background,
    address,
    map_view,
    ...numbers
}: SettingsDraft) =>
    JSON.stringify([
        ...numericSettings.map((key) => numbers[key]),
        map_view,
        max_file_mb,
        archive_every,
        archive_at,
        limited ? rate_limit : null,
        background,
        background === 'other' ? address : null
    ])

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

const mapStyle = ({ background, address }: SettingsDraft): string | Problem => {
    if (background !== 'other') return NAMED[background]
    const typed = address.trim()
    if (typed === '') return problem('map_style', 'required')
    return typed.startsWith('https://') ? typed : problem('map_style', 'pattern')
}

// The settings to send, only those changed, and what cannot be sent.
export const changesOf = (saved: Settings, draft: SettingsDraft) => {
    const values: Partial<Settings> = {}
    const problems: Problem[] = []

    for (const key of numericSettings) {
        const value = wholeNumber(key, draft[key])
        if (typeof value !== 'number') problems.push(value)
        else if (value !== saved[key]) values[key] = value
    }
    if (draft.map_view !== saved.map_view) values.map_view = draft.map_view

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

    const style = mapStyle(draft)
    if (typeof style !== 'string') problems.push(style)
    else if (style !== saved.map_style) values.map_style = style

    return { values, problems }
}
