import { describe, expect, it } from 'vitest'
import { isShown, press, screenText } from '@/test/server'
import {
    aMainApi,
    anApiList,
    servedField,
    servedTable,
    setupApisPage,
    shopWith,
    stubClipboard,
    withShop
} from '@/test/apis'

const ORIGIN = window.location.origin
const SOCKET = `ws://${window.location.host}/shop/ws?version=v2`
const ARTICLES = servedTable('items', [servedField('titre')], 'articles', ['read', 'create'])
const COMMENTS = servedTable('comments', [servedField('texte')], 'comments', ['read'])
const ARCHIVE = servedTable('archive', [servedField('titre')], 'archive', ['read'])

const shown = (lines: string[]) => lines.filter((line) => isShown(`Copier ${line}`))

describe('the addresses of an API version', () => {
    const openApis = setupApisPage()

    it('lists the calls each table allows, under the name it is served under', async () => {
        await openApis('/apis/shop', [withShop({ tables: [ARTICLES, COMMENTS] })])

        expect(
            shown([
                'GET /shop/api/v2/table/articles',
                'GET /shop/api/v2/table/articles/{id}',
                'POST /shop/api/v2/table/articles',
                'PATCH /shop/api/v2/table/articles/{id}',
                'DELETE /shop/api/v2/table/articles/{id}',
                'GET /shop/api/v2/table/comments',
                'POST /shop/api/v2/table/comments'
            ])
        ).toEqual([
            'GET /shop/api/v2/table/articles',
            'GET /shop/api/v2/table/articles/{id}',
            'POST /shop/api/v2/table/articles',
            'GET /shop/api/v2/table/comments'
        ])
    })

    it('lists every call of the main API for each table its API serves, at its current version', async () => {
        await openApis('/apis/main', [anApiList([aMainApi({ current: 'v4', versions: [] })])])

        const lines = ['items', 'comments'].flatMap((table) => [
            `GET /api/v4/table/${table}`,
            `GET /api/v4/table/${table}/{id}`,
            `POST /api/v4/table/${table}`,
            `PATCH /api/v4/table/${table}/{id}`,
            `DELETE /api/v4/table/${table}/{id}`
        ])
        expect(shown(lines)).toEqual(lines)
        expect(shown(['GET /api/v4/table/archive'])).toEqual([])
    })

    it('lists the calls of a frozen version under its own number', async () => {
        await openApis('/apis/shop/v1', [shopWith([ARTICLES])])

        expect(
            shown([
                'GET /shop/api/v1/table/articles',
                'GET /shop/api/v1/table/articles/{id}',
                'POST /shop/api/v1/table/articles'
            ])
        ).toEqual([
            'GET /shop/api/v1/table/articles',
            'GET /shop/api/v1/table/articles/{id}',
            'POST /shop/api/v1/table/articles'
        ])
        expect(shown(['GET /shop/api/v2/table/articles'])).toEqual([])
    })

    it('offers the batch, the real time and the description of a named API', async () => {
        await openApis('/apis/shop', [withShop({ tables: [ARTICLES] })])

        expect(isShown('Copier POST /shop/api/v2/batch')).toBe(true)
        expect(isShown(`Copier ${SOCKET}`)).toBe(true)
        expect(isShown('Copier GET /shop/api/v2/openapi.json')).toBe(true)
    })

    it('offers no batch when no write is allowed', async () => {
        await openApis('/apis/shop', [withShop({ tables: [COMMENTS] })])

        expect(isShown('Copier POST /shop/api/v2/batch')).toBe(false)
        expect(screenText()).not.toContain('Plusieurs écritures d’un coup')
    })

    it('offers no real time when no read is allowed', async () => {
        await openApis('/apis/shop', [
            withShop({
                tables: [servedTable('items', [servedField('titre')], 'articles', ['create'])]
            })
        ])

        expect(isShown(`Copier ${SOCKET}`)).toBe(false)
        expect(screenText()).not.toContain('Temps réel')
    })

    it('says a named API follows its current version when no number is given', async () => {
        await openApis('/apis/shop', [withShop({ tables: [ARTICLES] })])

        expect(screenText()).toContain(
            'Sans numéro, /shop/api répond toujours comme la version actuelle.'
        )
    })

    it('does not say so on a frozen version', async () => {
        await openApis('/apis/shop/v1', [shopWith([ARTICLES])])

        expect(screenText()).not.toContain('Sans numéro')
    })

    it('leaves out a table whose API is off', async () => {
        await openApis('/apis/shop', [withShop({ tables: [ARTICLES, ARCHIVE] })])

        expect(shown(['GET /shop/api/v2/table/archive'])).toEqual([])
        expect(screenText()).toContain('L’API de cette table est désactivée')
    })

    describe('the copy of an address', () => {
        it('copies the whole address of a call, without its method', async () => {
            const writeText = stubClipboard()
            await openApis('/apis/shop', [withShop({ tables: [ARTICLES] })])
            await press('Copier GET /shop/api/v2/table/articles')

            expect(writeText.mock.calls).toEqual([[`${ORIGIN}/shop/api/v2/table/articles`]])
        })

        it('copies the addresses of a table, each with its method', async () => {
            const writeText = stubClipboard()
            await openApis('/apis/shop', [withShop({ tables: [ARTICLES] })])
            await press('Copier les adresses de articles')

            expect(writeText.mock.calls).toEqual([
                [
                    [
                        `GET ${ORIGIN}/shop/api/v2/table/articles`,
                        `GET ${ORIGIN}/shop/api/v2/table/articles/{id}`,
                        `POST ${ORIGIN}/shop/api/v2/table/articles`
                    ].join('\n')
                ]
            ])
        })
    })
})
