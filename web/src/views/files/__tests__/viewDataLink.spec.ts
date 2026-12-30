import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory } from 'vue-router'
import { readFile } from '@/api/files'
import type { RecordData } from '@/api/records'
import { createAppRouter } from '@/router'
import { jsonResponse } from '@/test/fixtures'
import { aFile, aLink, openFileRecord } from '@/test/files'
import { item, recordsSchema, setupRecords } from '@/test/records'
import { byLabel, isShown, makeSchema, press, serveSchema } from '@/test/server'
import ViewDataLink from '@/views/files/ViewDataLink.vue'

const CSV = 'text/csv'
const PARQUET = 'application/vnd.apache.parquet'
const dataFile = aFile({ id: 'c1', name: 'data.csv', type: CSV, digest: 'd3' })

const linkTo = () => {
    const target = new URL(
        byLabel('Voir les données').getAttribute('href') ?? '',
        'http://amer.test'
    )
    return { path: target.pathname, from: target.searchParams.get('from') }
}

describe('the link to the data of a file', () => {
    let mounted: VueWrapper | undefined

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
        vi.unstubAllGlobals()
    })

    const mountLink = async (file: RecordData, path = '/records/items/a?sort=-title') => {
        serveSchema(makeSchema())
        const router = createAppRouter(createMemoryHistory())
        await router.push(path)
        mounted = mount(ViewDataLink, {
            props: { file: readFile(file) },
            global: { plugins: [router] },
            attachTo: document.body
        })
        await flushPromises()
    }

    it.each([
        { kind: 'a CSV', file: dataFile },
        { kind: 'a Parquet', file: aFile({ id: 'p1', name: 'data.parquet', type: PARQUET }) }
    ])('is shown for $kind read as a table', async ({ file }) => {
        await mountLink(file)

        expect(isShown('Voir les données')).toBe(true)
    })

    it.each([
        { kind: 'a CSV that is a link', file: aFile({ type: CSV, digest: null }) },
        { kind: 'a Parquet that is a link', file: aFile({ type: PARQUET, digest: null }) },
        { kind: 'an image', file: aFile() },
        { kind: 'a PDF', file: aFile({ name: 'doc.pdf', type: 'application/pdf' }) },
        { kind: 'a link', file: aLink() }
    ])('is not shown for $kind', async ({ file }) => {
        await mountLink(file)

        expect(isShown('Voir les données')).toBe(false)
    })

    it('goes to the data of the file, with the address of the record as the way back', async () => {
        await mountLink(dataFile)

        expect(linkTo()).toEqual({ path: '/files/c1/data', from: '/records/items/a?sort=-title' })
    })

    describe('in the form of a record', () => {
        it('is shown beside a CSV of the record, and goes back to the record', async () => {
            const opened = await openFileRecord({}, [dataFile], ['c1'])
            mounted = opened.wrapper

            expect(linkTo()).toEqual({ path: '/files/c1/data', from: '/records/items/a' })
        })
    })

    describe('in the grid of the records', () => {
        const open = setupRecords()
        const withCsv = ({ method, url }: { method: string; url: string }) =>
            method === 'GET' && url.startsWith('/api/table/items?')
                ? jsonResponse({
                      items: [item({ pics: ['c1'] })],
                      next: null,
                      included: { _files: { c1: dataFile } }
                  })
                : undefined
        const schema = recordsSchema([
            { name: 'title', type: 'text' },
            { name: 'pics', type: 'files' }
        ])

        it('is shown in the cell of a CSV, and goes back to the list', async () => {
            await open('/records/items?sort=-title', withCsv, schema)

            expect(linkTo()).toEqual({
                path: '/files/c1/data',
                from: '/records/items?sort=-title'
            })
        })

        it('does not open the record when it is clicked', async () => {
            const { router } = await open('/records/items?sort=-title', withCsv, schema)
            await press('Voir les données')

            await vi.waitFor(() => expect(router.currentRoute.value.name).toBe('file-data'))
        })
    })
})
