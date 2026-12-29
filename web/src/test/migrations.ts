import type { VueWrapper } from '@vue/test-utils'
import { afterEach, beforeEach, vi } from 'vitest'
import type { Migration, MigrationList } from '@/api/migrations'
import { jsonResponse } from '@/test/fixtures'
import { type Asked, makeSchema, openPage, readsOf, serveSchema } from '@/test/server'

export const SQL = 'ALTER TABLE items RENAME COLUMN nom TO titre;'

export const aMigration = (given: Partial<Migration> = {}): Migration => ({
    name: '20261229-161205_items_rename_nom_to_titre.sql',
    applied_at: '2026-12-29T16:12:05Z',
    origin: 'file',
    opened: [],
    missing: false,
    ...given
})

export const aMigrationList = (given: Partial<MigrationList> = {}): MigrationList => ({
    given: true,
    written: false,
    applied: [],
    ...given
})

export const serveMigrations = (
    replies: MigrationList[],
    action = jsonResponse({}),
    text = new Response(SQL)
) => {
    let reads = 0
    return serveSchema(makeSchema(), ({ method, url }) => {
        if (method === 'POST') return action
        if (url.startsWith('/api/migrations/')) return text
        if (url !== '/api/migrations') return undefined
        const reply = replies[Math.min(reads, replies.length - 1)]
        reads += 1
        return jsonResponse(reply)
    })
}

export const migrationReads = (asked: Asked[]) => readsOf(asked, '/api/migrations')

export const setupMigrationsPage = () => {
    let mounted: VueWrapper | undefined

    beforeEach(() => {
        vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
    })

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
        vi.useRealTimers()
        vi.unstubAllGlobals()
    })

    return async (replies: MigrationList[], action?: Response, text?: Response) => {
        const server = serveMigrations(replies, action, text)
        const { wrapper } = await openPage('/migrations')
        mounted = wrapper
        return { ...server, wrapper }
    }
}
