import { flushPromises, type VueWrapper } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { FieldDefinition, TableDescription } from '@/api/schema'
import { t } from '@/i18n/text'
import { card, dropOn, pointer, pull, stubDrops, unstubDrops } from '@/test/diagram'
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

describe('the diagram of the tables', () => {
    let mounted: VueWrapper | undefined

    beforeEach(stubDrops)

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
        unstubDrops()
        vi.unstubAllGlobals()
    })

    const title: FieldDefinition = { name: 'title', type: 'text' }

    const open = async (
        answer: (url: string) => Response | undefined = () => undefined,
        given: Partial<TableDescription> = {},
        path = '/diagram'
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
        const page = await openPage(path)
        mounted = page.wrapper
        return { server, router: page.router }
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
        await pull(HANDLE, card('tags'))
        expect(target()).toBe('tags')
        await press('Enregistrer')

        expect(server.changes().map(({ url }) => url)).toEqual([
            '/api/schema/tables/items?dry_run=true',
            '/api/schema/tables/items'
        ])
        expect(server.changes()[1]?.body).toMatchObject({
            fields: [
                title,
                { name: 'tags_id', type: 'relation', table: 'tags', on_delete: 'refuse' }
            ]
        })
        expect(dialog()).toBeNull()
        expect(screenText()).toContain('Table enregistrée.')
    })

    it('keeps the roles and the realtime of the table changed', async () => {
        const { server } = await open(undefined, { roles: { a: 'write' }, realtime: true })
        await pull(HANDLE, card('tags'))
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
        await pull(HANDLE, card('items'))

        expect(target()).toBe('')
    })

    it.each([
        ['released elsewhere', 'pointerup'],
        ['interrupted', 'pointercancel']
    ])('does nothing when %s', async (_, end) => {
        await open()
        await pull(HANDLE, end === 'pointerup' ? document.body : card('tags'), end)

        expect(dialog()).toBeNull()
    })

    it('forgets the pull on Escape', async () => {
        await open()
        byLabel(HANDLE).dispatchEvent(pointer('pointerdown', 0))
        window.dispatchEvent(pointer('pointermove', 90))
        await flushPromises()
        expect(document.querySelector('path[stroke-dasharray]')).not.toBeNull()
        document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
        dropOn(card('tags'))
        window.dispatchEvent(pointer('pointerup', 100))
        await flushPromises()

        expect(document.querySelector('path[stroke-dasharray]')).toBeNull()
        expect(dialog()).toBeNull()
    })

    it('keeps what is typed when the key is refused, and says why', async () => {
        const problems = [{ path: 'fields.title', code: 'unique' }]
        const { server } = await open(() => jsonResponse({ changes: true, lost: {}, problems }))
        await pull(HANDLE, card('tags'))
        await type('Nom du champ', 'title')
        await press('Enregistrer')

        expect(server.changes()).toHaveLength(1)
        expect(target()).toBe('tags')
        expect(dialog()?.querySelector('.text-error')).not.toBeNull()
    })

    it('chooses the same table again after a conflict', async () => {
        const { server } = await open(() => jsonResponse({ code: 'conflict' }, 409))
        await pull(HANDLE, card('tags'))
        await press('Enregistrer')
        server.served.schema = { ...server.served.schema, version: 40 }
        await press('Relire le schéma')
        expect(target()).toBe('tags')
        await press('Enregistrer')

        expect(server.changes().at(-1)?.body).toMatchObject({ version: 40 })
    })

    it('closes after a conflict when its table is gone', async () => {
        const { server } = await open(() => jsonResponse({ code: 'conflict' }, 409))
        await pull(HANDLE, card('tags'))
        await press('Enregistrer')
        server.served.schema = makeSchema({ tags: makeTable() })
        await press('Relire le schéma')

        expect(dialog()).toBeNull()
    })

    it('lists the tables referenced, in the list of the tables', async () => {
        const { router } = await open()
        await router.push('/tables')
        await flushPromises()

        expect(screenText()).toContain('→ items')
    })

    it('opens the table of a card, and Back brings the diagram back on that card', async () => {
        const { router } = await open()
        document.querySelector<HTMLElement>('[data-table="items"] a')?.click()
        await flushPromises()

        expect(router.currentRoute.value.fullPath).toBe('/tables/items')
        router.back()
        await flushPromises()
        expect(router.currentRoute.value.fullPath).toBe('/diagram?table=items')
    })

    it('gives the keyboard to the name of the card the address names', async () => {
        await open(undefined, {}, '/diagram?table=tags')

        expect(document.activeElement).toBe(card('tags')?.querySelector('a'))
    })

    it('ignores a table the address names that does not exist', async () => {
        await open(undefined, {}, '/diagram?table=nope')

        expect(document.querySelectorAll('[data-table]')).toHaveLength(3)
        expect(document.activeElement?.closest('[data-table]')).toBeNull()
    })

    it('asks before opening a table while a typed key is not saved', async () => {
        await open()
        await pull(HANDLE, card('tags'))
        await type('Nom du champ', 'label')
        document.querySelector<HTMLElement>('[data-table="items"] a')?.click()
        await flushPromises()

        expect(screenText()).toContain('Les abandonner')
    })

    it('shows a list of choices with its icon', async () => {
        await open(undefined, { fields: [title, { name: 'level', type: 'text', values: ['a'] }] })

        expect(isShown('Liste de choix')).toBe(true)
    })

    it('turns an existing field into the key, counts the values it empties, then saves on the table name', async () => {
        const { server } = await open((url) =>
            url.includes('dry_run')
                ? jsonResponse({ changes: true, lost: { title: 2 }, problems: [] })
                : undefined
        )
        await pull(HANDLE, card('tags'))
        const holder = [...byLabel('Champ').querySelectorAll('option')].find(
            (option) => option.textContent.trim() === 'title'
        )
        await type('Champ', holder?.value ?? '')
        expect(screenText()).toContain('seront vidées')
        await press('Enregistrer')

        expect(screenText()).toContain('2 enregistrements perdent leur valeur')
        await type(t('review.typeName', { name: 'items' }), 'items')
        await press('Confirmer')

        expect(server.changes().map(({ url }) => url)).toEqual([
            '/api/schema/tables/items?dry_run=true',
            '/api/schema/tables/items'
        ])
        expect(server.changes()[1]?.body).toMatchObject({
            fields: [{ name: 'title', type: 'relation', table: 'tags', on_delete: 'refuse' }]
        })
    })

    it('says that there is no table yet', async () => {
        serveSchema(makeSchema({}))
        mounted = (await openPage('/diagram')).wrapper

        expect(screenText()).toContain('Aucune table')
    })
})
