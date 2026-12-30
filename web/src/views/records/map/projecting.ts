// Between the projection of a field and the degrees of WGS 84 the map is drawn in.
import proj4 from 'proj4'
import { canDraw, ccZone, utmZone } from './drawable'

// x, y and, when given, an altitude.
type Position = number[]

// x and y alone are converted. A position that cannot be gives NaN.
export interface Projection {
    toMap(position: Position): [number, number]
    fromMap(position: [number, number]): [number, number]
}

const METRES = '+towgs84=0,0,0,0,0,0,0 +units=m +no_defs'
const GRS80 = `+ellps=GRS80 ${METRES}`

const utm = (zone: number, south: boolean, datum: string) =>
    `+proj=utm +zone=${zone}${south ? ' +south' : ''} ${datum}`

const NAMED: Record<number, string> = {
    3857: 'EPSG:3857',
    2154: `+proj=lcc +lat_0=46.5 +lon_0=3 +lat_1=49 +lat_2=44 +x_0=700000 +y_0=6600000 ${GRS80}`,
    2972: utm(22, false, GRS80),
    2975: utm(40, true, GRS80),
    4471: utm(38, true, GRS80),
    5490: utm(20, false, GRS80)
}

const definitionOf = (srid: number): string | null => {
    const conic = ccZone(srid)
    if (conic !== null) {
        const parallels = `+lat_0=${conic} +lat_1=${conic - 0.75} +lat_2=${conic + 0.75}`
        const origin = `+x_0=1700000 +y_0=${(conic - 41) * 1000000 + 200000}`
        return `+proj=lcc ${parallels} +lon_0=3 ${origin} ${GRS80}`
    }
    const zoned = utmZone(srid)
    if (zoned) return utm(zoned.zone, zoned.south, '+datum=WGS84 +units=m +no_defs')
    return NAMED[srid] ?? null
}

// proj4 throws on a number that is not finite, and answers some positions with one.
const converted = (convert: (at: number[]) => number[], [x, y]: Position): [number, number] => {
    const none: [number, number] = [NaN, NaN]
    if (x === undefined || y === undefined) return none
    if (!Number.isFinite(x) || !Number.isFinite(y)) return none
    const [toX = NaN, toY = NaN] = convert([x, y])
    return Number.isFinite(toX) && Number.isFinite(toY) ? [toX, toY] : none
}

export const projectionOf = (srid: number): Projection | null => {
    if (!canDraw(srid)) return null
    if (srid === 4326) {
        const same = (at: number[]) => at
        return {
            toMap: (position) => converted(same, position),
            fromMap: (position) => converted(same, position)
        }
    }
    const definition = definitionOf(srid)
    if (definition === null) return null
    const converter = proj4('EPSG:4326', definition)
    return {
        toMap: (position) => converted((at) => converter.inverse(at), position),
        fromMap: (position) => converted((at) => converter.forward(at), position)
    }
}
