import { afterEach, describe, expect, it, vi } from 'vitest'
import { jsonResponse } from '@/test/fixtures'
import { answer, serveUploads } from '@/test/uploads'

const at = async (path: string) => {
    history.replaceState(null, '', path)
    vi.resetModules()
    return {
        address: await import('@/api/address'),
        archives: await import('@/api/archives'),
        files: await import('@/api/files'),
        http: await import('@/api/http'),
        migrations: await import('@/api/migrations'),
        records: await import('@/api/records'),
        session: await import('@/api/session'),
        versions: await import('@/api/versions')
    }
}

const PREFIXES = [
    ['/_/', ''],
    ['/', ''],
    ['/tables', ''],
    ['/amer/_/tables/items', '/amer'],
    ['/tools/amer/_/', '/tools/amer']
]

const ADDRESSES = [
    ['/amer/_/tables', '/amer'],
    ['/', '']
]

afterEach(() => {
    history.replaceState(null, '', '/')
    vi.unstubAllGlobals()
})

describe('PREFIX', () => {
    it.each(PREFIXES)('reads the prefix of %s as "%s"', async (path, prefix) => {
        const { address } = await at(path)

        expect(address.PREFIX).toBe(prefix)
    })
})

describe.each(ADDRESSES)('with the address %s', (path, prefix) => {
    it('gives the links of the session', async () => {
        const { session } = await at(path)
        const returnTo = `${prefix}/_/tables`

        expect(session.LOGOUT_URL).toBe(`${prefix}/api/auth/logout`)
        expect(session.loginUrl(returnTo)).toBe(
            `${prefix}/api/auth/login?return_to=${encodeURIComponent(returnTo)}`
        )
    })

    it('fetches the API through getJson and sendJson', async () => {
        const { http } = await at(path)
        const stub = vi.fn(() => Promise.resolve(jsonResponse({ a: 1 })))
        vi.stubGlobal('fetch', stub)

        await http.getJson('/api/x')
        await http.sendJson('POST', '/api/x', { a: 1 })

        expect(stub).toHaveBeenNthCalledWith(1, `${prefix}/api/x`, expect.anything())
        expect(stub).toHaveBeenNthCalledWith(2, `${prefix}/api/x`, expect.anything())
    })

    it('opens the content sent by sendContent under the prefix', async () => {
        const { http } = await at(path)
        const requests = serveUploads()
        const sent = http.sendContent('/api/files?name=a.txt', new Blob(['abc']), {
            onProgress: vi.fn(),
            signal: new AbortController().signal
        })
        answer(requests[0], 201, '{}')

        await sent
        expect(requests[0].url).toBe(`${prefix}/api/files?name=a.txt`)
    })

    it('gives the addresses of the files, the archives and the migrations', async () => {
        const { archives, files, migrations } = await at(path)
        const file = files.readFile({
            id: 'f1',
            name: 'a.png',
            type: 'image/png',
            size: 3,
            digest: 'd1'
        })

        expect(files.contentUrl(file)).toBe(`${prefix}/api/files/f1?as=admin&v=d1`)
        expect(archives.archiveContentUrl('night')).toBe(`${prefix}/api/archives/night/content`)
        expect(migrations.migrationLink('m1')).toBe(`${prefix}/api/migrations/m1`)
    })

    it('gives the addresses of the tables and of the versions', async () => {
        const { records, versions } = await at(path)

        expect(records.tableAddress('items')).toBe(`${prefix}/api/table/items`)
        expect(versions.versionAddress('v1')).toBe(`${prefix}/api/v1`)
        expect(versions.versionUrl('v1')).toBe(`${window.location.origin}${prefix}/api/v1`)
    })
})

describe('createAppRouter', () => {
    it.each([
        ['/amer/_/tables', '/amer/_/tables/items'],
        ['/', '/_/tables/items']
    ])('resolves the table page of the address %s to %s', async (path, href) => {
        await at(path)
        const { createAppRouter } = await import('@/router')

        const router = createAppRouter()

        expect(router.resolve({ name: 'table', params: { table: 'items' } }).href).toBe(href)
    })
})
