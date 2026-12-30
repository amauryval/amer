import { describe, expect, it } from 'vitest'
import { COMMON_SRIDS, canDraw } from '../drawable'
import { projectionOf, type Projection } from '../projecting'

const paris: [number, number] = [2.2945, 48.8582]
const zones = Array.from({ length: 9 }, (_, index) => 42 + index)

const projectionFor = (srid: number): Projection => {
    const projection = projectionOf(srid)
    if (projection === null) throw new Error(`no projection for ${srid}`)
    return projection
}

const expectNear = (actual: number[], expected: number[], digits: number) => {
    expect(actual).toHaveLength(expected.length)
    expected.forEach((value, index) => expect(actual[index]).toBeCloseTo(value, digits))
}

const areas: [number, [number, number]][] = [
    [4326, paris],
    [3857, paris],
    [2154, paris],
    ...zones.map((n): [number, [number, number]] => [3900 + n, [3, n]]),
    [2972, [-52, 4]],
    [2975, [56, -21]],
    [4471, [45, -13]],
    [5490, [-61, 15]]
]

describe('canDraw', () => {
    it.each([4326, 3857, 2154, 3942, 3950, 2972, 2975, 4471, 5490, 32601, 32660, 32701, 32760])(
        'draws in %i',
        (srid) => {
            expect(canDraw(srid)).toBe(true)
        }
    )

    it.each([3941, 3951, 32600, 32661, 27572])('does not draw in %i', (srid) => {
        expect(canDraw(srid)).toBe(false)
    })
})

describe('projectionOf', () => {
    it('has no projection for a code that cannot be drawn', () => {
        expect(projectionOf(27572)).toBeNull()
    })

    it.each<[number, number[]]>([
        [3857, [255422.57, 6250835.06]],
        [2154, [648237.1, 6862249.44]],
        [3949, [1648235.92, 8184472.51]],
        [32631, [448251.8, 5411932.68]]
    ])('projects Paris in %i', (srid, expected) => {
        expectNear(projectionFor(srid).fromMap(paris), expected, 1)
    })

    it.each(zones)('places the origin of the zone at latitude %i', (n) => {
        expectNear(
            projectionFor(3900 + n).fromMap([3, n]),
            [1700000, (n - 41) * 1000000 + 200000],
            0
        )
    })

    it.each(areas)('brings %i back to the position it was given', (srid, point) => {
        const projection = projectionFor(srid)

        expectNear(projection.toMap(projection.fromMap(point)), point, 7)
    })

    it('has an area for every common code', () => {
        expect(areas.map(([srid]) => srid)).toEqual(COMMON_SRIDS)
    })

    it('gives NaN for a position that is not finite', () => {
        expect(projectionFor(3857).toMap([NaN, 1])).toEqual([NaN, NaN])
    })

    it('is the identity for 4326, the altitude dropped', () => {
        const projection = projectionFor(4326)

        expect(projection.fromMap(paris)).toEqual(paris)
        expect(projection.toMap([2.35, 48.85, 35])).toEqual([2.35, 48.85])
    })
})
