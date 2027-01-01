import { describe, expect, it } from 'vitest'
import { isShown, makeSchema, makeTable, press, screenText } from '@/test/server'
import {
    servedField,
    servedTable,
    setupApisPage,
    shopWith,
    stubClipboard,
    withShop
} from '@/test/apis'

const ORIGIN = window.location.origin
const INCLUDE = 'Copier GET /shop/api/v2/table/items?include=photos,tag'
const TAGS = servedTable('tags', [servedField('label')])
const ITEMS = servedTable('items', [servedField('tag'), servedField('pics', 'photos')], 'items', [
    'read',
    'create'
])
const ITEMS_READ = servedTable(
    'items',
    [servedField('tag'), servedField('pics', 'photos')],
    'items',
    ['read']
)

const photosSchema = (tagsApi = true) =>
    makeSchema({
        items: makeTable({
            api: true,
            fields: [
                { name: 'titre', type: 'text' },
                { name: 'pics', type: 'files' },
                { name: 'cover', type: 'file' },
                { name: 'tag', type: 'relation', table: 'tags' },
                { name: 'labels', type: 'relations', table: 'comments' }
            ]
        }),
        tags: makeTable({ api: tagsApi, fields: [{ name: 'label', type: 'text' }] }),
        comments: makeTable({ api: true, fields: [{ name: 'texte', type: 'text' }] })
    })

describe('the include address of a table', () => {
    const openApis = setupApisPage()

    it('lists the files and the relations of a table read, right after its list, in the schema order', async () => {
        await openApis(
            '/apis/shop',
            [withShop({ tables: [ITEMS, TAGS] })],
            undefined,
            photosSchema()
        )

        expect(screenText()).toContain('Lire avec les fichiers et les fiches liées')
        const prefix = '/shop/api/v2/table/items'
        const labels = [...document.querySelectorAll('button[aria-label]')]
            .map((button) => button.getAttribute('aria-label'))
            .filter(
                (label) =>
                    label?.startsWith(`Copier GET ${prefix}`) || label === `Copier POST ${prefix}`
            )
        expect(labels).toEqual([
            `Copier GET ${prefix}`,
            INCLUDE,
            `Copier GET ${prefix}/{id}`,
            `Copier POST ${prefix}`
        ])
    })

    it('says it reads the files alone when no relation is served', async () => {
        await openApis(
            '/apis/shop',
            [
                withShop({
                    tables: [
                        servedTable('items', [servedField('pics', 'photos')], 'items', ['read'])
                    ]
                })
            ],
            undefined,
            photosSchema()
        )

        expect(isShown('Copier GET /shop/api/v2/table/items?include=photos')).toBe(true)
        expect(screenText()).toContain('Lire avec les fichiers')
        expect(screenText()).not.toContain('fiches liées')
    })

    it('says it reads the relations alone when no file is served', async () => {
        await openApis(
            '/apis/shop',
            [
                withShop({
                    tables: [servedTable('items', [servedField('tag')], 'items', ['read']), TAGS]
                })
            ],
            undefined,
            photosSchema()
        )

        expect(isShown('Copier GET /shop/api/v2/table/items?include=tag')).toBe(true)
        expect(screenText()).toContain('Lire avec les fiches liées')
    })

    it('gives no include when the table is not read', async () => {
        await openApis(
            '/apis/shop',
            [
                withShop({
                    tables: [
                        servedTable('items', [servedField('pics', 'photos')], 'items', ['create'])
                    ]
                })
            ],
            undefined,
            photosSchema()
        )

        expect(screenText()).not.toContain('?include=')
    })

    it('leaves out a relation whose target is not served', async () => {
        await openApis(
            '/apis/shop',
            [withShop({ tables: [servedTable('items', [servedField('tag')], 'items', ['read'])] })],
            undefined,
            photosSchema()
        )

        expect(isShown('Copier GET /shop/api/v2/table/items?include=tag')).toBe(false)
        expect(screenText()).not.toContain('Lire avec les fiches liées')
    })

    it('leaves out a relation whose target API is off', async () => {
        await openApis(
            '/apis/shop',
            [
                withShop({
                    tables: [servedTable('items', [servedField('tag')], 'items', ['read']), TAGS]
                })
            ],
            undefined,
            photosSchema(false)
        )

        expect(isShown('Copier GET /shop/api/v2/table/items?include=tag')).toBe(false)
    })

    it('copies its own address, whole', async () => {
        const writeText = stubClipboard()
        await openApis(
            '/apis/shop',
            [withShop({ tables: [ITEMS_READ, TAGS] })],
            undefined,
            photosSchema()
        )
        await press(INCLUDE)

        expect(writeText.mock.calls).toEqual([
            [`${ORIGIN}/shop/api/v2/table/items?include=photos,tag`]
        ])
    })

    it('is offered on a frozen version too', async () => {
        await openApis('/apis/shop/v1', [shopWith([ITEMS_READ, TAGS])], undefined, photosSchema())

        expect(isShown('Copier GET /shop/api/v1/table/items?include=photos,tag')).toBe(true)
    })
})
