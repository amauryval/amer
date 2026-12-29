import { describe, expect, it, vi } from 'vitest'
import { chooseRow, isShown, NBSP, pick, press, screenText, selectOf, type } from '@/test/server'
import {
    aVersion,
    aVersionList,
    listWith,
    openTable,
    rowNames,
    rowOf,
    servedField,
    servedTable,
    setupVersionsPage,
    valueOf
} from '@/test/versions'

const TABLES = ['archive', 'comments', 'items']
const NOT_SAVED = 'Des modifications ne sont pas enregistrées.'

const optionsOf = (label: string) =>
    [...selectOf(label).options].map((option) => option.textContent.trim())

describe('the versions page', () => {
    const openVersions = setupVersionsPage()

    describe('the list', () => {
        it('lists the versions, the latest first', async () => {
            await openVersions('/versions', [
                aVersionList({ versions: [aVersion({ name: 'v1' }), aVersion({ name: 'v2' })] })
            ])

            expect(rowNames()).toEqual(['v2', 'v1'])
            expect(screenText()).toContain('Versions figées')
            expect(screenText()).not.toContain('Une application installée')
        })

        it('tells whether a version is on, its address, its tables and its last use', async () => {
            await openVersions('/versions', [
                aVersionList({
                    versions: [
                        aVersion({ name: 'v1', on: false }),
                        aVersion({
                            name: 'v2',
                            tables: [servedTable('items'), servedTable('comments')],
                            last_used_at: '2026-12-28T10:00:00Z'
                        })
                    ]
                })
            ])

            expect(rowOf('v1')).toContain('Éteinte')
            expect(rowOf('v1')).toContain('/api/v1')
            expect(rowOf('v1')).toContain('Aucune table')
            expect(rowOf('v1')).toContain('Jamais utilisée')
            expect(rowOf('v2')).toContain('Active')
            expect(rowOf('v2')).toContain('2 tables')
            expect(rowOf('v2')).toContain('Dernier usage')
        })

        it('shows the current version first, with its address and the tables it serves', async () => {
            await openVersions('/versions', [
                aVersionList({ versions: [aVersion({ name: 'v1' })] })
            ])

            const text = screenText()
            expect(text).toContain('Actuelle')
            expect(text).toContain('/api/v2')
            expect(text).toContain('2 tables')
            expect(text).not.toContain('3 tables')
            expect(text).toContain('Suit les tables')
            expect(text.indexOf('/api/v2')).toBeLessThan(text.indexOf('/api/v1'))
        })

        it('tells the last use of the current version', async () => {
            await openVersions('/versions', [
                aVersionList({ versions: [], current_used_at: '2026-12-28T10:00:00Z' })
            ])

            expect(screenText()).toContain('Dernier usage')
            expect(screenText()).not.toContain('Jamais utilisée')
        })

        it('shows the current version alone when no version is frozen, and how an application reads it', async () => {
            await openVersions('/versions', [aVersionList({ versions: [] })])

            expect(screenText()).toContain('Actuelle')
            expect(screenText()).toContain('/api/v1')
            expect(screenText()).toContain('Suit les tables')
            expect(screenText()).toContain(
                `Une application installée lit /api/v1. Avant de renommer ou de retirer un champ, passez à v2${NBSP}: v1 gardera les noms que l’application connaît.`
            )
            expect(screenText()).not.toContain('Versions figées')
            expect(rowNames()).toEqual([])
        })

        it('keeps the current version when the search matches nothing', async () => {
            await openVersions('/versions', [
                aVersionList({ versions: [aVersion({ name: 'v1' })] })
            ])
            await type('Chercher une version…', 'zzz')

            expect(screenText()).toContain('Aucune version ne correspond.')
            expect(screenText()).toContain('Actuelle')
            expect(screenText()).toContain('Suit les tables')
        })

        it('asks for a version to be chosen when none is opened', async () => {
            await openVersions('/versions', [aVersionList()])

            expect(screenText()).toContain('Choisissez une version figée dans la liste.')
        })
    })

    describe('a version opened', () => {
        it('shows the current version opened at its address, with a link to the tables', async () => {
            const { router } = await openVersions('/versions/v1', [aVersionList({ versions: [] })])

            expect(screenText()).toContain('Version actuelle')
            expect(screenText()).toContain(
                `v1 est la version actuelle${NBSP}: elle suit les tables.`
            )
            await press('Ouvrir la page Tables')

            expect(router.currentRoute.value.path).toBe('/tables')
        })

        it('opens the version after the frozen ones as the current version', async () => {
            await openVersions('/versions/v2', [aVersionList()])

            expect(screenText()).toContain(
                `v2 est la version actuelle${NBSP}: elle suit les tables.`
            )
        })

        it('says a version missing from the address is missing', async () => {
            await openVersions('/versions/v9', [aVersionList()])

            expect(screenText()).toContain('Version introuvable')
            expect(screenText()).toContain('Aucune version ne porte ce nom.')
        })

        it('shows the address and the switch of the version', async () => {
            await openVersions('/versions/v1', [listWith()])

            expect(screenText()).toContain('/api/v1')
            expect(isShown('Active')).toBe(true)
        })

        it('folds each table under the name given, the real one when it differs', async () => {
            await openVersions('/versions/v1', [
                listWith([servedTable('items', [servedField('titre')], 'articles')])
            ])

            expect(screenText()).toContain('articles')
            expect(screenText()).toContain('table items')
            expect(screenText()).toContain(`Non servi${NBSP}: 1 champ`)
            expect(isShown('Nom donné à la table items')).toBe(false)
        })

        it('opens a table, its name given and its fields served or not', async () => {
            await openVersions('/versions/v1', [
                listWith([servedTable('items', [servedField('titre', 'title')], 'articles')])
            ])
            await openTable('articles')

            expect(valueOf('Nom donné à la table items')).toBe('articles')
            expect(valueOf('Nom donné au champ titre')).toBe('title')
            expect(isShown('Nom donné au champ nom')).toBe(false)
            expect(isShown('Servir le champ nom')).toBe(true)
        })

        it('serves a field when its switch is turned on, and names it', async () => {
            await openVersions('/versions/v1', [
                listWith([servedTable('items', [servedField('titre')])])
            ])
            await openTable('items')
            await press('Servir le champ nom')
            await type('Nom donné au champ nom', 'nom_court')

            expect(valueOf('Nom donné au champ nom')).toBe('nom_court')
        })

        it('shows the tables not served, and offers to add one', async () => {
            await openVersions('/versions/v1', [listWith([servedTable('items')])])

            expect(screenText()).toContain(`Tables non servies${NBSP}: archive, comments`)
            expect(optionsOf('Table à ajouter')).toEqual(['archive', 'comments'])
        })

        it('adds a table with all its fields, under their own names', async () => {
            await openVersions('/versions/v1', [listWith()])
            await pick('Table à ajouter', 'comments')
            await press('Ajouter la table')

            expect(valueOf('Nom donné à la table comments')).toBe('comments')
            expect(valueOf('Nom donné au champ texte')).toBe('texte')
            expect(valueOf('Nom donné au champ statut')).toBe('statut')
        })

        it('removes a table, which is offered again to add', async () => {
            await openVersions('/versions/v1', [listWith([servedTable('items')])])
            await press('Retirer la table items')

            expect(isShown('Retirer la table items')).toBe(false)
            expect(optionsOf('Table à ajouter')).toEqual(TABLES)
        })

        it('says the API of a table is off', async () => {
            await openVersions('/versions/v1', [
                listWith([servedTable('archive', [servedField('titre')])])
            ])

            expect(screenText()).toContain(
                `L’API de cette table est désactivée${NBSP}: la version la donne comme absente.`
            )
        })

        it('warns a required field without default that is left out', async () => {
            await openVersions('/versions/v1', [
                listWith([servedTable('items', [servedField('nom')])])
            ])

            expect(screenText()).toContain(
                `Cette version ne peut pas créer dans cette table${NBSP}: elle ne sert pas «${NBSP}titre${NBSP}», obligatoire et sans valeur par défaut.`
            )
        })

        it('does not warn a required field that has a default', async () => {
            await openVersions('/versions/v1', [
                listWith([servedTable('comments', [servedField('texte')])])
            ])

            expect(screenText()).not.toContain('ne peut pas créer')
        })

        it('asks before leaving changes not saved, and stays when cancelled', async () => {
            const { router } = await openVersions('/versions/v1', [
                aVersionList({
                    versions: [
                        aVersion({
                            name: 'v1',
                            tables: [servedTable('items', [servedField('titre')])]
                        }),
                        aVersion({ name: 'v2' })
                    ]
                })
            ])
            await openTable('items')
            await press('Servir le champ nom')
            await chooseRow('v2')

            expect(screenText()).toContain(NOT_SAVED)
            await press('Annuler')
            expect(router.currentRoute.value.path).toBe('/versions/v1')

            await chooseRow('v2')
            await press('Confirmer')
            expect(router.currentRoute.value.path).toBe('/versions/v2')
        })
    })

    describe('the copy of an address', () => {
        const stubClipboard = () => {
            const writeText = vi.fn(() => Promise.resolve())
            vi.stubGlobal('navigator', { clipboard: { writeText } })
            return writeText
        }

        it('copies the whole address of the current version, the path still shown', async () => {
            const writeText = stubClipboard()
            await openVersions('/versions', [
                aVersionList({ versions: [aVersion({ name: 'v1' })] })
            ])
            await press('Copier l’adresse de v2')

            expect(writeText.mock.calls).toEqual([[`${window.location.origin}/api/v2`]])
            expect(screenText()).toContain('/api/v2')
            expect(screenText()).not.toContain(window.location.origin)
        })

        it('copies the whole address of a frozen version of the list, the path still shown', async () => {
            const writeText = stubClipboard()
            await openVersions('/versions', [
                aVersionList({ versions: [aVersion({ name: 'v1' })] })
            ])
            await press('Copier l’adresse de v1')

            expect(writeText.mock.calls).toEqual([[`${window.location.origin}/api/v1`]])
            expect(screenText()).toContain('/api/v1')
            expect(screenText()).not.toContain(window.location.origin)
        })

        it('copies the whole address of the version opened, from its page', async () => {
            const writeText = stubClipboard()
            await openVersions('/versions/v1', [
                aVersionList({ versions: [aVersion({ name: 'v1' })] })
            ])
            await type('Chercher une version…', 'zzz')
            await press('Copier l’adresse de v1')

            expect(writeText.mock.calls).toEqual([[`${window.location.origin}/api/v1`]])
            expect(screenText()).toContain('/api/v1')
            expect(screenText()).not.toContain(window.location.origin)
        })
    })
})
