import { describe, expect, it } from 'vitest'
import { projectionText } from '../projections'

describe('projectionText', () => {
    it.each([
        [4326, 'WGS 84 (EPSG:4326)'],
        [3942, 'CC42 (EPSG:3942)'],
        [32760, 'WGS 84, UTM 60 sud (EPSG:32760)'],
        [32661, 'EPSG:32661'],
        [27700, 'EPSG:27700']
    ])('shows the code %i with its name when it has one', (code, text) => {
        expect(projectionText(code)).toBe(text)
    })
})
