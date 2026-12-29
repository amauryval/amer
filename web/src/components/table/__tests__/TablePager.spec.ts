import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import { formatNumber } from '@/i18n/formats'
import TablePager from '../TablePager.vue'

const pager = (given: object = {}) =>
    mount(TablePager, {
        props: { index: 0, last: false, busy: false, pageSize: 20, shown: 20, ...given }
    })

const button = (wrapper: ReturnType<typeof pager>, label: string) =>
    wrapper.find(`button[aria-label="${label}"]`)

describe('TablePager', () => {
    it('shows the rows of the page and the count of the table', () => {
        const wrapper = pager({ count: 1284 })

        expect(wrapper.text()).toContain(`1–20 sur ${formatNumber(1284)}`)
    })

    it('shows the range of the last page, short of a full one', () => {
        const wrapper = pager({ index: 63, last: true, shown: 4, count: 1264 })

        expect(wrapper.text()).toContain(
            `${formatNumber(1261)}–${formatNumber(1264)} sur ${formatNumber(1264)}`
        )
    })

    it('shows the number of the page without a count', () => {
        const wrapper = pager({ index: 2 })

        expect(wrapper.text()).toContain('Page 3')
    })

    it('shows the number of the page when the count is older than the rows', () => {
        const wrapper = pager({ count: 10 })

        expect(wrapper.text()).toContain('Page 1')
        expect(wrapper.text()).not.toContain('sur')
    })

    it('shows the number of the page when no row is shown', () => {
        const wrapper = pager({ shown: 0, count: 0 })

        expect(wrapper.text()).toContain('Page 1')
    })

    it('ends the pages at both ends', () => {
        expect(button(pager(), 'Page précédente').attributes('disabled')).toBeDefined()
        expect(button(pager({ last: true }), 'Page suivante').attributes('disabled')).toBeDefined()
        expect(
            button(pager({ index: 1 }), 'Page précédente').attributes('disabled')
        ).toBeUndefined()
    })

    it('holds both buttons while busy', () => {
        const wrapper = pager({ index: 1, busy: true })

        expect(button(wrapper, 'Page précédente').attributes('disabled')).toBeDefined()
        expect(button(wrapper, 'Page suivante').attributes('disabled')).toBeDefined()
    })

    it('emits previous and next on the buttons', async () => {
        const wrapper = pager({ index: 1 })
        await button(wrapper, 'Page précédente').trigger('click')
        await button(wrapper, 'Page suivante').trigger('click')

        expect(wrapper.emitted('previous')).toHaveLength(1)
        expect(wrapper.emitted('next')).toHaveLength(1)
    })
})
