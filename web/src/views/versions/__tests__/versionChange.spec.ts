import { describe, expect, it } from 'vitest'
import { type Asked, byLabel, NBSP, pick, press, screenText, sentOf, type } from '@/test/server'
import { jsonResponse } from '@/test/fixtures'
import {
    listWith,
    openTable,
    servedField,
    servedTable,
    setupVersionsPage,
    versionReads
} from '@/test/versions'

const TITRE_NOM = [servedField('titre'), servedField('nom')]
const BASE = listWith([servedTable('items', TITRE_NOM)])
const REFUSED = 'La version en place a changé entre-temps.'
const DUPLICATE = 'Déjà pris'

const bodyOf = (asked: Asked[], method: string) =>
    asked.find((request) => request.method === method)?.body

const errorOf = (label: string) => byLabel(label).closest('fieldset')?.textContent ?? ''

const refusing = (problems: object[]) => (asked: Asked) =>
    asked.method === 'PUT'
        ? jsonResponse({ code: 'invalid', params: { problems } }, 400)
        : undefined

describe('saving and deleting a version', () => {
    const openVersions = setupVersionsPage()

    describe('saving', () => {
        it('saves additions at once, with the body of the version', async () => {
            const { asked } = await openVersions('/versions/v1', [BASE])
            await pick('Table à ajouter', 'comments')
            await press('Ajouter la table')
            await press('Enregistrer')

            expect(sentOf(asked)).toEqual(['PUT /api/versions/v1'])
            expect(bodyOf(asked, 'PUT')).toEqual({
                version: 3,
                on: true,
                deprecated: false,
                tables: [
                    servedTable('items', TITRE_NOM),
                    servedTable('comments', [servedField('texte'), servedField('statut')])
                ]
            })
            expect(screenText()).toContain('Version enregistrée.')
        })

        it('asks before saving a field left out, and sends nothing when cancelled', async () => {
            const { asked } = await openVersions('/versions/v1', [BASE])
            await openTable('items')
            await press('Servir le champ nom')
            await press('Enregistrer')

            expect(screenText()).toContain(`Enregistrer v1${NBSP}?`)
            expect(screenText()).toContain(
                `Le champ «${NBSP}nom${NBSP}» de «${NBSP}items${NBSP}» n’est plus servi.`
            )
            await press('Annuler')

            expect(sentOf(asked)).toEqual([])
        })

        it('sends the version once the loss is confirmed', async () => {
            const { asked } = await openVersions('/versions/v1', [BASE])
            await openTable('items')
            await press('Servir le champ nom')
            await press('Enregistrer')
            await press('Confirmer')

            expect(sentOf(asked)).toEqual(['PUT /api/versions/v1'])
            expect(bodyOf(asked, 'PUT')).toEqual({
                version: 3,
                on: true,
                deprecated: false,
                tables: [servedTable('items', [servedField('titre')])]
            })
        })

        it.each<[string, () => Promise<void>, string]>([
            [
                'a field renamed',
                () => type('Nom donné au champ titre', 'title'),
                `Le champ «${NBSP}titre${NBSP}» de «${NBSP}items${NBSP}» devient «${NBSP}title${NBSP}».`
            ],
            [
                'a table renamed',
                () => type('Nom donné à la table items', 'articles'),
                `La table «${NBSP}items${NBSP}» devient «${NBSP}articles${NBSP}».`
            ],
            [
                'a table left out',
                () => press('Retirer la table items'),
                `La table «${NBSP}items${NBSP}» n’est plus servie.`
            ]
        ])('asks before saving %s, and says what is lost', async (_, change, line) => {
            const { asked } = await openVersions('/versions/v1', [BASE])
            await openTable('items')
            await change()
            await press('Enregistrer')

            expect(screenText()).toContain(line)
            expect(sentOf(asked)).toEqual([])
        })

        it('asks before switching a version off, and says what its readers meet', async () => {
            const { asked } = await openVersions('/versions/v1', [BASE])
            await press('Active')
            await press('Enregistrer')

            expect(screenText()).toContain(
                `La version est éteinte${NBSP}: elle répondra comme absente. Jamais utilisée.`
            )
            await press('Confirmer')

            expect(bodyOf(asked, 'PUT')).toEqual({
                version: 3,
                on: false,
                deprecated: false,
                tables: [servedTable('items', TITRE_NOM)]
            })
        })

        it('tells a conflict, and offers to read the schema again', async () => {
            const { asked } = await openVersions('/versions/v1', [BASE], ({ method }) =>
                method === 'PUT' ? jsonResponse({ code: 'conflict' }, 409) : undefined
            )
            await pick('Table à ajouter', 'comments')
            await press('Ajouter la table')
            await press('Enregistrer')

            expect(screenText()).toContain(REFUSED)
            await press('Relire le schéma')

            expect(versionReads(asked)).toBe(2)
        })

        it('shows a problem of a table name under its input, and clears it once retyped', async () => {
            await openVersions(
                '/versions/v1',
                [BASE],
                refusing([{ path: 'tables.0.name', code: 'unique', params: {} }])
            )
            await openTable('items')
            await type('Nom donné à la table items', 'posts')
            await press('Enregistrer')
            await press('Confirmer')

            expect(errorOf('Nom donné à la table items')).toContain(DUPLICATE)
            await type('Nom donné à la table items', 'posts2')

            expect(errorOf('Nom donné à la table items')).not.toContain(DUPLICATE)
        })

        it('shows a problem of a field under its input, counting only the fields served', async () => {
            await openVersions(
                '/versions/v1',
                [listWith([servedTable('items', [servedField('nom')])])],
                refusing([{ path: 'tables.0.fields.0.name', code: 'unique', params: {} }])
            )
            await openTable('items')
            await type('Nom donné au champ nom', 'nom2')
            await press('Enregistrer')
            await press('Confirmer')

            expect(errorOf('Nom donné au champ nom')).toContain(DUPLICATE)
            await type('Nom donné au champ nom', 'nom3')

            expect(errorOf('Nom donné au champ nom')).not.toContain(DUPLICATE)
        })
    })

    describe('deleting', () => {
        it('deletes the version once confirmed, then goes back to the list', async () => {
            const { asked, router } = await openVersions('/versions/v1', [BASE])
            await press('Supprimer')

            expect(screenText()).toContain(
                `Supprimer v1${NBSP}? Jamais utilisée. Son numéro ne sera jamais redonné.`
            )
            await press('Confirmer')

            expect(sentOf(asked)).toEqual(['DELETE /api/versions/v1?version=3'])
            expect(router.currentRoute.value.path).toBe('/versions')
            expect(screenText()).toContain('Version supprimée.')
        })

        it('keeps the version when the deletion is cancelled', async () => {
            const { asked, router } = await openVersions('/versions/v1', [BASE])
            await press('Supprimer')
            await press('Annuler')

            expect(sentOf(asked)).toEqual([])
            expect(router.currentRoute.value.path).toBe('/versions/v1')
        })
    })
})
