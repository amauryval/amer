import type { VueWrapper } from '@vue/test-utils'
import { afterEach, vi } from 'vitest'
import type { Router } from 'vue-router'
import type { FieldDefinition, Schema } from '@/api/schema'
import { jsonResponse } from './fixtures'
import { makeSchema, makeTable, openPage, serveSchema, type Asked } from './server'

export const item = (given: object = {}) => ({
    id: 'a',
    created_at: '2026-01-31T10:00:00Z',
    updated_at: '2026-01-31T10:00:00Z',
    _version: 1,
    title: 'one',
    done: true,
    tag: 't1',
    ...given
})

export const included = { tags: { t1: { id: 't1', label: 'red' } } }

export type Answer = (asked: Asked) => Response | undefined

export const LIST_URL = '/api/table/items?as=admin&include=tag&limit=50'

// The address of the page, decoded.
export const addressOf = (router: Router) => decodeURIComponent(router.currentRoute.value.fullPath)

// The records of the table as the API serves them, the answers of the test first.
export const readRecords: Answer = ({ method, url }) => {
    if (method !== 'GET') return undefined
    if (url.startsWith('/api/table/items/')) return jsonResponse({ item: item(), included })
    if (url.startsWith('/api/table/items?'))
        return jsonResponse({ items: [item()], next: null, included })
    return undefined
}

export const recordsSchema = (fields: FieldDefinition[] = defaultFields): Schema =>
    makeSchema({
        items: makeTable({ fields }),
        tags: makeTable({ fields: [{ name: 'label', type: 'text' }] })
    })

const defaultFields: FieldDefinition[] = [
    { name: 'title', type: 'text', required: true },
    { name: 'done', type: 'boolean' },
    { name: 'tag', type: 'relation', table: 'tags' },
    { name: 'shape', type: '' }
]

// Registers the cleanup of the pages mounted by the tests of the file, and returns how to open one.
export const setupRecords = () => {
    let mounted: VueWrapper | undefined

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
        vi.useRealTimers()
        vi.unstubAllGlobals()
    })

    return async (path: string, answer: Answer = () => undefined, schema = recordsSchema()) => {
        const server = serveSchema(schema, (asked) => answer(asked) ?? readRecords(asked))
        const { router, wrapper } = await openPage(path)
        mounted = wrapper
        const urls = () =>
            server.asked
                .map(({ url }) => decodeURIComponent(url))
                .filter((url) => url.startsWith('/api/table/'))
        return { ...server, router, urls }
    }
}
