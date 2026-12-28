import { describe, expect, it } from 'vitest'
import type { FunctionAccess } from '@/api/schema'
import { NBSP } from '@/test/server'
import {
    accessOf,
    callerBadge,
    callerOf,
    functionDraft,
    functionFingerprint,
    lacksRole,
    placeFunctionProblems,
    withdrawnCallers,
    type Caller,
    type FunctionDraft
} from '@/views/channels/functionAccess'

const setupAccess = (given: Partial<FunctionAccess> = {}): FunctionAccess => ({
    public: false,
    users: false,
    roles: [],
    ...given
})

const setupDraft = (given: Partial<FunctionDraft> = {}): FunctionDraft => ({
    name: 'contact',
    caller: 'admin',
    roles: [],
    saved: setupAccess(),
    missing: false,
    ...given
})

const visitors = 'Les visiteurs sans connexion'
const users = 'Les personnes connectées'
const unlisted = 'Les personnes connectées qui n’ont aucun des rôles retenus'
const lost = (name: string) => `Le rôle «${NBSP}${name}${NBSP}»`

describe('the caller of a function', () => {
    it.each<[string, Caller, FunctionAccess]>([
        ['the administrator alone', 'admin', setupAccess()],
        ['the listed roles', 'roles', setupAccess({ roles: ['a'] })],
        ['the signed-in people', 'users', setupAccess({ users: true })],
        ['everyone', 'anyone', setupAccess({ public: true })],
        [
            'everyone, over the other grants',
            'anyone',
            setupAccess({ public: true, users: true, roles: ['a'] })
        ],
        [
            'the signed-in people, over the roles',
            'users',
            setupAccess({ users: true, roles: ['a'] })
        ]
    ])('%s is read as %s', (_name, caller, access) => {
        expect(callerOf(access)).toBe(caller)
    })

    it.each<[Caller, string[], FunctionAccess]>([
        ['admin', ['a'], setupAccess()],
        ['roles', ['a'], setupAccess({ roles: ['a'] })],
        ['users', ['a'], setupAccess({ users: true })],
        ['anyone', ['a'], setupAccess({ public: true })]
    ])('%s is written as its access', (caller, roles, access) => {
        expect(accessOf(caller, roles)).toEqual(access)
    })

    it('is kept with its roles and its missing flag from what is found', () => {
        expect(
            functionDraft('contact', { public: false, users: false, roles: ['a'], missing: true })
        ).toEqual({
            name: 'contact',
            caller: 'roles',
            roles: ['a'],
            saved: setupAccess({ roles: ['a'] }),
            missing: true
        })
    })
})

describe('the draft of a function', () => {
    it.each<[string, Caller, string[], boolean]>([
        ['roles with none', 'roles', [], true],
        ['roles with one', 'roles', ['a'], false],
        ['the administrator with none', 'admin', [], false]
    ])('lacks a role for %s', (_name, caller, roles, lacks) => {
        expect(lacksRole(setupDraft({ caller, roles }))).toBe(lacks)
    })

    it.each<[string, Partial<FunctionDraft>, Partial<FunctionDraft>, boolean]>([
        [
            'the roles in another order',
            { caller: 'roles', roles: ['a', 'b'] },
            { caller: 'roles', roles: ['b', 'a'] },
            true
        ],
        [
            'the roles of the administrator, not kept',
            { caller: 'admin', roles: ['a'] },
            { caller: 'admin' },
            true
        ],
        ['another caller', { caller: 'users' }, { caller: 'anyone' }, false],
        [
            'another role',
            { caller: 'roles', roles: ['a'] },
            { caller: 'roles', roles: ['b'] },
            false
        ]
    ])('the fingerprint tells %s', (_name, first, second, same) => {
        expect(
            functionFingerprint(setupDraft(first)) === functionFingerprint(setupDraft(second))
        ).toBe(same)
    })
})

describe('the callers a change takes away', () => {
    it.each<[string, FunctionAccess, FunctionAccess, string[]]>([
        [
            'everyone to signed in',
            setupAccess({ public: true }),
            setupAccess({ users: true }),
            [visitors]
        ],
        [
            'everyone to the roles',
            setupAccess({ public: true }),
            setupAccess({ roles: ['a'] }),
            [visitors, unlisted]
        ],
        [
            'everyone to the administrator',
            setupAccess({ public: true }),
            setupAccess(),
            [visitors, users]
        ],
        [
            'signed in to the roles',
            setupAccess({ users: true }),
            setupAccess({ roles: ['a'] }),
            [unlisted]
        ],
        ['signed in to the administrator', setupAccess({ users: true }), setupAccess(), [users]],
        [
            'a role removed, the others kept',
            setupAccess({ roles: ['a', 'b'] }),
            setupAccess({ roles: ['b'] }),
            [lost('a')]
        ],
        [
            'the roles to the administrator',
            setupAccess({ roles: ['a', 'b'] }),
            setupAccess(),
            [lost('a'), lost('b')]
        ],
        ['widened to everyone', setupAccess({ roles: ['a'] }), setupAccess({ public: true }), []],
        ['widened to signed in', setupAccess(), setupAccess({ users: true }), []],
        ['a role added', setupAccess({ roles: ['a'] }), setupAccess({ roles: ['a', 'b'] }), []],
        ['unchanged', setupAccess({ users: true }), setupAccess({ users: true }), []]
    ])('%s', (_name, before, after, lines) => {
        expect(withdrawnCallers(before, after)).toEqual(lines)
    })
})

describe('the badge of a caller in the list', () => {
    it.each<[Caller, string, string]>([
        ['admin', 'Administrateur', 'badge-ghost'],
        ['roles', 'Rôles', 'badge-info'],
        ['users', 'Connectés', 'badge-info'],
        ['anyone', 'Public', 'badge-success']
    ])('%s is badged %s', (caller, text, tone) => {
        expect(callerBadge(caller)).toEqual({ text, tone })
    })
})

describe('the placing of a refusal', () => {
    it.each<[string, Caller, string[], string, boolean]>([
        ['a role the function holds', 'roles', ['a'], 'roles.a', true],
        ['a role the function does not hold', 'roles', ['a'], 'roles.gone', false],
        ['a role while another caller is chosen', 'admin', ['a'], 'roles.a', false],
        ['a problem of the function', 'roles', ['a'], 'name', false]
    ])('%s is placed under its role only when held', (_name, caller, roles, path, under) => {
        const problem = { path, code: 'required', params: {} }
        const placed = placeFunctionProblems([problem], setupDraft({ caller, roles }))

        expect(placed.roles.has('a')).toBe(under)
        expect(placed.other).toEqual(under ? [] : [problem])
    })
})
