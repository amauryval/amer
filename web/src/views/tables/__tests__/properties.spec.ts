import { describe, expect, it } from 'vitest'
import type { FieldType } from '@/api/schema'
import { reachableTypes } from '@/views/tables/properties'

const PLAIN: FieldType[] = ['text', 'integer', 'decimal', 'boolean', 'date', 'instant', 'json']

describe('the types a field may take', () => {
    it('are all of them, foreign keys apart, for a field not created yet', () => {
        expect(reachableTypes(undefined)).toEqual([...PLAIN, 'file', 'files'])
    })

    it.each<FieldType>(['file', 'files'])('are the two file types for a saved %s', (saved) => {
        expect(reachableTypes(saved)).toEqual(['file', 'files'])
    })

    it.each<FieldType>(['text', 'integer', 'relation'])(
        'are the plain types, files apart, for a saved %s',
        (saved) => {
            expect(reachableTypes(saved)).toEqual(PLAIN)
        }
    )
})
