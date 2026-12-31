import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import DiagnosticsBlock from '@/views/state/DiagnosticsBlock.vue'
import { leafTexts, makeStatus } from '@/test/fixtures'

describe('DiagnosticsBlock', () => {
    it('shows the schema version and formatted maximum file size', () => {
        const status = makeStatus()
        const wrapper = mount(DiagnosticsBlock, {
            props: { files: { max_bytes: 1048576 }, schema: status.schema }
        })

        expect(leafTexts(wrapper)).toEqual(
            expect.arrayContaining([
                'Informations',
                'Version du schéma',
                '1',
                'Taille maximale d’un fichier',
                '1\u00a0Mo'
            ])
        )
    })

    it('omits the file limit when the status has no file information', () => {
        const status = makeStatus()
        const wrapper = mount(DiagnosticsBlock, { props: { schema: status.schema } })

        expect(leafTexts(wrapper)).not.toContain('Taille maximale d’un fichier')
    })
})
