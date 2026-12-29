import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import StorageBlock from '@/views/state/StorageBlock.vue'
import { leafTexts, makeStatus } from '@/test/fixtures'

const storage = makeStatus().storage

describe('StorageBlock', () => {
    it('shows the storage figures with their formatted values', () => {
        const wrapper = mount(StorageBlock, { props: { storage } })

        expect(leafTexts(wrapper)).toEqual(
            expect.arrayContaining([
                '1,5\u00a0Ko',
                '1\u00a0Mo',
                '42',
                '2,5',
                '1,23\u00a0ms',
                '12,5\u00a0ms'
            ])
        )
    })

    it('shows a dash for the group size and the commit timings before any commit', () => {
        const wrapper = mount(StorageBlock, { props: { storage: { ...storage, groups: 0 } } })

        expect(leafTexts(wrapper).filter((text) => text === '—')).toHaveLength(3)
    })
})
