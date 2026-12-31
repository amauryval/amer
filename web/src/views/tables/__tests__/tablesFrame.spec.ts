import { flushPromises, type VueWrapper } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { recordsSchema, setupRecords } from '@/test/records'
import {
    accept,
    byLabel,
    dialog,
    isShown,
    makeSchema,
    makeTable,
    menuLabelOf,
    openPage,
    press,
    pressInMenu,
    screenText,
    serveSchema,
    type,
    type Asked
} from '@/test/server'

const LEGEND = 'Qui peut lire la table'
const IMPORT = 'Importer un fichier'
const SERVE = 'Servir cette table par l’API'
const FIELD = 'title (obligatoire)'

const two = () => makeSchema({ items: makeTable({ records: 2 }), tags: makeTable() })

const legendWords = () =>
    [...document.querySelectorAll(`[aria-label="${LEGEND}"] li`)].map((item) =>
        item.textContent?.trim()
    )

const inDialog = (): ParentNode => dialog() ?? document

const fieldOf = (label: string) => byLabel(label) as HTMLInputElement

const rename = async (table: string, to: string) => {
    await pressInMenu(table, 'Renommer')
    await type('Nom de la table', to, inDialog())
    await press('Renommer')
}

describe('the list of the tables, on each of its tabs', () => {
    let mounted: VueWrapper | undefined

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
        vi.unstubAllGlobals()
    })

    const open = async (path: string) => {
        const page = await openPage(path)
        mounted = page.wrapper
        return page
    }

    it.each(['table', 'records-table', 'channel-table'])(
        'lists both tables, imports a file and names the three shapes of access, on the tab %s',
        async (tab) => {
            serveSchema(two())
            const { router } = await open('/tables/items')
            await router.push({ name: tab, params: { table: 'items' } })
            await flushPromises()

            expect(isShown(menuLabelOf('items'))).toBe(true)
            expect(isShown(menuLabelOf('tags'))).toBe(true)
            expect(isShown(IMPORT)).toBe(true)
            expect(isShown(LEGEND)).toBe(true)
            expect(legendWords()).toEqual(['Fermée', 'Réservée', 'Publique'])
        }
    )

    it('names no shape of access when the instance has no table', async () => {
        serveSchema(makeSchema({}))
        await open('/tables')

        expect(isShown(LEGEND)).toBe(false)
        expect(legendWords()).toEqual([])
    })

    it('names no shape of access on the functions list, though the instance has tables', async () => {
        serveSchema(
            makeSchema(
                { items: makeTable({ records: 2 }) },
                { functions: { contact: { public: true, users: false, roles: [] } } }
            )
        )
        await open('/channels')

        expect(screenText()).toContain('contact')
        expect(isShown(LEGEND)).toBe(false)
    })

    it.each(['records-table', 'channel-table'])(
        'keeps the open table at its address when another is renamed from its line, on the tab %s',
        async (tab) => {
            const server = serveSchema(two(), accept)
            const { router } = await open('/tables/items')
            await router.push({ name: tab, params: { table: 'items' } })
            await flushPromises()
            await rename('tags', 'labels')

            expect(server.changes().at(-1)).toMatchObject({
                method: 'PUT',
                url: '/api/schema/tables/labels'
            })
            expect(router.currentRoute.value.name).toBe(tab)
            expect(router.currentRoute.value.params.table).toBe('items')
        }
    )

    it.each(['records-table', 'channel-table'])(
        'keeps the open table at its address when another is deleted from its line, on the tab %s',
        async (tab) => {
            const server = serveSchema(two(), accept)
            const { router } = await open('/tables/items')
            await router.push({ name: tab, params: { table: 'items' } })
            await flushPromises()
            await pressInMenu('tags', 'Supprimer')
            server.served.schema = makeSchema({ items: makeTable({ records: 2 }) }, { version: 4 })
            await press('Confirmer')

            expect(router.currentRoute.value.name).toBe(tab)
            expect(router.currentRoute.value.params.table).toBe('items')
        }
    )

    it('stays on the records page when a table is renamed from its line, with no table opened', async () => {
        const server = serveSchema(two(), accept)
        const { router } = await open('/tables')
        await router.push({ name: 'records' })
        await flushPromises()
        await rename('items', 'things')

        expect(server.changes().at(-1)).toMatchObject({
            method: 'PUT',
            url: '/api/schema/tables/things'
        })
        expect(router.currentRoute.value.name).toBe('records')
    })

    it('keeps the draft of the table opened, and its switch, when another table is renamed from its line', async () => {
        serveSchema(two(), accept)
        const { router } = await open('/channels/tables/items')
        await press(SERVE)
        await rename('tags', 'labels')

        expect(router.currentRoute.value.fullPath).toBe('/channels/tables/items')
        expect(fieldOf(SERVE).checked).toBe(true)
    })

    it('saves a clean draft at the schema version served after another table is renamed', async () => {
        const server = serveSchema(two(), accept)
        await open('/channels/tables/items')
        server.served.schema = makeSchema(
            { items: makeTable({ records: 2 }), labels: makeTable() },
            { version: 4 }
        )
        await rename('tags', 'labels')
        await press(SERVE)
        await press('Enregistrer')

        expect(server.changes().at(-1)).toMatchObject({
            method: 'PUT',
            url: '/api/schema/tables/items',
            body: { version: 4 }
        })
    })
})

describe('the open record and the list of the records, when another table is renamed or dropped', () => {
    const read = setupRecords()
    const withNotes = () => makeSchema({ ...recordsSchema().tables, notes: makeTable() })
    const listReads = (asked: Asked[]) =>
        asked.filter(
            ({ method, url }) => method === 'GET' && url.startsWith('/api/table/items?as=admin')
        ).length

    it('keeps the record open at its address, with what is typed in it, when another table is renamed', async () => {
        const { router } = await read('/records/items/a', accept)
        await type(FIELD, 'two')
        await rename('tags', 'labels')

        expect(router.currentRoute.value.fullPath).toBe('/records/items/a')
        expect(fieldOf(FIELD).value).toBe('two')
    })

    it('keeps the record open, with what is typed in it, when another table is dropped', async () => {
        const { router } = await read('/records/items/a', accept, withNotes())
        await type(FIELD, 'two')
        await pressInMenu('notes', 'Supprimer')
        await press('Confirmer')

        expect(router.currentRoute.value.fullPath).toBe('/records/items/a')
        expect(fieldOf(FIELD).value).toBe('two')
    })

    it('reads the list of the records again when another table is renamed', async () => {
        const { asked } = await read('/records/items', accept)
        const before = listReads(asked)
        await rename('tags', 'labels')

        expect(listReads(asked)).toBe(before + 1)
    })
})
