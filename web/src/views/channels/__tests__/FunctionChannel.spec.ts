import type { VueWrapper } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { FunctionDescription, TableDescription } from '@/api/schema'
import {
    byLabel,
    dialog,
    enter,
    isShown,
    makeSchema,
    makeTable,
    NBSP,
    openSchema,
    press,
    refusedBy,
    screenText,
    suggestions,
    type
} from '@/test/server'

const hint = 'Un rôle se donne à une personne chez le fournisseur d’identité.'
const setupFunction = (given: Partial<FunctionDescription> = {}): FunctionDescription => ({
    public: false,
    users: false,
    roles: [],
    ...given
})
const setupBody = (access: object) => ({
    version: 3,
    public: false,
    users: false,
    roles: [],
    ...access
})
const sent = (body: object) =>
    ['?dry_run=true', ''].map((query) => ({
        method: 'PUT',
        url: `/api/schema/functions/contact${query}`,
        body
    }))

describe('a function', () => {
    let mounted: VueWrapper | undefined

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
        vi.unstubAllGlobals()
    })

    const open = async (
        name: string,
        functions: Record<string, FunctionDescription>,
        answer?: Parameters<typeof openSchema>[2],
        tables: Record<string, TableDescription> = {}
    ) => {
        const { wrapper, ...server } = await openSchema(
            `/channels/functions/${name}`,
            makeSchema(tables, { functions }),
            answer
        )
        mounted = wrapper
        return server
    }

    const addRole = async (name: string) => {
        await type('Nom du rôle', name)
        await press('Ajouter le rôle')
    }

    it.each([
        ['L’administrateur seul', setupFunction()],
        ['Des rôles', setupFunction({ roles: ['a'] })],
        ['Toute personne connectée', setupFunction({ users: true })],
        ['Tout le monde', setupFunction({ public: true })]
    ])('offers the four callers, %s pressed when held', async (label, given) => {
        await open('contact', { contact: given })

        expect(byLabel('Qui peut l’appeler').querySelectorAll('button')).toHaveLength(4)
        expect(byLabel(label).getAttribute('aria-pressed')).toBe('true')
    })

    it('keeps the roles typed when another caller is chosen, then chosen back', async () => {
        await open('contact', { contact: setupFunction() })
        await press('Des rôles')
        await addRole('a')
        await press('L’administrateur seul')
        await press('Des rôles')

        expect(isShown('Retirer le rôle a')).toBe(true)
    })

    it('is warned when no role is added, and sends nothing', async () => {
        const { changes } = await open('contact', { contact: setupFunction() })
        await press('Des rôles')
        await press('Enregistrer')

        expect(screenText()).toContain('Ajoutez au moins un rôle')
        expect(changes()).toEqual([])
    })

    it('shows the roles, with their hint, only for the roles caller', async () => {
        await open('contact', { contact: setupFunction({ users: true }) })

        expect(isShown('Nom du rôle')).toBe(false)
        expect(screenText()).not.toContain(hint)
        await press('Des rôles')
        expect(screenText()).toContain(hint)
    })

    it('lists each role with a button to remove it, and no right to choose', async () => {
        await open('contact', { contact: setupFunction({ roles: ['a', 'b'] }) })

        expect(document.querySelector('select')).toBeNull()
        await press('Retirer le rôle a')

        expect(isShown('Retirer le rôle a')).toBe(false)
        expect(isShown('Retirer le rôle b')).toBe(true)
    })

    describe('adding a role', () => {
        it('is done by the button, the name trimmed and the field cleared', async () => {
            await open('contact', { contact: setupFunction({ roles: ['a'] }) })
            await type('Nom du rôle', '  c  ')
            await press('Ajouter le rôle')

            expect(isShown('Retirer le rôle c')).toBe(true)
            expect(byLabel('Nom du rôle')).toHaveProperty('value', '')
        })

        it('is done by Enter as well', async () => {
            await open('contact', { contact: setupFunction({ roles: ['a'] }) })
            await type('Nom du rôle', 'd')
            await enter('Nom du rôle')

            expect(isShown('Retirer le rôle d')).toBe(true)
        })

        it('is refused when empty', async () => {
            await open('contact', { contact: setupFunction({ roles: ['a'] }) })
            await press('Ajouter le rôle')

            expect(screenText()).toContain('Obligatoire.')
            expect(byLabel('Nom du rôle').getAttribute('aria-invalid')).toBe('true')
        })

        it.each(['a', 'A'])('is refused when %s is already listed', async (name) => {
            await open('contact', { contact: setupFunction({ roles: ['a'] }) })
            await type('Nom du rôle', name)
            await press('Ajouter le rôle')

            expect(screenText()).toContain('Ce rôle est déjà dans la liste.')
            expect(document.querySelectorAll('[aria-label^="Retirer le rôle"]')).toHaveLength(1)
        })

        it('suggests the roles of the tables and of the other functions, each once, not those held', async () => {
            await open(
                'contact',
                {
                    contact: setupFunction({ roles: ['a', 'own'] }),
                    other: setupFunction({ roles: ['c', 'B'] })
                },
                undefined,
                { items: makeTable({ roles: { a: 'write', B: 'read' } }) }
            )
            await press('Retirer le rôle own')

            expect(suggestions()).toEqual(['B', 'c'])
        })
    })

    describe('the save', () => {
        it.each([
            ['Des rôles', setupBody({ roles: ['a'] })],
            ['Toute personne connectée', setupBody({ users: true })],
            ['Tout le monde', setupBody({ public: true })]
        ])('sends %s only, with no review', async (label, body) => {
            const { changes } = await open('contact', { contact: setupFunction() })
            await press('Des rôles')
            await addRole('a')
            await press(label)
            await press('Enregistrer')

            expect(changes()).toEqual(sent(body))
            expect(dialog()).toBeNull()
        })

        it('sends a role added with no review', async () => {
            const { changes } = await open('contact', { contact: setupFunction({ roles: ['a'] }) })
            await addRole('b')
            await press('Enregistrer')

            expect(changes()).toEqual(sent(setupBody({ roles: ['a', 'b'] })))
            expect(dialog()).toBeNull()
        })

        it('opens the review for what is taken away, and sends only once confirmed', async () => {
            const { changes } = await open('contact', { contact: setupFunction({ users: true }) })
            await press('L’administrateur seul')
            await press('Enregistrer')

            expect(dialog()?.textContent).toContain('Vérifier les changements')
            expect(dialog()?.textContent).toContain('Ne pourront plus appeler la fonction')
            expect(dialog()?.textContent).toContain('Les personnes connectées')
            expect(changes()).toHaveLength(1)
            await press('Confirmer')

            expect(changes()).toEqual(sent(setupBody({})))
        })

        it('sends nothing when the review is cancelled', async () => {
            const { changes } = await open('contact', { contact: setupFunction({ users: true }) })
            await press('L’administrateur seul')
            await press('Enregistrer')
            await press('Annuler')

            expect(changes()).toHaveLength(1)
        })

        it('names each role the review takes away', async () => {
            await open('contact', { contact: setupFunction({ roles: ['a'] }) })
            await press('L’administrateur seul')
            await press('Enregistrer')

            expect(dialog()?.textContent).toContain(`Le rôle «${NBSP}a${NBSP}»`)
        })

        it('shows a refused role beside its row', async () => {
            await open(
                'contact',
                { contact: setupFunction({ roles: ['a'] }) },
                refusedBy([{ path: 'roles.a', code: 'required', params: {} }])
            )
            await addRole('b')
            await press('Enregistrer')

            expect(byLabel('Retirer le rôle a').closest('li')?.textContent).toContain(
                'Obligatoire.'
            )
        })

        it('shows any other refusal at the top, not beside a role', async () => {
            await open(
                'contact',
                { contact: setupFunction({ roles: ['a'] }) },
                refusedBy([{ path: 'roles.gone', code: 'required', params: {} }])
            )
            await addRole('b')
            await press('Enregistrer')

            expect(screenText()).toContain('gone')
            expect(screenText()).toContain('Obligatoire.')
            expect(byLabel('Retirer le rôle a').closest('li')?.textContent).not.toContain(
                'Obligatoire.'
            )
        })
    })

    describe('the address', () => {
        it.each([
            ['GET', '/orders/{id}', ''],
            ['POST', '/api/rpc/contact', '-X POST ']
        ])('is given as a curl call for %s %s', async (method, path, verb) => {
            await open('contact', { contact: setupFunction({ method, path }) })

            expect(screenText()).toContain(`curl ${verb}'${window.location.origin}${path}'`)
        })

        it.each([
            ['without a method and a path', setupFunction()],
            [
                'when the program lacks it',
                setupFunction({ method: 'GET', path: '/x', missing: true })
            ]
        ])('is not given %s', async (_name, given) => {
            await open('contact', { contact: given })

            expect(isShown('Copier l’adresse')).toBe(false)
        })
    })

    describe('a function the program lacks', () => {
        it.each(['Des rôles', 'Toute personne connectée', 'Tout le monde'])(
            'has %s disabled, the administrator alone open',
            async (label) => {
                await open('gone', { gone: setupFunction({ public: true, missing: true }) })

                expect(screenText()).toContain('vous pouvez seulement la fermer')
                expect(byLabel(label)).toHaveProperty('disabled', true)
                expect(byLabel('L’administrateur seul')).toHaveProperty('disabled', false)
            }
        )

        it('is closed only through the review', async () => {
            const { changes } = await open('gone', {
                gone: setupFunction({ public: true, missing: true })
            })
            await press('L’administrateur seul')
            await press('Enregistrer')

            expect(dialog()?.textContent).toContain('Ne pourront plus appeler la fonction')
            expect(changes()).toHaveLength(1)
        })
    })
})
