import type { VueWrapper } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { FunctionDescription, Schema } from '@/api/schema'
import { isShown, makeSchema, makeTable, openSchema, press, screenText, type } from '@/test/server'

const setupFunction = (given: Partial<FunctionDescription> = {}): FunctionDescription => ({
    public: false,
    users: false,
    roles: [],
    ...given
})

const functions = {
    admin: setupFunction(),
    roles: setupFunction({ roles: ['a'] }),
    users: setupFunction({ users: true }),
    contact: setupFunction({ public: true }),
    gone: setupFunction({ public: true, missing: true })
}

describe('FunctionsView', () => {
    let mounted: VueWrapper | undefined

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
        vi.unstubAllGlobals()
    })

    const open = async (path: string, schema: Schema) => {
        const { wrapper, ...server } = await openSchema(path, schema)
        mounted = wrapper
        return server
    }

    it('lists the functions alone, searched', async () => {
        await open('/channels', makeSchema({ items: makeTable() }, { functions }))

        expect(screenText()).toMatch(/admin\s*Fermée\s*Administrateur/)
        expect(screenText()).toMatch(/roles\s*Réservée\s*Rôles/)
        expect(screenText()).toMatch(/users\s*Réservée\s*Connectés/)
        expect(screenText()).toMatch(/contact\s*Publique\s*Public/)
        expect(screenText()).toMatch(/gone\s*Publique\s*Public\s*Absente de ce programme/)
        expect(screenText()).not.toContain('items')
        await type('Chercher une fonction', 'cont')
        expect(screenText()).toContain('contact')
        expect(screenText()).not.toContain('admin')
    })

    it('finds a function by its description and shows it in the detail', async () => {
        const description = 'Envoie une confirmation au client.'
        const schema = makeSchema(
            {},
            { functions: { ...functions, contact: setupFunction({ description }) } }
        )
        await open('/channels', schema)
        await type('Chercher une fonction', 'confirmation')

        expect(screenText()).toContain(description)
        expect(screenText()).not.toContain('gone')
        const row = mounted?.findAll('button').find((button) => button.text().includes(description))
        expect(row).toBeDefined()
        await row?.trigger('click')

        await vi.waitFor(() =>
            expect(
                mounted?.findAll('p').some((paragraph) => paragraph.text() === description)
            ).toBe(true)
        )
    })

    it('groups addresses and finds a route by its path', async () => {
        await open(
            '/channels',
            makeSchema(
                {},
                {
                    functions: {
                        files: setupFunction({
                            method: 'GET',
                            path: '/profile/files/{id}',
                            public: true
                        }),
                        count: setupFunction({ method: 'POST', path: '/amer/api/rpc/count' })
                    }
                }
            )
        )

        expect(screenText()).toContain('Routes HTTP personnalisées')
        expect(screenText()).toContain('Appels RPC')
        expect(screenText()).toContain('POST /amer/api/rpc/count')
        await type('Chercher une fonction', '/profile/files')
        expect(screenText()).toContain('GET /profile/files/{id}')
        expect(screenText()).not.toContain('Appels RPC')
    })

    it('says that there is no function, and gives no search', async () => {
        await open('/channels', makeSchema({ items: makeTable() }))

        expect(screenText()).toContain('Aucune fonction')
        expect(screenText()).toContain('Une fonction est une route propre au projet')
        expect(isShown('Chercher une fonction')).toBe(false)
    })

    it('says when no function bears the name searched', async () => {
        await open('/channels', makeSchema({}, { functions }))
        await type('Chercher une fonction', 'zzz')

        expect(screenText()).toContain('Aucune fonction ne porte ce nom.')
    })

    it.each([
        ['a function', '/channels/functions/contact'],
        ['a function the address does not name', '/channels/functions/nope']
    ])('has one way back from %s', async (_name, path) => {
        await open(path, makeSchema({}, { functions }))

        expect(document.querySelectorAll('[aria-label="Revenir"]')).toHaveLength(1)
    })

    it('the program lacks is closed, then leaves the list', async () => {
        const { served: state, router } = await open(
            '/channels/functions/gone',
            makeSchema({}, { functions })
        )
        expect(screenText()).toContain('vous pouvez seulement la fermer')
        await press('L’administrateur seul')
        state.schema = makeSchema()
        await press('Enregistrer')
        await press('Confirmer')

        expect(router.currentRoute.value.fullPath).toBe('/channels')
    })
})
