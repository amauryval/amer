import { describe, expect, it } from 'vitest'
import { searchGroups } from '@/components/shell/searchResults'
import { makeSchema, makeTable } from '@/test/server'

const FUNCTION = { public: false, users: true, roles: [] }

const SCHEMA = makeSchema(
    {
        notes: makeTable(),
        items: makeTable({ api: true, public: { fields: ['title'], where: {} } })
    },
    { functions: { 'send-items': FUNCTION } }
)

const idsOf = (query: string, schema = SCHEMA) => searchGroups(schema, query).map(({ id }) => id)
const labelsOf = (query: string, schema = SCHEMA) =>
    searchGroups(schema, query).flatMap(({ results }) => results.map(({ label }) => label))

describe('searchGroups', () => {
    it('gives the tables, the functions and the pages holding the query, in that order', () => {
        expect(idsOf('ite')).toEqual(['tables', 'functions'])
        expect(labelsOf('ite')).toEqual(['items', 'items', 'items', 'send-items'])
    })

    it('gives a table with its access and its record page', () => {
        const results = searchGroups(SCHEMA, 'items')[0]?.results
        expect(results?.slice(0, 1)).toEqual([
            {
                label: 'items',
                to: { name: 'records-table', params: { table: 'items' } },
                access: 'public'
            }
        ])
    })

    it('offers structure and exposure after the records result', () => {
        const results = searchGroups(SCHEMA, 'items')[0]?.results
        expect(results?.slice(1).map(({ to }) => to)).toEqual([
            { name: 'table', params: { table: 'items' } },
            { name: 'channel-table', params: { table: 'items' } }
        ])
    })

    it('gives a function with its channel page', () => {
        expect(searchGroups(SCHEMA, 'send')[0]?.results).toEqual([
            {
                label: 'send-items',
                to: { name: 'channel-function', params: { name: 'send-items' } }
            }
        ])
    })

    it('finds a page whatever the case and the accents of the query', () => {
        const [group] = searchGroups(SCHEMA, '  ETAT ')

        expect(group?.id).toBe('pages')
        expect(group?.results.map(({ label, to }) => [label, to])).toEqual([
            ['État', { name: 'state' }]
        ])
    })

    it('sorts the tables and the functions by name', () => {
        const schema = makeSchema(
            { zeta: makeTable(), alpha: makeTable() },
            { functions: { 'beta-run': FUNCTION, 'alpha-run': FUNCTION } }
        )

        expect(labelsOf('', schema).slice(0, 4)).toEqual(['alpha', 'zeta', 'alpha-run', 'beta-run'])
    })

    it('gives every group for an empty query', () => {
        expect(idsOf('  ')).toEqual(['tables', 'functions', 'pages'])
    })

    it('gives no group when nothing holds the query', () => {
        expect(searchGroups(SCHEMA, 'zzz')).toEqual([])
    })
})
