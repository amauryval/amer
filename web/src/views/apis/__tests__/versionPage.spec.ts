import { describe, expect, it } from 'vitest'
import { chooseRow, isShown, NBSP, pick, press, screenText, selectOf, type } from '@/test/server'
import {
    aMainApi,
    anApiList,
    aVersion,
    listWith,
    openTable,
    servedField,
    servedTable,
    setupApisPage,
    valueOf
} from '@/test/apis'

const TABLES = ['archive', 'comments', 'items']
const NOT_SAVED = 'Des modifications ne sont pas enregistrées.'

const optionsOf = (label: string) =>
    [...selectOf(label).options].map((option) => option.textContent.trim())

describe('a version of an API opened', () => {
    const openApis = setupApisPage()

    it('shows the address and the switch of the version', async () => {
        await openApis('/apis/main/v1', [listWith()])

        expect(screenText()).toContain('/api/v1')
        expect(isShown('Active')).toBe(true)
    })

    it('folds each table under the name given, the real one when it differs', async () => {
        await openApis('/apis/main/v1', [
            listWith([servedTable('items', [servedField('titre')], 'articles')])
        ])

        expect(screenText()).toContain('articles')
        expect(screenText()).toContain('table items')
        expect(screenText()).toContain(`Non servi${NBSP}: 1 champ`)
        expect(isShown('Nom donné à la table items')).toBe(false)
    })

    it('opens a table, its name given and its fields served or not', async () => {
        await openApis('/apis/main/v1', [
            listWith([servedTable('items', [servedField('titre', 'title')], 'articles')])
        ])
        await openTable('articles')

        expect(valueOf('Nom donné à la table items')).toBe('articles')
        expect(valueOf('Nom donné au champ titre')).toBe('title')
        expect(isShown('Nom donné au champ nom')).toBe(false)
        expect(isShown('Servir le champ nom')).toBe(true)
    })

    it('serves a field when its switch is turned on, and names it', async () => {
        await openApis('/apis/main/v1', [listWith([servedTable('items', [servedField('titre')])])])
        await openTable('items')
        await press('Servir le champ nom')
        await type('Nom donné au champ nom', 'nom_court')

        expect(valueOf('Nom donné au champ nom')).toBe('nom_court')
    })

    it('shows the tables not served, and offers to add one', async () => {
        await openApis('/apis/main/v1', [listWith([servedTable('items')])])

        expect(screenText()).toContain(`Tables non servies${NBSP}: archive, comments`)
        expect(optionsOf('Table à ajouter')).toEqual(['archive', 'comments'])
    })

    it('adds a table with all its fields, under their own names', async () => {
        await openApis('/apis/main/v1', [listWith()])
        await pick('Table à ajouter', 'comments')
        await press('Ajouter la table')

        expect(valueOf('Nom donné à la table comments')).toBe('comments')
        expect(valueOf('Nom donné au champ texte')).toBe('texte')
        expect(valueOf('Nom donné au champ statut')).toBe('statut')
    })

    it('removes a table, which is offered again to add', async () => {
        await openApis('/apis/main/v1', [listWith([servedTable('items')])])
        await press('Retirer la table items')

        expect(isShown('Retirer la table items')).toBe(false)
        expect(optionsOf('Table à ajouter')).toEqual(TABLES)
    })

    it('says the API of a table is off', async () => {
        await openApis('/apis/main/v1', [
            listWith([servedTable('archive', [servedField('titre')])])
        ])

        expect(screenText()).toContain(
            `L’API de cette table est désactivée${NBSP}: la version la donne comme absente.`
        )
    })

    it('warns a required field without default that is left out', async () => {
        await openApis('/apis/main/v1', [listWith([servedTable('items', [servedField('nom')])])])

        expect(screenText()).toContain(
            `Cette version ne peut pas créer dans cette table${NBSP}: elle ne sert pas «${NBSP}titre${NBSP}», obligatoire et sans valeur par défaut.`
        )
    })

    it('does not warn a required field that has a default', async () => {
        await openApis('/apis/main/v1', [
            listWith([servedTable('comments', [servedField('texte')])])
        ])

        expect(screenText()).not.toContain('ne peut pas créer')
    })

    it('asks before leaving changes not saved, and stays when cancelled', async () => {
        const { router } = await openApis('/apis/main/v1', [
            anApiList([
                aMainApi({
                    current: 'v3',
                    versions: [
                        aVersion({
                            name: 'v1',
                            tables: [servedTable('items', [servedField('titre')])]
                        }),
                        aVersion({ name: 'v2' })
                    ]
                })
            ])
        ])
        await openTable('items')
        await press('Servir le champ nom')
        await chooseRow('API principale')

        expect(screenText()).toContain(NOT_SAVED)
        await press('Annuler')
        expect(router.currentRoute.value.path).toBe('/apis/main/v1')

        await chooseRow('API principale')
        await press('Confirmer')
        expect(router.currentRoute.value.path).toBe('/apis/main')
    })
})
