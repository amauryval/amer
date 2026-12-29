import { describe, expect, it } from 'vitest'
import { jsonResponse } from '@/test/fixtures'
import { type Asked, isShown, NBSP, press, screenText, sentOf } from '@/test/server'
import {
    aMainApi,
    aNamedApi,
    anApiList,
    aVersion,
    listReads,
    openTable,
    rowNames,
    servedField,
    servedTable,
    setupApisPage
} from '@/test/apis'

const question = (current: string, next: string) =>
    `Passer à ${next}${NBSP}? ${current} gardera les tables et les champs d’aujourd’hui, sous leurs noms actuels. Vos prochains changements iront dans ${next}.`
const NOT_SAVED = 'Des modifications ne sont pas enregistrées.'
const REFUSED = 'La version en place a changé entre-temps.'

const postedBody = (asked: Asked[]) => asked.find(({ method }) => method === 'POST')?.body

describe('passing to the next version of an API', () => {
    const openApis = setupApisPage()

    it('names the next version after the current one, whatever the frozen ones', async () => {
        await openApis('/apis/main', [
            anApiList([
                aMainApi({
                    current: 'v3',
                    versions: [aVersion({ name: 'v1' }), aVersion({ name: 'v2' })]
                })
            ])
        ])

        expect(isShown('Passer à v4')).toBe(true)
    })

    it('asks before freezing the current version, and names the next one', async () => {
        const { asked } = await openApis('/apis/main', [
            anApiList([aMainApi({ current: 'v1', versions: [] })])
        ])
        await press('Passer à v2')

        expect(screenText()).toContain(question('v1', 'v2'))
        expect(sentOf(asked)).toEqual([])
    })

    it('sends nothing when the freezing is cancelled', async () => {
        const { asked } = await openApis('/apis/main', [
            anApiList([aMainApi({ current: 'v1', versions: [] })])
        ])
        await press('Passer à v2')
        await press('Annuler')

        expect(sentOf(asked)).toEqual([])
    })

    it('freezes the current version with its number, then reads the APIs again', async () => {
        const { asked } = await openApis('/apis/main', [
            anApiList([aMainApi({ current: 'v1', versions: [] })]),
            anApiList([aMainApi({ current: 'v2', versions: [aVersion({ name: 'v1' })] })])
        ])
        await press('Passer à v2')
        await press('Confirmer')

        expect(sentOf(asked)).toEqual(['POST /api/apis/main/versions'])
        expect(postedBody(asked)).toEqual({ version: 3 })
        expect(screenText()).toContain('v1 est figée. La version actuelle est v2.')
        expect(rowNames()).toEqual(['v1'])
        expect(screenText()).toContain('/api/v2')
        expect(listReads(asked)).toBe(2)
    })

    it('tells a refused freezing, then reads the APIs again', async () => {
        const { asked } = await openApis(
            '/apis/main',
            [anApiList([aMainApi({ current: 'v1', versions: [] })])],
            ({ method }) =>
                method === 'POST' ? jsonResponse({ code: 'conflict' }, 409) : undefined
        )
        await press('Passer à v2')
        await press('Confirmer')

        expect(screenText()).toContain(REFUSED)
        expect(listReads(asked)).toBe(2)
    })

    it('freezes the current version of a named API at its own address', async () => {
        const { asked } = await openApis('/apis/shop', [
            anApiList([aMainApi(), aNamedApi({ current: 'v1' })])
        ])
        await press('Passer à v2')
        await press('Confirmer')

        expect(sentOf(asked)).toEqual(['POST /api/apis/shop/versions'])
        expect(postedBody(asked)).toEqual({ version: 3 })
    })

    it('asks about the changes not saved first, then about the freezing, on a named API', async () => {
        const { asked } = await openApis('/apis/shop', [
            anApiList([
                aMainApi(),
                aNamedApi({ tables: [servedTable('items', [servedField('titre')])] })
            ])
        ])
        await openTable('items')
        await press('Servir le champ nom')
        await press('Passer à v3')

        expect(screenText()).toContain(NOT_SAVED)
        await press('Confirmer')

        expect(screenText()).toContain(question('v2', 'v3'))
        await press('Annuler')

        expect(sentOf(asked)).toEqual([])
    })
})
