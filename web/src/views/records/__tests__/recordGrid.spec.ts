import { describe, expect, it } from 'vitest'
import { makeTable } from '@/test/server'
import { gridColumns } from '../recordGrid'

const named = makeTable({
    fields: [
        { name: 'n', type: 'integer' },
        { name: 'title', type: 'text' },
        { name: 'done', type: 'boolean' }
    ]
})
const unnamed = makeTable({
    fields: [
        { name: 'n', type: 'integer' },
        { name: 'done', type: 'boolean' }
    ]
})

describe('the columns of the grid', () => {
    it('puts the field naming the record first, the others next, the creation date last', () => {
        const { columns } = gridColumns(named, {})

        expect(columns.map(({ id }) => id)).toEqual(['title', 'n', 'done', 'created_at'])
    })

    it('names a record without a text field by its id, first and not sortable', () => {
        const { columns } = gridColumns(unnamed, {})

        expect(columns.map(({ id }) => id)).toEqual(['id', 'n', 'done', 'created_at'])
        expect(columns[0]).toMatchObject({ label: 'Identifiant (id)', ident: false })
        expect(columns[0]?.sortable).toBeFalsy()
    })

    it('reads the sort of the address, descending when it says so', () => {
        expect(gridColumns(named, { sort: '-n' }).sorted).toEqual({
            id: 'n',
            direction: 'descending'
        })
        expect(gridColumns(named, {}).sorted).toBeUndefined()
    })
})
