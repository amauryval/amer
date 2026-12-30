// The projections proposed to a geometry, and the name of a code.
import { t } from '@/i18n/text'
import { ccZone, utmZone } from '@/views/records/map/drawable'

export { COMMON_SRIDS } from '@/views/records/map/drawable'

const NAMED = {
    4326: 'geometry.projection.epsg4326',
    3857: 'geometry.projection.epsg3857',
    2154: 'geometry.projection.epsg2154',
    2972: 'geometry.projection.epsg2972',
    2975: 'geometry.projection.epsg2975',
    4471: 'geometry.projection.epsg4471',
    5490: 'geometry.projection.epsg5490'
} as const

const isNamed = (code: number): code is keyof typeof NAMED => Object.hasOwn(NAMED, code)

const nameOf = (code: number): string | null => {
    if (isNamed(code)) return t(NAMED[code])
    const conic = ccZone(code)
    if (conic !== null) return t('geometry.projection.cc', { zone: conic })
    const utm = utmZone(code)
    if (!utm) return null
    const key = utm.south ? 'geometry.projection.utmSouth' : 'geometry.projection.utmNorth'
    return t(key, { zone: utm.zone })
}

// The code is always shown, with the name when it has one.
export const projectionText = (code: number): string => {
    const name = nameOf(code)
    return name === null
        ? t('geometry.projection.bare', { code })
        : t('geometry.projection.coded', { name, code })
}
