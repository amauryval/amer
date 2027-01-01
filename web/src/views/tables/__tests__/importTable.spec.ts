import { flushPromises, type VueWrapper } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { CSV_TYPE, PARQUET_TYPE } from '@/api/dataFiles'
import type { AmerFile } from '@/api/files'
import { GEOJSON_MAX_BYTES } from '@/api/layers'
import { formatSize } from '@/i18n/formats'
import { file } from '@/test/dataFiles'
import { jsonResponse, makeStatus } from '@/test/fixtures'
import {
    answer,
    choose,
    drop,
    input,
    LIMIT,
    serveUploads,
    sized,
    withLimit,
    type FakeRequest
} from '@/test/uploads'
import {
    dialog,
    isShown,
    makeSchema,
    makeTable,
    NBSP,
    openPage,
    press,
    screenText,
    serveSchema,
    type Asked
} from '@/test/server'
import { forgetMaxFileBytes } from '@/views/records/fileLimit'

const IMPORTED = '/files/f1/table?back=tables'
const KINDS = 'CSV, Parquet, GeoJSON, GeoPackage, KML ou Shapefile (.zip)'
const WRONG_KIND =
    'Seul un fichier CSV, Parquet, GeoJSON, GeoPackage, KML ou un Shapefile en .zip peut être importé.'

const saved = (given: Partial<AmerFile>) => JSON.stringify({ item: file(given) })

const importButton = () =>
    [...document.querySelectorAll('button')].find(({ textContent }) =>
        textContent?.includes('Importer un fichier')
    )

const dropZone = () => input().parentElement as HTMLElement

const weighed = (name: string, size: number) =>
    Object.defineProperty(new File([], name), 'size', { value: size })

const roomy = (asked: Asked) =>
    asked.url === '/api/status'
        ? jsonResponse({ ...makeStatus(), files: { max_bytes: GEOJSON_MAX_BYTES } })
        : undefined

