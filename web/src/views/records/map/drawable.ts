// The codes of the projections the administration draws in. Apart from the conversion, so that
// proj4 is loaded with the map alone.
const CC_FIRST = 3942
const CC_LAST = 3950
// CC42 is 3942.
const CC_BASE = 3900
const UTM_ZONES = 60
const UTM_NORTH = 32600
const UTM_SOUTH = 32700

const CONIC = Array.from({ length: CC_LAST - CC_FIRST + 1 }, (_, index) => CC_FIRST + index)

// Proposed by name, the UTM zones apart.
export const COMMON_SRIDS: readonly number[] = [4326, 3857, 2154, ...CONIC, 2972, 2975, 4471, 5490]

export const ccZone = (code: number): number | null =>
    code >= CC_FIRST && code <= CC_LAST ? code - CC_BASE : null

export const utmZone = (code: number): { zone: number; south: boolean } | null => {
    for (const base of [UTM_NORTH, UTM_SOUTH]) {
        if (code > base && code <= base + UTM_ZONES) {
            return { zone: code - base, south: base === UTM_SOUTH }
        }
    }
    return null
}

export const canDraw = (srid: number): boolean =>
    COMMON_SRIDS.includes(srid) || utmZone(srid) !== null
