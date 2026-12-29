import type { VueWrapper } from '@vue/test-utils'
import { afterEach, beforeEach, vi } from 'vitest'
import type { Archive, ArchiveList } from '@/api/archives'
import type { Job } from '@/api/jobs'
import { formatDate } from '@/i18n/formats'
import { jsonResponse } from '@/test/fixtures'
import { type Asked, makeSchema, openPage, readsOf, serveSchema } from '@/test/server'

export const MB = 1024 * 1024

export const anArchive = (given: Partial<Archive> = {}): Archive => ({
    name: 'a1',
    made_at: '2026-12-27T03:00:00Z',
    reason: 'night',
    bytes: 12 * MB,
    pinned: false,
    label: '',
    on_disk: true,
    on_storage: false,
    ...given
})

export const aList = (given: Partial<ArchiveList> = {}): ArchiveList => ({
    archives: [],
    storage: true,
    storage_error: false,
    next_at: null,
    ...given
})

export type ArchivesReply = { list: ArchiveList; jobs: Job[] } | 'down'

export const aReply = (list: Partial<ArchiveList> = {}, jobs: Job[] = []): ArchivesReply => ({
    list: aList(list),
    jobs
})

export const serveArchives = (replies: ArchivesReply[], action = jsonResponse({})) => {
    let reads = 0
    let reply = replies[0]
    return serveSchema(makeSchema(), ({ method, url }) => {
        if (method !== 'GET') return action
        if (url === '/api/archives') {
            reply = replies[Math.min(reads, replies.length - 1)]
            reads += 1
        }
        if (url !== '/api/archives' && url !== '/api/jobs') return undefined
        if (reply === 'down') return jsonResponse({ code: 'unavailable' }, 503)
        return jsonResponse(url === '/api/archives' ? reply.list : { jobs: reply.jobs })
    })
}

export const TIME = formatDate(anArchive().made_at)

export const listed = aReply({ archives: [anArchive()] })

export const archiveReads = (asked: Asked[]) => readsOf(asked, '/api/archives')

export const setupArchivesPage = () => {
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

    return async (replies: ArchivesReply[], action?: Response) => {
        const server = serveArchives(replies, action)
        const { wrapper } = await openPage('/archives')
        mounted = wrapper
        return { ...server, wrapper }
    }
}
