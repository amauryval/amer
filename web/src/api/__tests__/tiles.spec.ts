import { afterEach, describe, expect, it, vi } from 'vitest'
import { jsonResponse } from '@/test/fixtures'

const at = async (path: string) => {
    history.replaceState(null, '', path)
    vi.resetModules()
    return import('@/api/tiles')
}

const FILTERS = [{ field: 'name', value: 'a' }]

afterEach(() => {
    history.replaceState(null, '', '/')
    vi.unstubAllGlobals()
})

describe('tileTemplate', () => {
    it('gives the absolute address of the tiles, its braces unencoded and the read query alone without filters', async () => {
        const { tileTemplate } = await at('/admin/tables')

        expect(tileTemplate('items', 'g', [])).toBe(
            `${window.location.origin}/api/table/items/tiles/g/{z}/{x}/{y}?as=admin`
        )
    })

    it('reads the prefix of the instance in the address', async () => {
        const { tileTemplate } = await at('/amer/admin/tables')

        expect(tileTemplate('items', 'g', [])).toBe(
            `${window.location.origin}/amer/api/table/items/tiles/g/{z}/{x}/{y}?as=admin`
        )
    })

    it('gives the filters after the read query', async () => {
        const { tileTemplate } = await at('/admin/tables')

        expect(tileTemplate('items', 'g', [...FILTERS, { field: 'size', value: '3' }])).toBe(
            `${window.location.origin}/api/table/items/tiles/g/{z}/{x}/{y}?as=admin&filter%5Bname%5D=a&filter%5Bsize%5D=3`
        )
    })
})

describe('getExtent', () => {
    it('asks the extent of the tiles with the filters and gives the answer', async () => {
        const { getExtent } = await at('/admin/tables')
        const body = { bounds: [1, 2, 3, 4], count: 5 }
        const stub = vi.fn(() => Promise.resolve(jsonResponse(body)))
        vi.stubGlobal('fetch', stub)

        const extent = await getExtent('items', 'g', FILTERS)

        expect(stub).toHaveBeenCalledWith(
            '/api/table/items/tiles/g?as=admin&filter%5Bname%5D=a',
            expect.anything()
        )
        expect(extent).toEqual(body)
    })

    it('gives no bounds when the TileJSON has none', async () => {
        const { getExtent } = await at('/admin/tables')
        vi.stubGlobal(
            'fetch',
            vi.fn(() => Promise.resolve(jsonResponse({ count: 0 })))
        )

        expect(await getExtent('items', 'g', FILTERS)).toEqual({ bounds: null, count: 0 })
    })
})
