import { describe, expect, it } from 'vitest'
import { operatorsOf } from '../recordConditions'

describe('operatorsOf', () => {
    it('offers the emptiness and the filling of a geometry', () => {
        expect(operatorsOf({ name: 'place', type: 'geometry' })).toEqual(['empty', 'filled'])
    })

    it('offers no condition on a required geometry, which is never empty', () => {
        expect(operatorsOf({ name: 'place', type: 'geometry', required: true })).toEqual([])
    })
})
