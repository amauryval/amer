import { flushPromises, type VueWrapper } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { TableDescription } from '@/api/schema'
import { jsonResponse } from '@/test/fixtures'
import {
    byLabel,
    dialog,
    isPlan,
    isShown,
    makeSchema,
    makeTable,
    openSchema,
    press,
    screenText,
    type,
    type Asked
} from '@/test/server'

const NBSP = '\u00a0'
const roleLabel = (name: string) => `Rôle «${NBSP}${name}${NBSP}»`
const refusedBy = (problems: object[]) => (asked: Asked) =>
    isPlan(asked) ? jsonResponse({ changes: true, lost: {}, problems }) : undefined
const served = (given: Partial<TableDescription> = {}) =>
    makeTable({ api: true, public: null, ...given })
const optionsOf = (label: string) =>
    [...byLabel(label).querySelectorAll('option')].map(({ textContent }) => textContent)
const removers = () => document.querySelectorAll('[aria-label^="Retirer le rôle"]').length
const suggestions = () =>
    [...document.querySelectorAll('datalist option')].map((option) => option.getAttribute('value'))
const enter = async (label: string) => {
    byLabel(label).dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }))
    await flushPromises()
}

describe('the roles of a channel', () => {
    let mounted: VueWrapper | undefined

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
        vi.unstubAllGlobals()
    })

    const open = async (
        tables: Record<string, TableDescription>,
        answer?: Parameters<typeof openSchema>[2]
    ) => {
        const { wrapper, ...server } = await openSchema(
            '/channels/tables/items',
            makeSchema(tables),
            answer
        )
        mounted = wrapper
        return server
    }

    it('lists each role with its right, which can be changed or removed', async () => {
        await open({ items: served({ roles: { a: 'read', b: 'write' } }) })

        expect(byLabel(roleLabel('a'))).toHaveProperty('value', 'read')
        expect(byLabel(roleLabel('b'))).toHaveProperty('value', 'write')
        expect(optionsOf(roleLabel('a'))).toEqual(['Lire', 'Lire et écrire'])
        await type(roleLabel('a'), 'write')
        expect(byLabel(roleLabel('a'))).toHaveProperty('value', 'write')
        await press('Retirer le rôle a')

        expect(isShown(roleLabel('a'))).toBe(false)
        expect(isShown(roleLabel('b'))).toBe(true)
    })

    describe('adding a role', () => {
        it('adds the name trimmed, with the right chosen, and clears the fields', async () => {
            await open({ items: served({ roles: { a: 'read' } }) })
            await type('Nom du rôle', '  c  ')
            await type('Droit du nouveau rôle', 'write')
            await press('Ajouter le rôle')

            expect(byLabel(roleLabel('c'))).toHaveProperty('value', 'write')
            expect(byLabel('Nom du rôle')).toHaveProperty('value', '')
            expect(byLabel('Droit du nouveau rôle')).toHaveProperty('value', 'read')
        })

        it('is done by Enter as well, with the read right by default', async () => {
            await open({ items: served() })
            await type('Nom du rôle', 'd')
            await enter('Nom du rôle')

            expect(byLabel(roleLabel('d'))).toHaveProperty('value', 'read')
        })
    })

    describe('a refused name', () => {
        it('is told beside the field, and nothing is added', async () => {
            await open({ items: served({ roles: { a: 'read' } }) })
            const before = removers()
            await press('Ajouter le rôle')

            expect(screenText()).toContain('Obligatoire.')
            expect(byLabel('Nom du rôle').getAttribute('aria-invalid')).toBe('true')
            expect(removers()).toBe(before)
        })

        it.each(['a', 'A'])('already in the list, %s is refused', async (name) => {
            await open({ items: served({ roles: { a: 'read' } }) })
            const before = removers()
            await type('Nom du rôle', name)
            await press('Ajouter le rôle')

            expect(screenText()).toContain('Ce rôle est déjà dans la liste.')
            expect(removers()).toBe(before)
        })

        it('is cleared when typing again', async () => {
            await open({ items: served({ roles: { a: 'read' } }) })
            await type('Nom du rôle', 'a')
            await press('Ajouter le rôle')
            await type('Nom du rôle', 'b')

            expect(screenText()).not.toContain('Ce rôle est déjà dans la liste.')
        })
    })

    it('suggests the roles of the other tables, once whatever the case, but not those held', async () => {
        await open({
            items: served({ roles: { a: 'read' } }),
            other: makeTable({ roles: { a: 'write', B: 'read' } }),
            more: makeTable({ roles: { b: 'write', c: 'read' } })
        })

        expect(suggestions()).toEqual(['B', 'c'])
    })

    describe('the change sent', () => {
        it('carries the roles and the realtime, dry run first', async () => {
            const { changes } = await open({ items: served({ roles: { a: 'read' } }) })
            await type('Nom du rôle', 'c')
            await type('Droit du nouveau rôle', 'write')
            await press('Ajouter le rôle')
            await press('Temps réel')
            await press('Enregistrer')

            const body = {
                version: 3,
                fields: [{ name: 'title', type: 'text' }],
                indexes: [],
                api: true,
                public: null,
                roles: { a: 'read', c: 'write' },
                realtime: true
            }
            expect(changes()).toEqual(
                ['?dry_run=true', ''].map((query) => ({
                    method: 'PUT',
                    url: `/api/schema/tables/items${query}`,
                    body
                }))
            )
        })

        it('keeps the roles of the table when only the realtime changes', async () => {
            const { changes } = await open({
                items: served({ roles: { a: 'write' }, realtime: false })
            })
            await press('Temps réel')
            await press('Enregistrer')

            expect(changes()[0]?.body).toMatchObject({ roles: { a: 'write' }, realtime: true })
        })
    })

    describe('the realtime switch', () => {
        it('says it has no effect while the API is off', async () => {
            await open({ items: served({ api: false, realtime: true }) })

            expect(screenText()).toContain('Sans effet tant que l’API est désactivée.')
        })

        it('says who reads a table served with a role and no public reading', async () => {
            await open({ items: served({ roles: { a: 'read' } }) })

            expect(screenText()).toContain(
                `Le public ne lit rien${NBSP}: la table est servie à l’administrateur et aux rôles.`
            )
        })

        it('says the administrator alone reads a table served with no role', async () => {
            await open({ items: served({ roles: {} }) })

            expect(screenText()).toContain('La table est servie à l’administrateur seul.')
        })
    })

    describe('a refusal of a role', () => {
        it.each([
            ['required', {}, 'Obligatoire.'],
            ['max', { max: 40 }, 'Au maximum 40.'],
            ['duplicate', {}, 'En double.'],
            ['read_only', {}, `C’est le rôle de l’administrateur${NBSP}: il peut déjà tout faire.`]
        ])('is shown beside the row of the role: %s', async (code, params, text) => {
            await open(
                { items: served({ roles: { a: 'read' } }) },
                refusedBy([{ path: 'roles.a', code, params }])
            )
            await press('Enregistrer')

            expect(byLabel(roleLabel('a')).closest('fieldset')?.textContent).toContain(text)
        })

        it('goes when the right changes', async () => {
            await open(
                { items: served({ roles: { a: 'read' } }) },
                refusedBy([{ path: 'roles.a', code: 'required', params: {} }])
            )
            await press('Enregistrer')
            expect(screenText()).toContain('Obligatoire.')

            await type(roleLabel('a'), 'write')

            expect(screenText()).not.toContain('Obligatoire.')
        })

        it('of a role not in the draft is told with the other problems', async () => {
            await open(
                { items: served({ roles: { a: 'read' } }) },
                refusedBy([{ path: 'roles.gone', code: 'required', params: {} }])
            )
            await press('Enregistrer')

            expect(screenText()).toContain('gone')
            expect(screenText()).toContain('Obligatoire.')
            expect(byLabel(roleLabel('a')).closest('fieldset')?.textContent).not.toContain(
                'Obligatoire.'
            )
        })
    })

    describe('the review of a right taken away', () => {
        it('opens for a role removed from a served table', async () => {
            const { changes } = await open({ items: served({ roles: { a: 'write', b: 'read' } }) })
            await press('Retirer le rôle a')
            await press('Enregistrer')

            expect(dialog()?.textContent).toContain(`«${NBSP}a${NBSP}»${NBSP}: plus aucun droit`)
            expect(changes()).toHaveLength(1)
        })

        it('opens for a write reduced to a read', async () => {
            const { changes } = await open({ items: served({ roles: { a: 'write' } }) })
            await type(roleLabel('a'), 'read')
            await press('Enregistrer')

            expect(dialog()?.textContent).toContain(
                `«${NBSP}a${NBSP}»${NBSP}: lecture seule, plus d’écriture`
            )
            expect(changes()).toHaveLength(1)
        })

        it('does not open for a right raised', async () => {
            const { changes } = await open({ items: served({ roles: { a: 'read' } }) })
            await type(roleLabel('a'), 'write')
            await press('Enregistrer')

            expect(dialog()).toBeNull()
            expect(changes()).toHaveLength(2)
        })

        it('does not open for a table not served', async () => {
            const { changes } = await open({ items: served({ api: false, roles: { a: 'write' } }) })
            await press('Retirer le rôle a')
            await press('Enregistrer')

            expect(dialog()).toBeNull()
            expect(changes()).toHaveLength(2)
        })
    })
})
