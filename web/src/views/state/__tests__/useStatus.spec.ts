import { mount, type VueWrapper } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { defineComponent } from 'vue'
import { useStatus } from '@/views/state/useStatus'
import { controlledFetch, jsonResponse, makeStatus, settle, setupParisClock } from '@/test/fixtures'

const probe = defineComponent({ setup: () => useStatus(), render: () => null })

const setVisibility = (state: DocumentVisibilityState) => {
    Object.defineProperty(document, 'visibilityState', { configurable: true, get: () => state })
    document.dispatchEvent(new Event('visibilitychange'))
}

describe('useStatus', () => {
    setupParisClock()

    let reads: ReturnType<typeof controlledFetch>
    let mounted: VueWrapper | undefined

    const mountStatus = () => {
        const wrapper = mount(probe)
        mounted = wrapper
        return wrapper
    }

    beforeEach(() => {
        reads = controlledFetch()
        setVisibility('visible')
    })

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
        Reflect.deleteProperty(document, 'visibilityState')
    })

    it('reads at mount, then 5 seconds after each answer', async () => {
        const wrapper = mountStatus()
        expect(reads.mock).toHaveBeenCalledTimes(1)
        expect(reads.mock).toHaveBeenCalledWith('/api/status', expect.anything())

        reads.answer(jsonResponse(makeStatus()))
        await settle()
        expect(wrapper.vm.status).toEqual(makeStatus())

        await vi.advanceTimersByTimeAsync(4999)
        expect(reads.mock).toHaveBeenCalledTimes(1)
        await vi.advanceTimersByTimeAsync(1)
        expect(reads.mock).toHaveBeenCalledTimes(2)
    })

    it('stops while hidden and reads at once when visible again', async () => {
        mountStatus()
        reads.answer(jsonResponse(makeStatus()))
        await settle()

        setVisibility('hidden')
        await vi.advanceTimersByTimeAsync(60000)
        expect(reads.mock).toHaveBeenCalledTimes(1)

        setVisibility('visible')
        expect(reads.mock).toHaveBeenCalledTimes(2)
    })

    it('never has two reads at a time', () => {
        const wrapper = mountStatus()

        void wrapper.vm.read()
        setVisibility('visible')

        expect(reads.mock).toHaveBeenCalledTimes(1)
    })

    it('unmounting clears the wait before the next read', async () => {
        const wrapper = mountStatus()
        reads.answer(jsonResponse(makeStatus()))
        await settle()

        wrapper.unmount()
        mounted = undefined
        await vi.advanceTimersByTimeAsync(60000)

        expect(reads.mock).toHaveBeenCalledTimes(1)
    })

    it('unmounting aborts the read under way without error, and stops listening to the page', async () => {
        const wrapper = mountStatus()

        wrapper.unmount()
        mounted = undefined
        await settle()
        setVisibility('hidden')
        setVisibility('visible')

        expect(reads.requests[0]?.signal?.aborted).toBe(true)
        expect(wrapper.vm.errorCode).toBeNull()
        expect(reads.mock).toHaveBeenCalledTimes(1)
    })

    it('counts a read unanswered for 10 seconds as unreachable, and reads again 5 seconds later', async () => {
        const wrapper = mountStatus()

        await vi.advanceTimersByTimeAsync(9999)
        expect(wrapper.vm.errorCode).toBeNull()
        await vi.advanceTimersByTimeAsync(1)
        expect(wrapper.vm.errorCode).toBe('unreachable')
        expect(reads.requests[0]?.signal?.aborted).toBe(true)

        await vi.advanceTimersByTimeAsync(5000)
        expect(reads.mock).toHaveBeenCalledTimes(2)
    })

    it('keeps the last status on a failure, and clears the error on the next success', async () => {
        const wrapper = mountStatus()
        reads.answer(jsonResponse(makeStatus()))
        await settle()
        await vi.advanceTimersByTimeAsync(5000)

        reads.answer(jsonResponse({ code: 'unavailable' }, 503))
        await settle()
        expect(wrapper.vm.errorCode).toBe('unavailable')
        expect(wrapper.vm.status).toEqual(makeStatus())

        await vi.advanceTimersByTimeAsync(5000)
        reads.answer(jsonResponse(makeStatus()))
        await settle()
        expect(wrapper.vm.errorCode).toBeNull()
    })
})
