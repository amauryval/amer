import { mount, type VueWrapper } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import StateView from '@/views/state/StateView.vue'
import {
    controlledFetch,
    jsonResponse,
    leafTexts,
    makeStatus,
    settle,
    setupParisClock
} from '@/test/fixtures'

describe('StateView', () => {
    setupParisClock()

    let reads: ReturnType<typeof controlledFetch>
    let mounted: VueWrapper | undefined

    const mountView = () => {
        const wrapper = mount(StateView)
        mounted = wrapper
        return wrapper
    }

    beforeEach(() => {
        reads = controlledFetch()
    })

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
    })

    it('shows the loading message until the first read answers', () => {
        const wrapper = mountView()

        expect(leafTexts(wrapper)).toContain('Chargement…')
    })

    it('shows the message of the code of a first failure, and reads again on retry', async () => {
        const wrapper = mountView()
        reads.answer(jsonResponse({ code: 'internal' }, 500))
        await settle()

        expect(wrapper.get('[role="alert"]').text()).toContain('Le serveur a rencontré une erreur.')
        await wrapper.get('[aria-label="Réessayer"]').trigger('click')
        expect(reads.mock).toHaveBeenCalledTimes(2)
    })

    it('keeps the last values when a refresh fails, and says when they date from', async () => {
        const wrapper = mountView()
        reads.answer(jsonResponse(makeStatus()))
        await settle()
        expect(leafTexts(wrapper)).not.toContain('Chargement…')

        await vi.advanceTimersByTimeAsync(5000)
        reads.answer(jsonResponse({ code: 'unavailable' }, 503))
        await settle()

        expect(wrapper.get('[role="alert"]').text()).toContain(
            'Le serveur ne répond plus. Dernières valeurs\u00a0: 14:32:05'
        )
        expect(wrapper.text()).toContain('abc1234')

        await vi.advanceTimersByTimeAsync(5000)
        reads.answer(jsonResponse(makeStatus()))
        await settle()
        expect(wrapper.find('[role="alert"]').exists()).toBe(false)
    })

    it('shows the realtime block with the open connections', async () => {
        const wrapper = mountView()
        reads.answer(jsonResponse({ ...makeStatus(), realtime: { connections: 3 } }))
        await settle()

        expect(wrapper.text()).toContain('Temps réel')
        expect(leafTexts(wrapper)).toEqual(expect.arrayContaining(['Connexions ouvertes', '3']))
    })

    it('has no realtime block without realtime figures', async () => {
        const wrapper = mountView()
        reads.answer(jsonResponse(makeStatus()))
        await settle()

        expect(wrapper.text()).not.toContain('Temps réel')
    })
})
