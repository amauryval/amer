import { describe, expect, it } from 'vitest'
import type { TableDescription } from '@/api/schema'
import { makeTable } from '@/test/server'
import { revokedRights } from '../hiddenFields'

const served = (given: Partial<TableDescription> = {}) => makeTable({ api: true, ...given })

describe('revokedRights', () => {
    it('lists a role removed', () => {
        expect(revokedRights(served({ roles: { a: 'read' } }), served({ roles: {} }))).toEqual([
            { role: 'a', removed: true }
        ])
    })

    it('lists a write reduced to a read', () => {
        expect(
            revokedRights(served({ roles: { a: 'write' } }), served({ roles: { a: 'read' } }))
        ).toEqual([{ role: 'a', removed: false }])
    })

    it('lists nothing for a right kept or raised', () => {
        expect(
            revokedRights(served({ roles: { a: 'read' } }), served({ roles: { a: 'write' } }))
        ).toEqual([])
        expect(
            revokedRights(served({ roles: { a: 'write' } }), served({ roles: { a: 'write' } }))
        ).toEqual([])
    })

    it('matches a role whatever the case', () => {
        expect(
            revokedRights(served({ roles: { A: 'write' } }), served({ roles: { a: 'write' } }))
        ).toEqual([])
        expect(
            revokedRights(served({ roles: { A: 'write' } }), served({ roles: { a: 'read' } }))
        ).toEqual([{ role: 'A', removed: false }])
    })

    it('lists every role of a table that stops being served', () => {
        expect(revokedRights(served({ roles: { a: 'read' } }), null)).toEqual([
            { role: 'a', removed: true }
        ])
        expect(
            revokedRights(served({ roles: { a: 'read' } }), makeTable({ roles: { a: 'read' } }))
        ).toEqual([{ role: 'a', removed: true }])
    })

    it('lists nothing for a table not served before, or a new one', () => {
        expect(revokedRights(makeTable({ roles: { a: 'write' } }), served())).toEqual([])
        expect(revokedRights(undefined, served())).toEqual([])
    })
})
