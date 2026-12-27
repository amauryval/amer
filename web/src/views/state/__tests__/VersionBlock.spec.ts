import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import VersionBlock from '@/views/state/VersionBlock.vue'
import { leafTexts, makeStatus, setupParisClock } from '@/test/fixtures'

const mountWithBuildDate = (build_date: string) =>
    mount(VersionBlock, { props: { version: { ...makeStatus().version, build_date } } })

describe('VersionBlock', () => {
    setupParisClock()

    it('shows Amer, the commit, the build date and SQLite with their values', () => {
        const wrapper = mountWithBuildDate('2026-12-27')

        expect(leafTexts(wrapper)).toEqual(
            expect.arrayContaining(['1.2.3', 'abc1234', '3.46.0', 'Amer', 'Commit', 'SQLite'])
        )
    })

    it('shows the build date as a day, with no time', () => {
        const wrapper = mountWithBuildDate('2026-12-27')

        expect(leafTexts(wrapper)).toContain('27/12/2026')
    })

    it('shows a dash for an unknown build date', () => {
        const wrapper = mountWithBuildDate('unknown')

        expect(leafTexts(wrapper)).toContain('—')
    })
})
