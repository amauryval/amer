import { describe, expect, it } from 'vitest'
import type { Asked } from '@/test/server'
import { NBSP, press, screenText, sentOf } from '@/test/server'
import {
    aVersion,
    anApiList,
    boxOf,
    servedField,
    servedTable,
    setupApisPage,
    shopWith,
    tick,
    withShop
} from '@/test/apis'

const TITRE = [servedField('titre')]
const NOM = [servedField('nom')]
const OPERATION_LABELS = ['Lire', 'Créer', 'Modifier', 'Supprimer']

const ticked = () => OPERATION_LABELS.filter((label) => boxOf(label).checked)

const putBody = (asked: Asked[]) => asked.find(({ method }) => method === 'PUT')?.body

describe('the operations a served table allows', () => {
    const openApis = setupApisPage()

    it('shows the four operations of a served table, ticked as they are allowed, on a named API', async () => {
        await openApis('/apis/shop', [
            withShop({ tables: [servedTable('items', TITRE, 'items', ['read', 'create'])] })
        ])

        expect(ticked()).toEqual(['Lire', 'Créer'])
    })

    it('shows them on a frozen version too', async () => {
        await openApis('/apis/shop/v1', [
            shopWith([servedTable('items', TITRE, 'items', ['read', 'update'])])
        ])

        expect(ticked()).toEqual(['Lire', 'Modifier'])
    })

    it('keeps the last operation ticked disabled, so that a table keeps one', async () => {
        await openApis('/apis/shop', [
            withShop({ tables: [servedTable('items', TITRE, 'items', ['read'])] })
        ])

        expect(boxOf('Lire').disabled).toBe(true)
        expect(boxOf('Créer').disabled).toBe(false)
    })

    it('saves the operations ticked, in their order, with the table as it is', async () => {
        const { asked } = await openApis('/apis/shop', [
            withShop({ tables: [servedTable('items', TITRE, 'items', ['read'])] })
        ])
        await tick('Modifier')
        await tick('Créer')
        await press('Enregistrer')

        expect(sentOf(asked)).toEqual(['PUT /api/apis/shop'])
        expect(putBody(asked)).toEqual({
            version: 3,
            tables: [servedTable('items', TITRE, 'items', ['read', 'create', 'update'])]
        })
    })

    it('asks to confirm an operation taken away, and sends nothing when cancelled', async () => {
        const { asked } = await openApis('/apis/shop', [
            withShop({ tables: [servedTable('items', TITRE, 'items', ['read', 'create'])] })
        ])
        await tick('Lire')
        await press('Enregistrer')

        expect(screenText()).toContain(
            `La table «${NBSP}items${NBSP}» ne permet plus «${NBSP}Lire${NBSP}».`
        )
        await press('Annuler')

        expect(sentOf(asked)).toEqual([])
    })

    it('saves an operation taken away once confirmed', async () => {
        const { asked } = await openApis('/apis/shop', [
            withShop({ tables: [servedTable('items', TITRE, 'items', ['read', 'create'])] })
        ])
        await tick('Lire')
        await press('Enregistrer')
        await press('Confirmer')

        expect(sentOf(asked)).toEqual(['PUT /api/apis/shop'])
        expect(putBody(asked)).toEqual({
            version: 3,
            tables: [servedTable('items', TITRE, 'items', ['create'])]
        })
    })

    it('warns of a required field left out only while creating is allowed', async () => {
        await openApis('/apis/shop', [
            withShop({ tables: [servedTable('items', NOM, 'items', ['read'])] })
        ])

        expect(screenText()).not.toContain('ne peut pas créer')
        await tick('Créer')

        expect(screenText()).toContain(
            `Cette version ne peut pas créer dans cette table${NBSP}: elle ne sert pas «${NBSP}titre${NBSP}», obligatoire et sans valeur par défaut.`
        )
    })
})

describe('deleting a named API', () => {
    const openApis = setupApisPage()

    it('names its versions, deletes it once confirmed, and goes back to the list', async () => {
        const { asked, router } = await openApis('/apis/shop', [
            withShop({ versions: [aVersion({ name: 'v1' })] }),
            anApiList()
        ])
        await press('Supprimer')

        expect(screenText()).toContain(
            `Supprimer l’API «${NBSP}shop${NBSP}» et toutes ses versions${NBSP}? v2 (actuelle)${NBSP}: Jamais utilisée · v1${NBSP}: Jamais utilisée. Les applications qui la lisent cesseront de marcher.`
        )
        await press('Confirmer')

        expect(sentOf(asked)).toEqual(['DELETE /api/apis/shop?version=3'])
        expect(router.currentRoute.value.path).toBe('/apis')
        expect(screenText()).toContain('API supprimée.')
    })
})
