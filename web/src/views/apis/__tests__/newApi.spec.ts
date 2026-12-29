import { describe, expect, it } from 'vitest'
import { chooseRow, isShown, pick, press, screenText, sentOf, type } from '@/test/server'
import {
    aMainApi,
    aNamedApi,
    anApiList,
    errorOf,
    refusing,
    servedField,
    servedTable,
    setupApisPage,
    valueOf
} from '@/test/apis'

const NOT_SAVED = 'Des modifications ne sont pas enregistrées.'
const CREATED = anApiList([aMainApi(), aNamedApi({ name: 'web' })])

const postedBody = (asked: { method: string; body: unknown }[]) =>
    asked.find(({ method }) => method === 'POST')?.body

describe('a new API', () => {
    const openApis = setupApisPage()

    it('opens the form from the list', async () => {
        await openApis('/apis', [anApiList()])
        await press('Nouvelle API')

        expect(isShown('Nom')).toBe(true)
        expect(screenText()).toContain('Les droits restent ceux des tables.')
    })

    it('says the address the name will have, as it is typed', async () => {
        await openApis('/apis', [anApiList()])
        await press('Nouvelle API')
        await type('Nom', 'web')

        expect(screenText()).toContain('Elle répondra à /web/api.')
    })

    it('does not save without a name', async () => {
        const { asked } = await openApis('/apis', [anApiList()])
        await press('Nouvelle API')
        await press('Enregistrer')

        expect(sentOf(asked)).toEqual([])
    })

    it('creates the API with the tables served, reading alone, and opens it', async () => {
        const { asked, router } = await openApis('/apis', [anApiList(), CREATED])
        await press('Nouvelle API')
        await type('Nom', 'web')
        await pick('Table à ajouter', 'items')
        await press('Ajouter la table')
        await press('Enregistrer')

        expect(sentOf(asked)).toEqual(['POST /api/apis'])
        expect(postedBody(asked)).toEqual({
            version: 3,
            name: 'web',
            tables: [
                servedTable('items', [servedField('titre'), servedField('nom')], 'items', ['read'])
            ]
        })
        expect(screenText()).toContain('API web créée.')
        expect(router.currentRoute.value.path).toBe('/apis/web')
    })

    it.each([
        [
            'pattern',
            'Des lettres minuscules, des chiffres et des tirets, en commençant par une lettre, 40 au plus.'
        ],
        ['reserved', 'Ce nom est réservé.'],
        ['taken', 'Votre application répond déjà à cette adresse.'],
        ['duplicate', 'Une API porte déjà ce nom.']
    ])('shows a name refused as %s under its field', async (code, line) => {
        await openApis(
            '/apis',
            [anApiList()],
            refusing([{ path: 'name', code, params: {} }], 'POST')
        )
        await press('Nouvelle API')
        await type('Nom', 'web')
        await press('Enregistrer')

        expect(errorOf('Nom')).toContain(line)
    })

    it('asks before leaving with a name typed, and stays when cancelled', async () => {
        const { router } = await openApis('/apis', [anApiList()])
        await press('Nouvelle API')
        await type('Nom', 'web')
        await chooseRow('API principale')

        expect(screenText()).toContain(NOT_SAVED)
        await press('Annuler')
        expect(valueOf('Nom')).toBe('web')

        await chooseRow('API principale')
        await press('Confirmer')
        expect(router.currentRoute.value.path).toBe('/apis/main')
    })
})
