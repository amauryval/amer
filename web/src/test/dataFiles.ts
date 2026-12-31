import { flushPromises, type VueWrapper } from '@vue/test-utils'
import { afterEach, vi } from 'vitest'
import type { FileColumns } from '@/api/dataFiles'
import type { AmerFile } from '@/api/files'
import type { Job } from '@/api/jobs'
import type { FileLayer, FileLayers } from '@/api/layers'
import type { Schema } from '@/api/schema'
import type { CopyReport } from '@/api/tableCopy'
import { jsonResponse } from './fixtures'
import { byLabel, makeSchema, openPage, serveSchema, type Asked } from './server'

export const FILE = '/api/files/a'
export const COLUMNS_URL = `${FILE}/columns?as=admin`
export const ROWS = `${FILE}/rows?`
export const ROWS_URL = `${ROWS}as=admin&limit=50`
export const CHECK_URL = `${FILE}/table/check`
export const TABLE_URL = `${FILE}/table`
export const JOBS_URL = '/api/jobs'
export const CANCEL_URL = `${JOBS_URL}/_table/cancel`
export const LAYERS_URL = `${FILE}/layers`

export type DataAnswer = (asked: Asked) => Response | Promise<Response> | undefined

export const file = (given: Partial<AmerFile> = {}): AmerFile => ({
    id: 'a',
    version: 1,
    name: 'cities.csv',
    type: 'text/csv',
    size: 2048,
    digest: 'digest-a',
    private: false,
    url: `${FILE}/content`,
    record: {},
    ...given
})

export const table = (given: Partial<FileColumns> = {}): FileColumns => ({
    columns: [
        { name: 'title', type: 'text', found: 'text' },
        { name: 'n', type: 'integer', found: 'integer' }
    ],
    rows: 2,
    ...given
})

export const row = (given: Record<string, unknown> = {}) => ({ title: 'one', n: 1, ...given })

export const report = (given: Partial<CopyReport> = {}): CopyReport => ({
    rows: 2,
    refused: 0,
    reasons: [],
    shapes: {},
    ...given
})

export const jobsAnswer = (...jobs: Job[]) => jsonResponse({ jobs })

export const geoFile = (given: Partial<AmerFile> = {}): AmerFile =>
    file({ name: 'cities.geojson', type: 'application/geo+json', ...given })

export const aLayer = (given: Partial<FileLayer> = {}): FileLayer => ({
    name: 'cities',
    rows: 2,
    columns: [
        { name: 'title', type: 'text' },
        { name: 'geom', type: 'geometry' }
    ],
    srid: 4326,
    ...given
})

export const layersOf = (...layers: FileLayer[]): FileLayers => ({ format: 'geojson', layers })

export const listing = (...items: AmerFile[]) => jsonResponse({ items, next: null })

export const invalidAnswer = (problems: object[]) =>
    jsonResponse({ code: 'invalid', params: { problems } }, 422)

export const sentTo = (asked: Asked[], url: string) =>
    asked.filter((request) => request.method === 'POST' && request.url === url)

export const bodyOf = (asked: Asked[], url: string) => sentTo(asked, url).at(-1)?.body

export const valueOf = (label: string, within: ParentNode = document) =>
    (byLabel(label, within) as HTMLInputElement).value

export const elapse = async (ms = 0) => {
    await vi.advanceTimersByTimeAsync(ms)
    await flushPromises()
}

const copyData: DataAnswer = ({ method, url }) => {
    if (method === 'POST' && url === CHECK_URL) return jsonResponse(report())
    if (method === 'POST' && url === TABLE_URL)
        return jsonResponse({ version: 4, table: 'cities' }, 202)
    if (method === 'POST' && url === CANCEL_URL) return jsonResponse({}, 202)
    if (method === 'GET' && url === JOBS_URL) return jobsAnswer()
    return undefined
}

const readData: DataAnswer = ({ method, url }) => {
    if (method !== 'GET') return undefined
    if (url.startsWith('/api/files?')) return listing(file())
    if (url === COLUMNS_URL) return jsonResponse(table())
    if (url === LAYERS_URL) return jsonResponse(layersOf(aLayer()))
    if (url.startsWith(ROWS))
        return jsonResponse({ items: [row(), row({ title: 'two', n: 2 })], next: null })
    return undefined
}

// Registers the cleanup of the pages mounted by the tests of the file, and returns how to open one.
export const setupDataFiles = () => {
    let mounted: VueWrapper | undefined

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
        vi.useRealTimers()
        vi.unstubAllGlobals()
        sessionStorage.clear()
    })

    return async (
        path: string,
        answer: DataAnswer = () => undefined,
        schema: Schema = makeSchema()
    ) => {
        mounted?.unmount()
        const server = serveSchema(
            schema,
            (asked) => answer(asked) ?? readData(asked) ?? copyData(asked)
        )
        const { router, wrapper } = await openPage(path)
        mounted = wrapper
        const urls = () =>
            server.asked
                .map(({ url }) => decodeURIComponent(url))
                .filter((url) => url.startsWith('/api/files'))
        return { ...server, router, wrapper, urls }
    }
}
