import type { VueWrapper } from '@vue/test-utils'
import { mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { defineComponent } from 'vue'
import { usePolling } from '@/components/composables/usePolling'

type Pending = { signal: AbortSignal; resolve: (value: number) => void }

describe('usePolling', () => {
    let loads: Pending[]
    let mounted: VueWrapper | undefined

    const load = (signal: AbortSignal) =>
        new Promise<number>((resolve) => {
            loads.push({ signal, resolve })
        })

    const mountPolling = () => {
        const probe = defineComponent({
            setup: () => usePolling(load, () => 1000),
            render: () => null
        })
        const wrapper = mount(probe)
        mounted = wrapper
        return wrapper
    }

    beforeEach(() => {
        loads = []
        vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
    })

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
        vi.useRealTimers()
    })

    it('starts no second read while one is under way, and exactly one right after it ends', async () => {
        const wrapper = mountPolling()
        wrapper.vm.readAfresh()
        expect(loads).toHaveLength(1)

        loads[0].resolve(1)
        await vi.advanceTimersByTimeAsync(0)
        expect(loads).toHaveLength(2)

        loads[1].resolve(2)
        await vi.advanceTimersByTimeAsync(0)
        expect(loads).toHaveLength(2)
        await vi.advanceTimersByTimeAsync(1000)
        expect(loads).toHaveLength(3)
    })

    it('reads at once when none is under way', async () => {
        const wrapper = mountPolling()
        loads[0].resolve(1)
        await vi.advanceTimersByTimeAsync(0)

        wrapper.vm.readAfresh()

        expect(loads).toHaveLength(2)
    })

    it('aborts the read under way when left, and plans nothing more', async () => {
        const wrapper = mountPolling()

        wrapper.unmount()
        mounted = undefined
        expect(loads[0].signal.aborted).toBe(true)
        loads[0].resolve(1)
        await vi.advanceTimersByTimeAsync(60000)

        expect(loads).toHaveLength(1)
    })
})
