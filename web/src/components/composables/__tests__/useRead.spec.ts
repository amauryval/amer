import type { VueWrapper } from '@vue/test-utils'
import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { defineComponent } from 'vue'
import { ApiError } from '@/api/http'
import { useRead } from '@/components/composables/useRead'

type Pending = {
    signal: AbortSignal
    resolve: (value: number) => void
    reject: (error: unknown) => void
}

describe('useRead', () => {
    let reads: Pending[]
    let mounted: VueWrapper | undefined

    const request = (signal: AbortSignal) =>
        new Promise<number>((resolve, reject) => {
            reads.push({ signal, resolve, reject })
        })

    const mountReading = () => {
        const probe = defineComponent({
            setup: () => useRead(request),
            render: () => null
        })
        const wrapper = mount(probe)
        mounted = wrapper
        return wrapper
    }

    beforeEach(() => {
        reads = []
    })

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
    })

    it('keeps the last answer and gives the code of a failed read', async () => {
        const wrapper = mountReading()
        reads[0].resolve(1)
        await flushPromises()

        wrapper.vm.read()
        reads[1].reject(new ApiError(500, 'boom'))
        await flushPromises()

        expect(wrapper.vm.value).toBe(1)
        expect(wrapper.vm.errorCode).toBe('boom')
    })

    it('gives unreachable for a failure that is no answer of the server', async () => {
        const wrapper = mountReading()

        reads[0].reject(new Error('network'))
        await flushPromises()

        expect(wrapper.vm.value).toBeNull()
        expect(wrapper.vm.errorCode).toBe('unreachable')
    })

    it('aborts the read under way when a second one starts, and keeps only the second answer', async () => {
        const wrapper = mountReading()

        wrapper.vm.read()
        expect(reads[0].signal.aborted).toBe(true)
        reads[1].resolve(2)
        await flushPromises()
        reads[0].resolve(1)
        await flushPromises()

        expect(wrapper.vm.value).toBe(2)
    })

    it.each([
        { name: 'an answer', settle: (pending: Pending) => pending.resolve(1) },
        {
            name: 'a failure',
            settle: (pending: Pending) => pending.reject(new ApiError(500, 'late'))
        }
    ])('drops $name arriving after the unmount', async ({ settle }) => {
        const wrapper = mountReading()

        wrapper.unmount()
        mounted = undefined
        expect(reads[0].signal.aborted).toBe(true)
        settle(reads[0])
        await flushPromises()

        expect(wrapper.vm.value).toBeNull()
        expect(wrapper.vm.errorCode).toBeNull()
    })
})
