import { LOCALE } from './locale'
import { t } from './text'

const NUMBER_FORMATS = {
    integer: { maximumFractionDigits: 0 },
    decimal: { maximumFractionDigits: 2 },
    tenths: { maximumFractionDigits: 1 },
    percent: { style: 'percent', maximumFractionDigits: 0 },
    // Never 0 for what is small but not nothing.
    measure: { maximumSignificantDigits: 3 },
    degrees: { minimumFractionDigits: 6, maximumFractionDigits: 6 }
} satisfies Record<string, Intl.NumberFormatOptions>

const DATE_FORMATS = {
    dateTime: { dateStyle: 'short', timeStyle: 'short' },
    time: { timeStyle: 'medium' },
    dayUtc: { dateStyle: 'short', timeZone: 'UTC' }
} satisfies Record<string, Intl.DateTimeFormatOptions>

const SIZE_UNITS = ['units.kilobytes', 'units.megabytes', 'units.gigabytes'] as const
const BYTES_PER_UNIT = 1024
// From here on, one decimal rounds up to the next unit.
const NEXT_UNIT_AT = 1023.95

export const formatNumber = (
    value: number,
    format: keyof typeof NUMBER_FORMATS = 'integer'
): string => new Intl.NumberFormat(LOCALE, NUMBER_FORMATS[format]).format(value)

const DIGITS = /^(-?)(\d+)(?:\.(\d+))?$/

// The digits as they are, never rounded, with the separators of the catalog's numbers.
export const exactText = (text: string): string => {
    const [, sign, whole, decimals] = DIGITS.exec(text) ?? []
    if (whole === undefined) return text
    const group = formatNumber(1000).charAt(1)
    const comma = formatNumber(0.5, 'decimal').charAt(1)
    const grouped = whole.replace(/\B(?=(\d{3})+$)/g, group)
    return `${sign}${grouped}${decimals === undefined ? '' : `${comma}${decimals}`}`
}

// '—' for an absent or invalid date.
export const formatDate = (
    value: string | Date,
    format: keyof typeof DATE_FORMATS = 'dateTime'
): string => {
    const date = new Date(value)
    if (Number.isNaN(date.getTime())) return '—'
    return new Intl.DateTimeFormat(LOCALE, DATE_FORMATS[format]).format(date)
}

const AGO_UNITS = [
    ['year', 31_536_000],
    ['month', 2_592_000],
    ['day', 86_400],
    ['hour', 3600],
    ['minute', 60]
] as const

// How long ago, in the largest unit it fills: 'il y a 3 jours'.
export const formatAgo = (value: string): string => {
    const seconds = (Date.now() - Date.parse(value)) / 1000
    if (Number.isNaN(seconds)) return '—'
    const found = AGO_UNITS.find(([, length]) => seconds >= length)
    if (!found) return t('units.justNow')
    const [unit, length] = found
    return new Intl.RelativeTimeFormat(LOCALE).format(-Math.floor(seconds / length), unit)
}

export const formatSize = (bytes: number): string => {
    let value = bytes / BYTES_PER_UNIT
    let unit = 0
    while (value >= NEXT_UNIT_AT && unit < SIZE_UNITS.length - 1) {
        value /= BYTES_PER_UNIT
        unit += 1
    }
    return t(SIZE_UNITS[unit] ?? 'units.gigabytes', { value: formatNumber(value, 'tenths') })
}

export const formatDuration = (milliseconds: number): string =>
    t('units.milliseconds', { value: formatNumber(milliseconds, 'decimal') })

// A time spent, in its two largest units: '3 min 12 s'.
export const formatElapsed = (milliseconds: number): string => {
    const seconds = Math.round(milliseconds / 1000)
    const minutes = Math.floor(seconds / 60)
    const [large, small] =
        minutes < 60
            ? ([
                  ['units.minutes', minutes],
                  ['units.seconds', seconds % 60]
              ] as const)
            : ([
                  ['units.hours', Math.floor(minutes / 60)],
                  ['units.minutes', minutes % 60]
              ] as const)
    return [large, small]
        .filter((part) => part[1] > 0 || (part === small && large[1] === 0))
        .map(([key, value]) => t(key, { value: formatNumber(value) }))
        .join(' ')
}

const measured = (value: number) => ({ value: formatNumber(value, 'measure') })

// Metres, in the unit that reads best.
export const formatDistance = (metres: number): string =>
    metres < 1000
        ? t('map.measures.metres', measured(metres))
        : t('map.measures.kilometres', measured(metres / 1000))

// Square metres, in the unit that reads best.
export const formatArea = (squareMetres: number): string => {
    if (squareMetres < 10_000) return t('map.measures.squareMetres', measured(squareMetres))
    if (squareMetres < 1_000_000) return t('map.measures.hectares', measured(squareMetres / 10_000))
    return t('map.measures.squareKilometres', measured(squareMetres / 1_000_000))
}

export const formatDegrees = (degrees: number): string => formatNumber(degrees, 'degrees')
