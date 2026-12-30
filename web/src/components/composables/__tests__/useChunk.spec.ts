import { describe, expect, it, vi } from 'vitest'
import { lazyChunk } from '@/components/composables/useChunk'

const items = ['a', 'b']

describe('lazyChunk', () => {
    it('loads the chunk once, however often it is asked for while and after loading', async () => {
        const chunk = vi.fn(() => Promise.resolve({ default: items }))
        const { content, failed, load } = lazyChunk<readonly string[]>(chunk)

        await Promise.all([load(), load()])
        await load()

        expect(chunk).toHaveBeenCalledTimes(1)
        expect(content.value).toEqual(items)
        expect(failed.value).toBe(false)
    })

    it('is failed when the chunk cannot be loaded', async () => {
        const { content, failed, load } = lazyChunk<readonly string[]>(() =>
            Promise.reject(new Error('offline'))
        )

        await load()

        expect(content.value).toBeNull()
        expect(failed.value).toBe(true)
    })

    it('loads again when asked after a failure, and is no longer failed', async () => {
        const chunk = vi
            .fn()
            .mockRejectedValueOnce(new Error('offline'))
            .mockResolvedValueOnce({ default: items })
        const { content, failed, load } = lazyChunk<readonly string[]>(chunk)

        await load()
        expect(failed.value).toBe(true)

        await load()

        expect(chunk).toHaveBeenCalledTimes(2)
        expect(content.value).toEqual(items)
        expect(failed.value).toBe(false)
    })
})
