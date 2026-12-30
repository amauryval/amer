import { describe, expect, it } from 'vitest'
import type { FieldType } from '@/api/schema'
import { reachableTypes } from '@/views/tables/properties'

const PLAIN: FieldType[] = [
    'text',
    'integer',
    'decimal',
    'boolean',
    'date',
    'instant',
    'json',
    'geometry'
]
const PLAIN_NO_GEOMETRY = PLAIN.filter((type) => type !== 'geometry')

describe('the types a field may take', () => {
    it('are all of them, foreign keys apart, for a field not created yet', () => {
        expect(reachableTypes(undefined)).toEqual([...PLAIN, 'file', 'files'])
    })

    it.each<FieldType>(['file', 'files'])('are the two file types for a saved %s', (saved) => {
        expect(reachableTypes(saved)).toEqual(['file', 'files'])
    })

    it.each<FieldType>(['text', 'integer', 'relation'])(
        'are the plain types, files and geometry apart, for a saved %s',
        (saved) => {
            expect(reachableTypes(saved)).toEqual(PLAIN_NO_GEOMETRY)
        }
    )

    it('are the plain types, geometry included, for a saved json', () => {
        expect(reachableTypes('json')).toEqual(PLAIN)
    })

    it('are json and geometry for a saved geometry', () => {
        expect(reachableTypes('geometry')).toEqual(['json', 'geometry'])
    })
})
