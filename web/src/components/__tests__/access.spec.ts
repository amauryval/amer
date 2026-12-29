import { describe, expect, it } from 'vitest'
import type { FunctionAccess, TableDefinition } from '@/api/schema'
import { type Access, accessOfFunction, accessOfTable } from '@/components/access'

const RULES = { fields: ['title'], where: {} }

describe('accessOfTable', () => {
    it.each<[string, Pick<TableDefinition, 'api' | 'public' | 'roles'>, Access]>([
        [
            'closed when the api is off, even with public rules',
            { api: false, public: RULES, roles: {} },
            'closed'
        ],
        [
            'closed when the api is off, even with roles',
            { api: false, public: null, roles: { ada: 'read' } },
            'closed'
        ],
        ['public when the rules are public', { api: true, public: RULES, roles: {} }, 'public'],
        [
            'public rather than roles when both are set',
            { api: true, public: RULES, roles: { ada: 'read' } },
            'public'
        ],
        [
            'roles when only roles give access',
            { api: true, public: null, roles: { ada: 'write' } },
            'roles'
        ],
        ['closed when served to nobody', { api: true, public: null, roles: {} }, 'closed']
    ])('gives %s', (_, table, access) => {
        expect(accessOfTable(table)).toBe(access)
    })
})

describe('accessOfFunction', () => {
    it.each<[string, FunctionAccess, Access]>([
        ['public when open to all', { public: true, users: false, roles: [] }, 'public'],
        [
            'public rather than roles when open to all',
            { public: true, users: true, roles: ['admin'] },
            'public'
        ],
        [
            'roles when the signed-in users may call it',
            { public: false, users: true, roles: [] },
            'roles'
        ],
        [
            'roles when some roles may call it',
            { public: false, users: false, roles: ['admin'] },
            'roles'
        ],
        ['closed when nobody may call it', { public: false, users: false, roles: [] }, 'closed']
    ])('gives %s', (_, given, access) => {
        expect(accessOfFunction(given)).toBe(access)
    })
})
