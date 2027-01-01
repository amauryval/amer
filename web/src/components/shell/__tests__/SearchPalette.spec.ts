import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory } from 'vue-router'
import SearchPalette from '@/components/shell/SearchPalette.vue'
import { createAppRouter } from '@/router'
import {
    byLabel,
    dialog,
    makeSchema,
    makeTable,
    press,
    screenText,
    serveSchema,
    type
} from '@/test/server'

const FIELD = 'Chercher une table, une fonction ou une page'

const SCHEMA = makeSchema(
    {
        notes: makeTable(),
        items: makeTable({ api: true, public: { fields: ['title'], where: {} } })
    },
    { functions: { 'send-items': { public: false, users: true, roles: [] } } }
)

const resultLabels = () =>
    [...document.querySelectorAll('[role="option"] > .truncate')].map((label) => label.textContent)

const keyOn = async (target: Element | null | undefined, key: string) => {
    target?.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true }))
    await flushPromises()
}

describe('SearchPalette', () => {
    let mounted: VueWrapper | undefined
    let router: ReturnType<typeof createAppRouter>

    const openPalette = async () => {
        const wrapper = mount(SearchPalette, {
            global: { plugins: [router] },
            attachTo: document.body
        })
        mounted = wrapper
        await flushPromises()
        return wrapper
    }

    const shortcut = async () => {
        window.dispatchEvent(new KeyboardEvent('keydown', { key: 'k', ctrlKey: true }))
        await flushPromises()
    }

    const search = async (text: string) => {
        await type(FIELD, text)
    }

    beforeEach(async () => {
        serveSchema(SCHEMA)
        router = createAppRouter(createMemoryHistory())
        await router.push('/')
    })

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
        vi.unstubAllGlobals()
    })

    it('stays closed until Ctrl+K is pressed', async () => {
        await openPalette()

        expect(dialog()).toBeNull()
        await shortcut()
        expect(dialog()).not.toBeNull()
    })

    it('opens from its button', async () => {
        await openPalette()

        await press('Rechercher')

        expect(dialog()).not.toBeNull()
    })

    it.each<[string, string[]]>([
        ['ite', ['items', 'items', 'items', 'send-items']],
        ['send', ['send-items']],
        ['etat', ['État']]
    ])('finds the tables, functions and pages holding %s', async (query, labels) => {
        await openPalette()
        await shortcut()

        await search(query)

        expect(resultLabels()).toEqual(labels)
    })

    it('opens the result chosen with the arrows and Enter, then closes', async () => {
        await openPalette()
        await shortcut()
        await search('ite')

        await keyOn(byLabel(FIELD), 'ArrowDown')
        await keyOn(byLabel(FIELD), 'Enter')

        expect(router.currentRoute.value.name).toBe('table')
        expect(router.currentRoute.value.params).toEqual({ table: 'items' })
        expect(dialog()).toBeNull()
    })

    it('closes on Escape', async () => {
        await openPalette()
        await shortcut()

        await keyOn(dialog(), 'Escape')

        expect(dialog()).toBeNull()
    })

    it('says that no result is found', async () => {
        await openPalette()
        await shortcut()

        await search('zzz')

        expect(resultLabels()).toEqual([])
        expect(screenText()).toContain('Aucun résultat.')
    })
})
