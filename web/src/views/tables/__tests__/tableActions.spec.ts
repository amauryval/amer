import { flushPromises, type VueWrapper } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { Router } from 'vue-router'
import { jsonResponse } from '@/test/fixtures'
import {
    accept,
    byLabel,
    dialog,
    isPlan,
    isShown,
    makeSchema,
    makeTable,
    menuLabelOf,
    openMenu,
    openPage,
    plan,
    press,
    pressInMenu,
    screenText,
    serveSchema,
    type
} from '@/test/server'

const two = () => makeSchema({ items: makeTable({ records: 2 }), tags: makeTable() })

const inDialog = (): ParentNode => dialog() ?? document

const setupChoices = (table: string) => {
    localStorage.setItem(`amer.columns.${table}`, 'title')
    localStorage.setItem(`amer.widths.${table}`, '160')
}

describe('the menu of a table', () => {
    let mounted: VueWrapper | undefined

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
        localStorage.clear()
        vi.unstubAllGlobals()
    })

    const open = async (path: string) => {
        const page = await openPage(path)
        mounted = page.wrapper
        return page
    }

    const at = async (router: Router, name: string) => {
        await router.push({ name, params: { table: 'items' } })
        await flushPromises()
    }

    it('is on each line of the Tables page, and in the head of each tab', async () => {
        serveSchema(two())
        const { router } = await open('/tables')

        expect(isShown(menuLabelOf('items'))).toBe(true)
        expect(isShown(menuLabelOf('tags'))).toBe(true)
        for (const name of ['records-table', 'table', 'channel-table']) {
            await at(router, name)
            expect(isShown(menuLabelOf('items'))).toBe(true)
        }
    })

    it('is not on the lines of the lists of records and channels', async () => {
        serveSchema(two())
        const { router } = await open('/tables/items')

        for (const name of ['records-table', 'channel-table']) {
            await at(router, name)
            expect(isShown(menuLabelOf('tags'))).toBe(false)
        }
    })

    it('opens no table when its line is chosen by its menu', async () => {
        serveSchema(two())
        const { router } = await open('/tables')
        await openMenu('items')

        expect(router.currentRoute.value.name).toBe('tables')
    })

    it('duplicates from any tab, into the filled copy', async () => {
        serveSchema(two())
        const { router } = await open('/tables/items')
        await at(router, 'channel-table')
        await pressInMenu('items', 'Dupliquer')

        expect(router.currentRoute.value.name).toBe('tables')
        expect(byLabel('Nom de la table')).toHaveProperty('value', 'items_copie')
    })

    it('keeps its rename button off until the name is changed and not empty', async () => {
        serveSchema(two())
        await open('/tables/items')
        await pressInMenu('items', 'Renommer')
        expect(byLabel('Renommer')).toHaveProperty('disabled', true)

        await type('Nom de la table', '', inDialog())
        expect(byLabel('Renommer')).toHaveProperty('disabled', true)
        await type('Nom de la table', 'items', inDialog())
        expect(byLabel('Renommer')).toHaveProperty('disabled', true)
        await type('Nom de la table', 'things', inDialog())
        expect(byLabel('Renommer')).toHaveProperty('disabled', false)
    })

    it('refuses a taken name before asking the server', async () => {
        const server = serveSchema(two())
        await open('/tables/items')
        await pressInMenu('items', 'Renommer')
        await type('Nom de la table', 'tags', inDialog())
        await press('Renommer')

        expect(server.changes()).toEqual([])
        expect(byLabel('Nom de la table', inDialog()).getAttribute('aria-invalid')).toBe('true')
    })

    it('tells the problem of an invalid name', async () => {
        serveSchema(two(), (asked) =>
            isPlan(asked) ? plan({ problems: [{ path: 'name', code: 'name' }] }) : undefined
        )
        await open('/tables/items')
        await pressInMenu('items', 'Renommer')
        await type('Nom de la table', 'Bad Name', inDialog())
        await press('Renommer')

        expect(screenText()).toContain('Des lettres minuscules sans accent')
    })

    it.each(['table', 'channel-table', 'records-table'])(
        'renames an unserved table at once, and keeps the tab %s',
        async (tab) => {
            const server = serveSchema(two(), accept)
            const { router } = await open('/tables/items')
            await at(router, tab)
            await pressInMenu('items', 'Renommer')
            server.served.schema = makeSchema(
                { things: makeTable({ records: 2 }), tags: makeTable() },
                { version: 4 }
            )
            await type('Nom de la table', 'things', inDialog())
            await press('Renommer')

            expect(server.changes().at(-1)).toMatchObject({
                method: 'PUT',
                url: '/api/schema/tables/things',
                body: { was: 'items' }
            })
            expect(router.currentRoute.value.name).toBe(tab)
            expect(router.currentRoute.value.params.table).toBe('things')
        }
    )

    it('shows the plan of a served table, and renames it once confirmed', async () => {
        const server = serveSchema(
            makeSchema({ items: makeTable({ api: true }), tags: makeTable() }),
            accept
        )
        await open('/tables/items')
        await pressInMenu('items', 'Renommer')
        await type('Nom de la table', 'things', inDialog())
        await press('Renommer')

        expect(dialog()?.textContent).toContain('/api/table/items → /api/table/things')
        expect(server.changes()).toHaveLength(1)
        await press('Confirmer')
        expect(server.changes()).toHaveLength(2)
    })

    it.each([
        [
            { code: 'in_use', params: { table: 'items' } },
            'est nommée par une fonction du programme'
        ],
        [
            { code: 'referenced', params: { table: 'tags', field: 'parent' } },
            'y fait encore référence'
        ]
    ])('shows the refusal %j in the dialog, and keeps the name', async (failure, text) => {
        serveSchema(two(), (asked) => (isPlan(asked) ? jsonResponse(failure, 409) : undefined))
        await open('/tables/items')
        await pressInMenu('items', 'Renommer')
        await type('Nom de la table', 'things', inDialog())
        await press('Renommer')

        expect(screenText()).toContain(text)
        expect(byLabel('Nom de la table', inDialog())).toHaveProperty('value', 'things')
    })

    it('reads the schema again on a conflict, and keeps the name typed', async () => {
        serveSchema(two(), (asked) =>
            isPlan(asked)
                ? jsonResponse({ code: 'conflict', params: { version: 4 } }, 409)
                : undefined
        )
        await open('/tables/items')
        await pressInMenu('items', 'Renommer')
        await type('Nom de la table', 'things', inDialog())
        await press('Renommer')
        expect(screenText()).toContain('La version en place a changé entre-temps.')

        await press('Relire le schéma')
        expect(byLabel('Nom de la table', inDialog())).toHaveProperty('value', 'things')
    })

    it('cancels everything, and renames nothing', async () => {
        const server = serveSchema(two())
        await open('/tables/items')
        await pressInMenu('items', 'Renommer')
        await type('Nom de la table', 'things', inDialog())
        await press('Annuler')

        expect(dialog()).toBeNull()
        expect(server.changes()).toEqual([])
        expect(screenText()).not.toContain('Renommer la table')
    })

    it('asks first about a draft of the table not saved, and keeps all as it is on no', async () => {
        serveSchema(two())
        await open('/tables/items')
        await type('Nom du champ', 'label')
        await pressInMenu('items', 'Renommer')

        expect(dialog()?.textContent).toContain('Les abandonner')
        await press('Annuler')
        expect(screenText()).not.toContain('Renommer la table')
        expect(byLabel('Nom du champ')).toHaveProperty('value', 'label')
    })

    it('opens the rename once the draft not saved is discarded', async () => {
        serveSchema(two())
        await open('/tables/items')
        await type('Nom du champ', 'label')
        await pressInMenu('items', 'Renommer')
        await press('Confirmer')

        expect(screenText()).toContain('Renommer la table «\u00a0items\u00a0»')
    })

    it('does not ask about a draft of another table', async () => {
        serveSchema(two())
        await open('/tables/items')
        await type('Nom du champ', 'label')
        await pressInMenu('tags', 'Renommer')

        expect(screenText()).toContain('Renommer la table «\u00a0tags\u00a0»')
        expect(screenText()).not.toContain('Les abandonner')
    })

    it.each([
        ['table', 'tables'],
        ['records-table', 'records'],
        ['channel-table', 'channel-tables']
    ])('deleted from the tab %s, leads to %s', async (tab, page) => {
        const server = serveSchema(two(), accept)
        const { router } = await open('/tables/items')
        await at(router, tab)
        await pressInMenu('items', 'Supprimer')
        server.served.schema = makeSchema({ tags: makeTable() }, { version: 4 })
        await press('Confirmer')

        expect(router.currentRoute.value.name).toBe(page)
    })

    it('keeps the open table when another one is deleted from the list', async () => {
        const server = serveSchema(two(), accept)
        const { router } = await open('/tables/items')
        await pressInMenu('tags', 'Supprimer')
        server.served.schema = makeSchema({ items: makeTable({ records: 2 }) }, { version: 4 })
        await press('Confirmer')

        expect(router.currentRoute.value.name).toBe('table')
        expect(router.currentRoute.value.params.table).toBe('items')
    })

    it('shows the save action as its icon alone', async () => {
        serveSchema(two())
        await open('/tables/items')
        const save = byLabel('Enregistrer')

        expect(save.getAttribute('title')).toBe('Enregistrer')
        expect(save.textContent?.trim()).toBe('')
    })

    it('moves the choices of a table to its new name once the rename is confirmed', async () => {
        const server = serveSchema(
            makeSchema({ items: makeTable({ api: true }), tags: makeTable() }),
            accept
        )
        setupChoices('items')
        await open('/tables/items')
        await pressInMenu('items', 'Renommer')
        await type('Nom de la table', 'things', inDialog())
        await press('Renommer')
        await press('Confirmer')

        expect(server.changes()).toHaveLength(2)
        expect(localStorage.getItem('amer.columns.things')).toBe('title')
        expect(localStorage.getItem('amer.widths.things')).toBe('160')
        expect(localStorage.getItem('amer.columns.items')).toBeNull()
        expect(localStorage.getItem('amer.widths.items')).toBeNull()
    })

    it('forgets the choices of a table once its removal is confirmed, and no other', async () => {
        const server = serveSchema(two(), accept)
        setupChoices('items')
        setupChoices('tags')
        await open('/tables/items')
        await pressInMenu('items', 'Supprimer')
        server.served.schema = makeSchema({ tags: makeTable() }, { version: 4 })
        await press('Confirmer')

        expect(localStorage.getItem('amer.columns.items')).toBeNull()
        expect(localStorage.getItem('amer.widths.items')).toBeNull()
        expect(localStorage.getItem('amer.columns.tags')).toBe('title')
        expect(localStorage.getItem('amer.widths.tags')).toBe('160')
    })

    it('keeps the choices of a table whose rename is cancelled', async () => {
        serveSchema(makeSchema({ items: makeTable({ api: true }), tags: makeTable() }), accept)
        setupChoices('items')
        await open('/tables/items')
        await pressInMenu('items', 'Renommer')
        await type('Nom de la table', 'things', inDialog())
        await press('Renommer')
        await press('Annuler')

        expect(localStorage.getItem('amer.columns.items')).toBe('title')
        expect(localStorage.getItem('amer.widths.items')).toBe('160')
        expect(localStorage.getItem('amer.columns.things')).toBeNull()
    })

    it('keeps the choices of a table whose rename the server refuses', async () => {
        serveSchema(two(), (asked) =>
            isPlan(asked)
                ? jsonResponse({ code: 'in_use', params: { table: 'items' } }, 409)
                : undefined
        )
        setupChoices('items')
        await open('/tables/items')
        await pressInMenu('items', 'Renommer')
        await type('Nom de la table', 'things', inDialog())
        await press('Renommer')

        expect(localStorage.getItem('amer.columns.items')).toBe('title')
        expect(localStorage.getItem('amer.widths.items')).toBe('160')
        expect(localStorage.getItem('amer.columns.things')).toBeNull()
    })

    it('keeps the choices of a table whose removal is cancelled', async () => {
        serveSchema(two(), accept)
        setupChoices('items')
        await open('/tables/items')
        await pressInMenu('items', 'Supprimer')
        await press('Annuler')

        expect(localStorage.getItem('amer.columns.items')).toBe('title')
        expect(localStorage.getItem('amer.widths.items')).toBe('160')
    })
})
