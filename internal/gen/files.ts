export interface FileChanges {
    name?: string
    private?: boolean
    url?: string
}

function filePath(id: string): string {
    return `/api/files/${encodeURIComponent(id)}`
}

// The address of the player of a video of a known host, null for any other file.
export function playerUrl(file: FileRecord): string | null {
    if (file.type !== 'link/video' || file.digest !== null) return null
    const { hostname, pathname, searchParams } = new URL(file.url)
    const host = hostname.replace(/\.$/, '')
    const on = (domain: string) => host === domain || host.endsWith(`.${domain}`)
    const found = (pattern: RegExp, text = pathname) => pattern.exec(text) ?? []

    if (on('youtu.be') || on('youtube.com') || on('youtube-nocookie.com')) {
        const [, id] = on('youtu.be')
            ? found(/^\/([\w-]{11})\/?$/)
            : pathname === '/watch'
              ? found(/^([\w-]{11})$/, searchParams.get('v') ?? '')
              : found(/^\/(?:shorts|live|embed)\/(?!videoseries)([\w-]{11})\/?$/)
        return id ? `https://www.youtube-nocookie.com/embed/${id}` : null
    }
    if (on('vimeo.com')) {
        const [, id, unlisted] = found(
            /^\/(?:video\/|channels\/[^/]+\/|groups\/[^/]+\/videos\/)?(\d+)(?:\/([0-9a-f]+))?\/?$/
        )
        if (!id) return null
        const [hash] = unlisted ? [unlisted] : found(/^[0-9a-f]+$/, searchParams.get('h') ?? '')
        return `https://player.vimeo.com/video/${id}${hash ? `?h=${hash}` : ''}`
    }
    if (on('dai.ly') || on('dailymotion.com')) {
        const [, id] = on('dai.ly')
            ? found(/^\/([A-Za-z0-9]+)\/?$/)
            : pathname === '/player.html'
              ? found(/^([A-Za-z0-9]+)$/, searchParams.get('video') ?? '')
              : found(/^\/(?:embed\/)?video\/([A-Za-z0-9]+)(?:_[^/]*)?\/?$/)
        return id ? `https://geo.dailymotion.com/player.html?video=${id}` : null
    }
    return null
}

// The contents the server reduces.
const reducible = ['image/jpeg', 'image/png', 'image/webp']

function fileAddresses(base: string) {
    return {
        // The url of a content holds its digest, so that a public one is kept; a link is its url.
        // The width reduces an image the server can reduce, and is left out for any other file.
        fileUrl(
            file: FileRecord,
            options: { width?: 256 | 512 | 1024; download?: boolean } = {}
        ): string {
            if (file.digest === null) return file.url
            const search = new URLSearchParams()
            if (options.width && reducible.includes(file.type)) {
                search.set('width', String(options.width))
            }
            if (options.download) search.set('download', 'true')
            const added = search.toString()
            return `${base}${file.url}${added === '' ? '' : `&${added}`}`
        }
    }
}

function fileWriter(send: Send) {
    async function item(path: string, init: RequestInit): Promise<FileRecord> {
        const response = await send(path, init)
        return ((await response.json()) as { item: FileRecord }).item
    }

    return {
        sendFile(
            content: Blob,
            name: string,
            options: { private?: boolean } = {}
        ): Promise<FileRecord> {
            const search = new URLSearchParams({ name })
            if (options.private) search.set('private', 'true')
            return item(`/api/files?${search.toString()}`, { method: 'POST', body: content })
        },

        sendLink(
            url: string,
            name: string,
            options: { private?: boolean } = {}
        ): Promise<FileRecord> {
            return item('/api/files/links', json('POST', { url, name, private: options.private }))
        },

        updateFile(id: string, version: number, changes: FileChanges): Promise<FileRecord> {
            return item(filePath(id), json('PATCH', { ...changes, _version: version }))
        },

        async deleteFile(id: string, version: number): Promise<void> {
            await send(`${filePath(id)}?_version=${version}`, { method: 'DELETE' })
        }
    }
}
