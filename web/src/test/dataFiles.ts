import type { VueWrapper } from '@vue/test-utils'
import { afterEach, vi } from 'vitest'
import type { FileColumns } from '@/api/dataFiles'
import type { AmerFile } from '@/api/files'
import { jsonResponse } from './fixtures'
import { makeSchema, openPage, serveSchema, type Asked } from './server'

export const FILE = '/api/files/a'
export const COLUMNS_URL = `${FILE}/columns?as=admin`
export const ROWS = `${FILE}/rows?`
export const ROWS_URL = `${ROWS}as=admin&limit=50`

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

const readData: DataAnswer = ({ method, url }) => {
    if (method !== 'GET') return undefined
    if (url.startsWith('/api/files?')) return jsonResponse({ items: [file()], next: null })
    if (url === COLUMNS_URL) return jsonResponse(table())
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
    })

    return async (path: string, answer: DataAnswer = () => undefined) => {
        const server = serveSchema(makeSchema(), (asked) => answer(asked) ?? readData(asked))
        const { router, wrapper } = await openPage(path)
        mounted = wrapper
        const urls = () =>
            server.asked
                .map(({ url }) => decodeURIComponent(url))
                .filter((url) => url.startsWith('/api/files'))
        return { ...server, router, urls }
    }
}
