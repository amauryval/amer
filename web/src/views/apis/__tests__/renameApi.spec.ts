import { flushPromises } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import { byLabel, dialog, isShown, NBSP, press, screenText, sentOf, type } from '@/test/server'
import {
    aMainApi,
    aNamedApi,
    aVersion,
    anApiList,
    errorOf,
    listReads,
    openTable,
    refusing,
    servedField,
    servedTable,
    setupApisPage,
    withShop
} from '@/test/apis'

const NOT_SAVED = 'Des modifications ne sont pas enregistrées.'
const REFUSED = 'La version en place a changé entre-temps.'
const WARNING = `Les anciennes adresses, celles de ses anciennes versions aussi, cesseront de répondre aussitôt. v2 (actuelle)${NBSP}: Jamais utilisée · v1${NBSP}: Jamais utilisée.`
const REFUSALS = [
    [
        'pattern',
        'Des lettres minuscules, des chiffres et des tirets, en commençant par une lettre, 40 au plus.'
    ],
    ['reserved', 'Ce nom est réservé.'],
    ['taken', 'Votre application répond déjà à cette adresse.'],
    ['duplicate', 'Une API porte déjà ce nom.']
]

const SHOP = withShop({ versions: [aVersion({ name: 'v1' })] })
const conflict = ({ method }: { method: string }) =>
    method === 'PUT'
        ? new Response(JSON.stringify({ code: 'conflict' }), { status: 409 })
        : undefined

const inDialog = (label: string) => byLabel(label, dialog() ?? document)
const pressInDialog = async (label: string) => {
    inDialog(label).click()
    await flushPromises()
}
const isDisabledInDialog = () => inDialog('Renommer').hasAttribute('disabled')

describe('renaming a named API', () => {
    const openApis = setupApisPage()

    it('is not offered on the main API', async () => {
        await openApis('/apis/main', [anApiList()])

        expect(isShown('Renommer')).toBe(false)
    })

    it('shows the address the new name gives as it is typed, and what the change stops', async () => {
        await openApis('/apis/shop', [SHOP])
        await press('Renommer')
        await type('Nom', 'store')

        expect(screenText()).toContain('Renommer l’API shop')
        expect(screenText()).toContain('Elle répondra à /store/api.')
        expect(screenText()).toContain(WARNING)
    })

    it('is disabled while the name is empty or unchanged', async () => {
        await openApis('/apis/shop', [SHOP])
        await press('Renommer')

        expect(isDisabledInDialog()).toBe(true)
        await type('Nom', 'store')
        expect(isDisabledInDialog()).toBe(false)
        await type('Nom', '')
        expect(isDisabledInDialog()).toBe(true)
    })

    it('submits the form, as Enter does', async () => {
        const { asked } = await openApis('/apis/shop', [SHOP])
        await press('Renommer')
        await type('Nom', 'store')
        dialog()
            ?.querySelector('form')
            ?.dispatchEvent(new Event('submit', { cancelable: true }))
        await flushPromises()

        expect(sentOf(asked)).toEqual(['PUT /api/apis/shop/name'])
        expect(asked.find(({ method }) => method === 'PUT')?.body).toEqual({
            version: 3,
            name: 'store'
        })
    })

    it('renames, says so, reads the APIs again and goes to the new address', async () => {
        const { asked, router } = await openApis('/apis/shop', [
            SHOP,
            anApiList([aMainApi(), aNamedApi({ name: 'store' })])
        ])
        await press('Renommer')
        await type('Nom', 'store')
        await pressInDialog('Renommer')

        expect(sentOf(asked)).toEqual(['PUT /api/apis/shop/name'])
        expect(screenText()).toContain('L’API s’appelle maintenant store.')
        expect(listReads(asked)).toBe(2)
        expect(router.currentRoute.value.path).toBe('/apis/store')
    })

    it.each(REFUSALS)(
        'shows a name refused as %s under its field, until retyped',
        async (code, line) => {
            await openApis('/apis/shop', [SHOP], refusing([{ path: 'name', code, params: {} }]))
            await press('Renommer')
            await type('Nom', 'store')
            await pressInDialog('Renommer')

            expect(errorOf('Nom')).toContain(line)
            await type('Nom', 'store2')

            expect(errorOf('Nom')).not.toContain(line)
        }
    )

    it('shows a conflict, and offers to read the APIs again', async () => {
        const { asked } = await openApis('/apis/shop', [SHOP], conflict)
        await press('Renommer')
        await type('Nom', 'store')
        await pressInDialog('Renommer')

        expect(screenText()).toContain(REFUSED)
        await press('Relire le schéma')

        expect(listReads(asked)).toBe(2)
    })

    it('asks before opening, when what is shown is not saved', async () => {
        await openApis('/apis/shop', [
            withShop({ tables: [servedTable('items', [servedField('titre')])] })
        ])
        await openTable('items')
        await press('Servir le champ nom')
        await press('Renommer')

        expect(screenText()).toContain(NOT_SAVED)
        await press('Annuler')
        expect(screenText()).not.toContain('Renommer l’API shop')

        await press('Renommer')
        await press('Confirmer')
        expect(screenText()).toContain('Renommer l’API shop')
    })
})
