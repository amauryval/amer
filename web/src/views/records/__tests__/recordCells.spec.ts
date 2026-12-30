import { describe, expect, it } from 'vitest'
import type { FieldDefinition, Schema } from '@/api/schema'
import { cellOf } from '../recordCells'

const schema: Schema = { version: 1, tables: {}, functions: {} }

describe('cellOf', () => {
    it('gives a geometry in words', () => {
        const field: FieldDefinition = { name: 'place', type: 'geometry' }
        const record = { place: { type: 'Point', coordinates: [2.35, 48.85] } }

        expect(cellOf(schema, field, record, {})).toEqual({
            kind: 'text',
            text: 'Point (2,35\u00a0; 48,85)'
        })
    })
})
