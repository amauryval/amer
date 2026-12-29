import { afterEach, describe, expect, it, vi, type Mock } from 'vitest'

import {
    createClient,
    createUserClient,
    playerUrl,
    type FileRecord
} from '../../../../internal/gen/testdata/client.gen'

function setupFile(fields: Partial<FileRecord> = {}): FileRecord {
    return {
        id: 'a',
        created_at: '2026-01-01T00:00:00Z',
        updated_at: '2026-01-01T00:00:00Z',
        _version: 1,
        name: 'a.png',
        type: 'image/png',
        url: '/api/files/a?v=d',
        size: 3,
        digest: 'd',
        private: false,
        width: null,
        height: null,
        ...fields
    }
}

function setupLink(url: string, type = 'link/video'): FileRecord {
    return setupFile({ name: 'a.html', type, url, size: null, digest: null })
}

function setupFetch(): Mock {
    const fetch = vi.fn(async () => new Response(JSON.stringify({ item: setupFile() })))
    vi.stubGlobal('fetch', fetch)
    return fetch
}

function setupCall(fetch: Mock): [string, RequestInit] {
    return fetch.mock.calls[0] as unknown as [string, RequestInit]
}

describe('playerUrl', () => {
    it.each([
        [
            'a watch page',
            'https://www.youtube.com/watch?v=dQw4w9WgXcQ',
            'https://www.youtube-nocookie.com/embed/dQw4w9WgXcQ'
        ],
        [
            'a youtu.be link',
            'https://youtu.be/dQw4w9WgXcQ',
            'https://www.youtube-nocookie.com/embed/dQw4w9WgXcQ'
        ],
        [
            'a short',
            'https://www.youtube.com/shorts/dQw4w9WgXcQ',
            'https://www.youtube-nocookie.com/embed/dQw4w9WgXcQ'
        ],
        [
            'a live',
            'https://www.youtube.com/live/dQw4w9WgXcQ',
            'https://www.youtube-nocookie.com/embed/dQw4w9WgXcQ'
        ],
        [
            'an embed',
            'https://www.youtube.com/embed/dQw4w9WgXcQ',
            'https://www.youtube-nocookie.com/embed/dQw4w9WgXcQ'
        ],
        ['a video of Vimeo', 'https://vimeo.com/123', 'https://player.vimeo.com/video/123'],
        [
            'a private video of Vimeo',
            'https://vimeo.com/123/ab12',
            'https://player.vimeo.com/video/123?h=ab12'
        ],
        [
            'a video of Dailymotion',
            'https://www.dailymotion.com/video/x7abc',
            'https://geo.dailymotion.com/player.html?video=x7abc'
        ],
        [
            'the player of Dailymotion',
            'https://geo.dailymotion.com/player.html?video=x7abc',
            'https://geo.dailymotion.com/player.html?video=x7abc'
        ]
    ])('is the player of %s', (_name, url, player) => {
        expect(playerUrl(setupLink(url))).toBe(player)
    })

    it.each([
        ['a playlist', 'https://www.youtube.com/embed/videoseries?list=x', 'link/page'],
        ['a channel', 'https://www.youtube.com/@chan', 'link/page'],
        ['a direct video file', 'https://cdn.example.test/a.mp4', 'link/video']
    ])('is no player for %s', (_name, url, type) => {
        expect(playerUrl(setupLink(url, type))).toBeNull()
    })

    it('is no player for a content', () => {
        expect(playerUrl(setupFile())).toBeNull()
    })
})

describe('fileUrl', () => {
    const client = createClient()

    it('addresses a content by its digest', () => {
        expect(client.fileUrl(setupFile())).toBe('/api/files/a?v=d')
    })

    it('asks the download of a content', () => {
        expect(client.fileUrl(setupFile(), { download: true })).toBe(
            '/api/files/a?v=d&download=true'
        )
    })

    it.each(['image/jpeg', 'image/png', 'image/webp'])('asks a %s reduced to a width', (type) => {
        expect(client.fileUrl(setupFile({ type }), { width: 512 })).toBe(
            '/api/files/a?v=d&width=512'
        )
    })

    it('asks the download of a reduced image after its width', () => {
        expect(client.fileUrl(setupFile(), { width: 512, download: true })).toBe(
            '/api/files/a?v=d&width=512&download=true'
        )
    })

    it.each(['application/pdf', 'image/gif'])('is not reduced for a %s', (type) => {
        expect(client.fileUrl(setupFile({ type }), { width: 512 })).toBe('/api/files/a?v=d')
    })

    it('is the address of a link', () => {
        expect(client.fileUrl(setupLink('https://a.test/a.html', 'link/page'))).toBe(
            'https://a.test/a.html'
        )
    })

    it('is the address of a link whatever the width', () => {
        expect(
            client.fileUrl(setupLink('https://a.test/a.html', 'link/page'), { width: 512 })
        ).toBe('https://a.test/a.html')
    })
})

describe('file writes', () => {
    const client = createUserClient()

    afterEach(() => {
        vi.unstubAllGlobals()
    })

    it('sends a content as its body and returns the item', async () => {
        const fetch = setupFetch()
        const content = new Blob(['hello'])

        await expect(client.sendFile(content, 'a.png', { private: true })).resolves.toEqual(
            setupFile()
        )

        const [path, init] = setupCall(fetch)
        expect(path).toBe('/api/files?name=a.png&private=true')
        expect(init).toMatchObject({ method: 'POST', body: content })
    })

    it('sends a link as its url and name', async () => {
        const fetch = setupFetch()

        await client.sendLink('https://youtu.be/dQw4w9WgXcQ', 'a', { private: true })

        const [path, init] = setupCall(fetch)
        expect(path).toBe('/api/files/links')
        expect(init.method).toBe('POST')
        expect(JSON.parse(init.body as string)).toEqual({
            url: 'https://youtu.be/dQw4w9WgXcQ',
            name: 'a',
            private: true
        })
    })

    it('changes the url of a link by its version', async () => {
        const fetch = setupFetch()

        await client.updateFile('a', 2, { url: 'https://a.test/b.html' })

        const [path, init] = setupCall(fetch)
        expect(path).toBe('/api/files/a')
        expect(init.method).toBe('PATCH')
        expect(JSON.parse(init.body as string)).toEqual({
            url: 'https://a.test/b.html',
            _version: 2
        })
    })

    it('deletes a file by its version', async () => {
        const fetch = setupFetch()

        await client.deleteFile('a', 2)

        const [path, init] = setupCall(fetch)
        expect(path).toBe('/api/files/a?_version=2')
        expect(init.method).toBe('DELETE')
    })
})