describe('importing a table from the page of the tables', () => {
    let mounted: VueWrapper | undefined
    let requests: FakeRequest[]

    beforeEach(() => forgetMaxFileBytes())

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
        vi.unstubAllGlobals()
    })

    const open = async (schema = makeSchema({ items: makeTable() }), answer = withLimit()) => {
        serveSchema(schema, answer)
        requests = serveUploads()
        const page = await openPage('/tables')
        mounted = page.wrapper
        return page
    }

    const importing = async (answer = withLimit()) => {
        const page = await open(makeSchema({ items: makeTable() }), answer)
        await press('Importer un fichier')
        return page
    }

    it('offers the import in the header of the list', async () => {
        await open()

        expect(isShown('Importer un fichier')).toBe(true)
    })

    it('offers the import in the empty state too, which opens the dialog', async () => {
        await open(makeSchema())
        importButton()?.click()
        await flushPromises()

        expect(dialog()?.textContent).toContain(KINDS)
    })

    it('says the file serves the import alone, is removed after the configured delay, and lists the kinds taken', async () => {
        await importing()

        expect(dialog()?.textContent).toContain('supprimé après le délai défini dans Réglages')
        expect(dialog()?.textContent).toContain(KINDS)
    })

    it.each([
        ['a.csv', CSV_TYPE],
        ['b.PARQUET', PARQUET_TYPE],
        ['c.GeoParquet', PARQUET_TYPE],
        ['d.geojson', 'application/geo+json'],
        ['e.JSON', 'application/octet-stream'],
        ['f.gpkg', 'application/geopackage+sqlite3'],
        ['g.GPKG', 'application/geopackage+sqlite3'],
        ['h.KML', 'text/plain'],
        ['i.Zip', 'application/zip']
    ])('sends %s, then opens its table from the tables', async (name, type) => {
        const { router } = await importing()
        await choose([sized(name, 3, type)])

        expect(requests.map(({ url }) => url)).toEqual([`/api/files?name=${name}`])
        answer(requests[0], 201, saved({ id: 'f1', name, type }))
        await vi.waitFor(() => expect(router.currentRoute.value.fullPath).toBe(IMPORTED))
    })

    it('takes the first file dropped on the dialog alone', async () => {
        await importing()
        await drop([sized('a.csv', 3), sized('b.csv', 2)], dropZone())

        expect(requests.map(({ url }) => url)).toEqual(['/api/files?name=a.csv'])
    })

    it('ignores a drop while a file is sent', async () => {
        await importing()
        await choose([sized('a.csv', 3)])
        await drop([sized('b.csv', 2)], dropZone())

        expect(requests.map(({ url }) => url)).toEqual(['/api/files?name=a.csv'])
    })

    it.each([
        ['x.txt', 'text/plain'],
        ['g.fgb', 'application/octet-stream']
    ])(
        'refuses %s, of another kind, without sending it, and stays on the tables',
        async (name, type) => {
            const { router } = await importing()
            await choose([sized(name, 3, type)])

            expect(requests).toHaveLength(0)
            expect(screenText()).toContain(`${name}${NBSP}: ${WRONG_KIND}`)
            expect(router.currentRoute.value.path).toBe('/tables')
        }
    )

    it('refuses at the server a file of another kind, without navigating', async () => {
        const { router } = await importing()
        await choose([sized('a.csv', 3)])
        answer(requests[0], 201, saved({ id: 'f1', name: 'a.csv', type: 'text/plain' }))
        await flushPromises()

        expect(screenText()).toContain(`a.csv${NBSP}: ${WRONG_KIND}`)
        expect(router.currentRoute.value.path).toBe('/tables')
    })

    it('shows a refused sending with its message, and sends the same file again on retry', async () => {
        await importing()
        await choose([sized('a.csv', 3)])
        answer(requests[0], 500, '{"code":"unknown"}')
        await flushPromises()

        expect(screenText()).toContain(`a.csv${NBSP}: Une erreur est survenue.`)
        await press('Réessayer')

        expect(requests.map(({ url }) => url)).toEqual([
            '/api/files?name=a.csv',
            '/api/files?name=a.csv'
        ])
    })

    it('does not send a file over the limit', async () => {
        await importing()
        await choose([sized('big.csv', LIMIT + 1)])

        expect(requests).toHaveLength(0)
        expect(screenText()).toContain(
            `big.csv${NBSP}: Fichier trop lourd${NBSP}: ${formatSize(LIMIT)} au plus.`
        )
    })

    it.each(['big.geojson', 'big.JSON'])(
        'refuses %s over the GeoJSON limit, without sending it nor offering a retry',
        async (name) => {
            await importing()
            await choose([weighed(name, GEOJSON_MAX_BYTES + 1)])

            expect(requests).toHaveLength(0)
            expect(screenText()).toContain(
                `${name}${NBSP}: Un GeoJSON de plus de ${formatSize(GEOJSON_MAX_BYTES)} ne peut pas être importé${NBSP}: convertissez-le en GeoPackage.`
            )
            expect(isShown('Réessayer')).toBe(false)
        }
    )

    it('refuses a bare shapefile without sending it nor offering a retry', async () => {
        await importing()
        await choose([sized('x.shp', 3)])

        expect(requests).toHaveLength(0)
        expect(screenText()).toContain(
            `x.shp${NBSP}: Un .shp seul ne suffit pas${NBSP}: envoyez le .zip qui le contient avec ses fichiers compagnons (.dbf, .shx, .prj).`
        )
        expect(isShown('Réessayer')).toBe(false)
    })

    it('sends a GeoJSON of exactly the limit', async () => {
        await importing(roomy)
        await choose([weighed('ok.geojson', GEOJSON_MAX_BYTES)])

        expect(requests.map(({ url }) => url)).toEqual(['/api/files?name=ok.geojson'])
    })

    it('stops a sending, which aborts the request and keeps the tables', async () => {
        const { router } = await importing()
        await choose([sized('a.csv', 3)])
        const abort = vi.spyOn(requests[0], 'abort')
        await press('Arrêter l’envoi de a.csv')

        expect(abort).toHaveBeenCalled()
        expect(router.currentRoute.value.path).toBe('/tables')
    })

    it('aborts a sending when the dialog is closed, and keeps the tables', async () => {
        const { router } = await importing()
        await choose([sized('a.csv', 3)])
        const abort = vi.spyOn(requests[0], 'abort')
        document.querySelector<HTMLElement>('[data-dialog-close]')?.click()
        await flushPromises()

        expect(abort).toHaveBeenCalled()
        expect(router.currentRoute.value.path).toBe('/tables')
    })
})
