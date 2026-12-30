import { flushPromises, type VueWrapper } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { CSV_TYPE, PARQUET_TYPE } from '@/api/dataFiles'
import type { AmerFile } from '@/api/files'
import { formatSize } from '@/i18n/formats'
import { file } from '@/test/dataFiles'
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
    serveSchema
} from '@/test/server'

const IMPORTED = '/files/f1/table?back=tables'

const saved = (given: Partial<AmerFile>) => JSON.stringify({ item: file(given) })

const importButton = () =>
    [...document.querySelectorAll('button')].find(({ textContent }) =>
        textContent?.includes('Importer un fichier')
    )

const dropZone = () => input().parentElement as HTMLElement

describe('importing a table from the page of the tables', () => {
    let mounted: VueWrapper | undefined
    let requests: FakeRequest[]

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
        vi.unstubAllGlobals()
    })

    const open = async (schema = makeSchema({ items: makeTable() })) => {
        serveSchema(schema, withLimit())
        requests = serveUploads()
        const page = await openPage('/tables')
        mounted = page.wrapper
        return page
    }

    const importing = async () => {
        const page = await open()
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

        expect(dialog()?.textContent).toContain('CSV ou Parquet')
    })

    it('says the file serves the import alone, is removed after a day, and takes CSV or Parquet', async () => {
        await importing()

        expect(dialog()?.textContent).toContain('supprimé au bout d’un jour')
        expect(dialog()?.textContent).toContain('CSV ou Parquet')
    })

    it.each([
        ['a.csv', CSV_TYPE],
        ['b.PARQUET', PARQUET_TYPE],
        ['c.GeoParquet', PARQUET_TYPE]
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

    it('refuses a file of another kind without sending it, and stays on the tables', async () => {
        const { router } = await importing()
        await choose([sized('x.txt', 3, 'text/plain')])

        expect(requests).toHaveLength(0)
        expect(screenText()).toContain(
            `x.txt${NBSP}: Seul un fichier CSV ou Parquet peut être importé.`
        )
        expect(router.currentRoute.value.path).toBe('/tables')
    })

    it('refuses at the server a file of another kind, without navigating', async () => {
        const { router } = await importing()
        await choose([sized('a.csv', 3)])
        answer(requests[0], 201, saved({ id: 'f1', name: 'a.csv', type: 'text/plain' }))
        await flushPromises()

        expect(screenText()).toContain(
            `a.csv${NBSP}: Seul un fichier CSV ou Parquet peut être importé.`
        )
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
