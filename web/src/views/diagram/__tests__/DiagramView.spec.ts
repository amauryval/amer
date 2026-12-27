import { flushPromises, type VueWrapper } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { FieldDefinition, TableDescription } from '@/api/schema'
import { jsonResponse } from '@/test/fixtures'
import {
    byLabel,
    dialog,
    isShown,
    makeSchema,
    makeTable,
    openPage,
    press,
    screenText,
    serveSchema,
    type
} from '@/test/server'

const HANDLE = 'Créer une clé étrangère depuis items'

const pointer = (name: string, at: number, pointerId = 1) =>
    Object.assign(new MouseEvent(name, { bubbles: true, clientX: at, clientY: at }), { pointerId })

describe('the diagram of the tables', () => {
    let mounted: VueWrapper | undefined
    let under: Element | null = null

    beforeEach(() => {
        under = null
        Object.defineProperty(document, 'elementFromPoint', {
            configurable: true,
            value: () => under
        })
    })

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
        Reflect.deleteProperty(document, 'elementFromPoint')
        vi.unstubAllGlobals()
    })

    const title: FieldDefinition = { name: 'title', type: 'text' }

    const open = async (
        answer: (url: string) => Response | undefined = () => undefined,
        given: Partial<TableDescription> = {}
    ) => {
        const schema = makeSchema({
            items: makeTable({ fields: [title], ...given }),
            shop_orders: makeTable({
                component: 'shop',
                fields: [{ name: 'item', type: 'relation', table: 'items', on_delete: 'refuse' }]
            }),
            tags: makeTable()
        })
        const server = serveSchema(schema, ({ method, url }) =>
            method === 'PUT'
                ? (answer(url) ??
                  jsonResponse(
                      url.includes('dry_run')
                          ? { changes: true, lost: {}, problems: [] }
                          : { version: 9 }
                  ))
                : undefined
        )
        const page = await openPage('/diagram')
        mounted = page.wrapper
        return { server, router: page.router }
    }

    const card = (name: string) => document.querySelector(`[data-table="${name}"]`)

    const pull = async (onto: Element | null, end = 'pointerup') => {
        byLabel(HANDLE).dispatchEvent(pointer('pointerdown', 0))
        window.dispatchEvent(pointer('pointermove', 90))
        under = onto
        window.dispatchEvent(pointer('pointermove', 100))
        window.dispatchEvent(pointer(end, 100))
        await flushPromises()
    }

    const target = () => {
        const select = byLabel('Table référencée')
        return select instanceof HTMLSelectElement ? select.value : null
    }

    it('shows each table, its fields and its keys', async () => {
        await open()

        expect(document.querySelectorAll('[data-table]')).toHaveLength(3)
        expect(card('items')?.textContent).toMatch(/items\s*id\s*title\s*Texte/)
        expect(card('shop_orders')?.textContent).toContain('shop_orders.item → items.id')
        expect(document.querySelectorAll('svg path[stroke-width="1.5"]')).toHaveLength(1)
    })

    it('opens a table from the name of its card', async () => {
        await open()

        expect(card('items')?.querySelector('a')?.getAttribute('href')).toBe('/tables/items')
    })

    it('gives no handle to the table of a component', async () => {
        await open()

        expect(isShown(HANDLE)).toBe(true)
        expect(isShown('Créer une clé étrangère depuis shop_orders')).toBe(false)
    })

    it('creates the key pulled from a card onto another', async () => {
        const { server } = await open()
        await pull(card('tags'))
        expect(target()).toBe('tags')
        await press('Enregistrer')

        expect(server.changes().map(({ url }) => url)).toEqual([
            '/api/schema/tables/items?dry_run=true',
            '/api/schema/tables/items'
        ])
        expect(server.changes()[1]?.body).toMatchObject({
            fields: [title, { name: 'tags', type: 'relation', table: 'tags', on_delete: 'refuse' }]
        })
        expect(dialog()).toBeNull()
        expect(screenText()).toContain('Table enregistrée.')
    })

    it('keeps the roles and the realtime of the table changed', async () => {
        const { server } = await open(undefined, { roles: { a: 'write' }, realtime: true })
        await pull(card('tags'))
        await press('Enregistrer')

        expect(server.changes()[1]?.body).toMatchObject({
            roles: { a: 'write' },
            realtime: true
        })
    })

    it('chooses no table when the handle is pressed, or released on its own card', async () => {
        await open()
        await press(HANDLE)
        expect(target()).toBe('')
        await press('Annuler')
        await pull(card('items'))

        expect(target()).toBe('')
    })

    it.each([
        ['released elsewhere', 'pointerup'],
        ['interrupted', 'pointercancel']
    ])('does nothing when %s', async (_, end) => {
        await open()
        await pull(end === 'pointerup' ? document.body : card('tags'), end)

        expect(dialog()).toBeNull()
    })

    it('forgets the pull on Escape', async () => {
        await open()
        byLabel(HANDLE).dispatchEvent(pointer('pointerdown', 0))
        window.dispatchEvent(pointer('pointermove', 90))
        await flushPromises()
        expect(document.querySelector('path[stroke-dasharray]')).not.toBeNull()
        document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
        under = card('tags')
        window.dispatchEvent(pointer('pointerup', 100))
        await flushPromises()

        expect(document.querySelector('path[stroke-dasharray]')).toBeNull()
        expect(dialog()).toBeNull()
    })

    it('keeps what is typed when the key is refused, and says why', async () => {
        const problems = [{ path: 'fields.title', code: 'unique' }]
        const { server } = await open(() => jsonResponse({ changes: true, lost: {}, problems }))
        await pull(card('tags'))
        await type('Nom du champ', 'title')
        await press('Enregistrer')

        expect(server.changes()).toHaveLength(1)
        expect(target()).toBe('tags')
        expect(dialog()?.querySelector('.text-error')).not.toBeNull()
    })

    it('chooses the same table again after a conflict', async () => {
        const { server } = await open(() => jsonResponse({ code: 'conflict' }, 409))
        await pull(card('tags'))
        await press('Enregistrer')
        server.served.schema = { ...server.served.schema, version: 40 }
        await press('Relire le schéma')
        expect(target()).toBe('tags')
        await press('Enregistrer')

        expect(server.changes().at(-1)?.body).toMatchObject({ version: 40 })
    })

    it('closes after a conflict when its table is gone', async () => {
        const { server } = await open(() => jsonResponse({ code: 'conflict' }, 409))
        await pull(card('tags'))
        await press('Enregistrer')
        server.served.schema = makeSchema({ tags: makeTable() })
        await press('Relire le schéma')

        expect(dialog()).toBeNull()
    })

    it('is a tab beside the list, which tells the tables referenced', async () => {
        const { router } = await open()
        expect(document.querySelector('nav [aria-current="page"]')?.textContent).toContain('Schéma')
        await router.push('/tables')
        await flushPromises()

        expect(document.querySelector('nav [aria-current="page"]')?.textContent).toContain('Liste')
        expect(screenText()).toContain('→ items')
    })

    it('says that there is no table yet', async () => {
        serveSchema(makeSchema({}))
        mounted = (await openPage('/diagram')).wrapper

        expect(screenText()).toContain('Aucune table')
    })
})
