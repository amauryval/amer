import { describe, expect, it } from 'vitest'
import { jsonResponse } from '@/test/fixtures'
import { type Asked, isShown, NBSP, press, screenText, sentOf } from '@/test/server'
import {
    aMainApi,
    anApiList,
    boxOf,
    listReads,
    servedField,
    servedTable,
    setupApisPage,
    tick
} from '@/test/apis'

const TITRE_NOM = [servedField('titre'), servedField('nom')]
const TEXTE_STATUT = [servedField('texte'), servedField('statut')]
const READ_ONLY = anApiList([
    aMainApi({
        tables: [
            servedTable('items', TITRE_NOM, 'items', ['read']),
            servedTable('comments', TEXTE_STATUT)
        ]
    })
])
const CHOICES = 'Choisissez ce que les applications peuvent faire avec chaque table.'
const REFUSED = 'La version en place a changé entre-temps.'
const lost = (operation: string) =>
    `La table «${NBSP}items${NBSP}» ne permet plus «${NBSP}${operation}${NBSP}».`

const putBody = (asked: Asked[]) => asked.find(({ method }) => method === 'PUT')?.body
const conflict = ({ method }: Asked) =>
    method === 'PUT' ? jsonResponse({ code: 'conflict' }, 409) : undefined

describe('what the main API allows', () => {
    const openApis = setupApisPage()

    it('shows the four operations of each table, the last one ticked disabled', async () => {
        await openApis('/apis/main', [READ_ONLY])

        expect(document.querySelectorAll('input[type="checkbox"]')).toHaveLength(8)
        expect(boxOf('Lire').disabled).toBe(true)
        expect(boxOf('Créer').disabled).toBe(false)
    })

    it('edits no name nor field, deletes nothing, and explains what toggling changes', async () => {
        await openApis('/apis/main', [READ_ONLY])

        expect(screenText()).toContain(CHOICES)
        expect(boxOf('Lire').closest('label')?.textContent?.trim()).toBe('Lire')
        expect(isShown('Nom donné à la table items')).toBe(false)
        expect(isShown('Renommer')).toBe(false)
        expect(
            [...document.querySelectorAll('[aria-label="Supprimer"]')].filter(
                (element) => element.tagName !== 'INPUT'
            )
        ).toHaveLength(0)
    })

    it('saves the operations taken away once confirmed, with the changed table alone', async () => {
        const { asked } = await openApis('/apis/main', [anApiList()])
        await tick('Créer')
        await tick('Modifier')
        await tick('Supprimer')
        await press('Enregistrer')

        expect(screenText()).toContain(lost('Créer'))
        expect(screenText()).toContain(lost('Modifier'))
        expect(screenText()).toContain(lost('Supprimer'))
        await press('Confirmer')

        expect(sentOf(asked)).toEqual(['PUT /api/apis/main'])
        expect(putBody(asked)).toEqual({ version: 3, allows: { items: ['read'] } })
    })

    it('asks before taking an operation away, and sends nothing when cancelled', async () => {
        const { asked } = await openApis('/apis/main', [anApiList()])
        await tick('Supprimer')
        await press('Enregistrer')

        expect(screenText()).toContain(lost('Supprimer'))
        await press('Annuler')

        expect(sentOf(asked)).toEqual([])
    })

    it('saves an operation added at once, without a question', async () => {
        const { asked } = await openApis('/apis/main', [READ_ONLY])
        await tick('Créer')
        await press('Enregistrer')

        expect(isShown('Confirmer')).toBe(false)
        expect(sentOf(asked)).toEqual(['PUT /api/apis/main'])
        expect(putBody(asked)).toEqual({ version: 3, allows: { items: ['read', 'create'] } })
    })

    it('offers to read the APIs again after a conflict', async () => {
        const { asked } = await openApis('/apis/main', [READ_ONLY], conflict)
        await tick('Créer')
        await press('Enregistrer')

        expect(screenText()).toContain(REFUSED)
        await press('Relire le schéma')

        expect(listReads(asked)).toBe(2)
    })

    it('shows pending changes and keeps copy available for saved operations', async () => {
        await openApis('/apis/main', [READ_ONLY])
        expect(screenText()).toContain('Désactivée')
        await tick('Créer')

        expect(screenText()).toContain('Activation après enregistrement')
        expect(isShown('Copier GET /api/v2/table/items')).toBe(true)
        expect(isShown('Copier POST /api/v2/table/items')).toBe(false)
    })
})
