import { flushPromises } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { ApiVersion } from '@/api/apis'
import { jsonResponse } from '@/test/fixtures'
import {
    type Asked,
    byLabel,
    dialog,
    isShown,
    NBSP,
    pick,
    press,
    screenText,
    selectOf,
    sentOf
} from '@/test/server'
import {
    aMainApi,
    aVersion,
    anApiList,
    listReads,
    openTable,
    rowOf,
    servedField,
    servedTable,
    setupApisPage,
    withShop
} from '@/test/apis'

const NOW = new Date('2026-12-29T12:00:00Z')
const RECENT = '2026-12-20T10:00:00Z'
const OLD = '2026-06-01T10:00:00Z'
const RETIRE = 'Retirer les anciennes versions'
const KEEP = 'Plus ancienne version à garder'
const NOT_SAVED = 'Des modifications ne sont pas enregistrées.'
const REFUSED = 'La version en place a changé entre-temps.'
const RECENT_ONE = `v3${NBSP}: utilisée il y a moins de 30 jours. Les applications qui la lisent cesseront de marcher.`
const RECENT_SEVERAL = `v3, v2${NBSP}: utilisées il y a moins de 30 jours. Les applications qui les lisent cesseront de marcher.`

const listOf = (versions: ApiVersion[]) => anApiList([aMainApi({ current: 'v4', versions })])
const THREE = listOf([aVersion({ name: 'v1' }), aVersion({ name: 'v2' }), aVersion({ name: 'v3' })])

const radioOf = (how: string) => {
    const input = document.querySelector<HTMLInputElement>(`input[type="radio"][value="${how}"]`)
    if (!input) throw new Error(`no radio ${how}`)
    return input
}

const choose = async (how: string) => {
    radioOf(how).click()
    await flushPromises()
}

const keepOptions = () => [...selectOf(KEEP).options].map((option) => option.textContent.trim())
const keepValue = () => selectOf(KEEP).value
const concernedNames = () =>
    [...(dialog()?.querySelectorAll('li') ?? [])].flatMap(
        (li) => li.textContent.match(/^v\d+/) ?? []
    )
const isDisabled = (label: string) => byLabel(label).hasAttribute('disabled')
const isRetire = ({ url }: Asked) => url.endsWith('/versions/retire')
const retireBody = (asked: Asked[]) => asked.find(({ method }) => method === 'POST')?.body
const putBody = (asked: Asked[]) => asked.find(({ method }) => method === 'PUT')?.body
const retiredAs = (versions: string[]) => (asked: Asked) =>
    isRetire(asked) ? jsonResponse({ version: 4, versions }) : undefined
const refusedAs = (asked: Asked) =>
    isRetire(asked) ? jsonResponse({ code: 'conflict' }, 409) : undefined

describe('retiring the former versions of an API', () => {
    const openApis = setupApisPage()

    beforeEach(() => {
        vi.useFakeTimers({ toFake: ['Date'] })
        vi.setSystemTime(NOW)
    })

    it('is offered from two frozen versions, not from one', async () => {
        await openApis('/apis/main', [listOf([aVersion({ name: 'v1' })])])

        expect(isShown(RETIRE)).toBe(false)
    })

    it('is offered from two frozen versions', async () => {
        await openApis('/apis/main', [listOf([aVersion({ name: 'v1' }), aVersion({ name: 'v2' })])])

        expect(isShown(RETIRE)).toBe(true)
    })

    it('asks about the changes not saved before opening the window, on a named API', async () => {
        await openApis('/apis/shop', [
            withShop({
                current: 'v3',
                tables: [servedTable('items', [servedField('titre')])],
                versions: [aVersion({ name: 'v1' }), aVersion({ name: 'v2' })]
            })
        ])
        await openTable('items')
        await press('Servir le champ nom')
        await press(RETIRE)

        expect(screenText()).toContain(NOT_SAVED)
        expect(isShown(KEEP)).toBe(false)
        await press('Confirmer')

        expect(isShown(KEEP)).toBe(true)
    })

    it('offers the current version first and preselected, then the frozen ones but the oldest', async () => {
        await openApis('/apis/main', [THREE])
        await press(RETIRE)

        expect(keepOptions()).toEqual(['v4 (actuelle)', 'v3', 'v2'])
        expect(keepValue()).toBe('v4')
    })

    it('lists the versions concerned, latest first, and follows the one kept', async () => {
        await openApis('/apis/main', [THREE])
        await press(RETIRE)

        expect(concernedNames()).toEqual(['v3', 'v2', 'v1'])
        await pick(KEEP, 'v3')

        expect(concernedNames()).toEqual(['v2', 'v1'])
    })

    it('is on its defaults each time it is opened, after a cancel', async () => {
        await openApis('/apis/main', [THREE])
        await press(RETIRE)
        await pick(KEEP, 'v3')
        await choose('delete')
        await press('Annuler')
        await press(RETIRE)

        expect(keepValue()).toBe('v4')
        expect(radioOf('deprecate').checked).toBe(true)
    })

    it('closes on cancel and sends nothing', async () => {
        const { asked } = await openApis('/apis/main', [THREE])
        await press(RETIRE)
        await press('Annuler')

        expect(isShown(KEEP)).toBe(false)
        expect(sentOf(asked)).toEqual([])
    })

    it('warns, when deleting, of a version used less than 30 days ago', async () => {
        await openApis('/apis/main', [
            listOf([
                aVersion({ name: 'v1' }),
                aVersion({ name: 'v2', last_used_at: OLD }),
                aVersion({ name: 'v3', last_used_at: RECENT })
            ])
        ])
        await press(RETIRE)

        expect(screenText()).not.toContain(RECENT_ONE)
        await choose('delete')

        expect(screenText()).toContain(RECENT_ONE)
    })

    it('names the versions used less than 30 days ago, latest first', async () => {
        await openApis('/apis/main', [
            listOf([
                aVersion({ name: 'v1' }),
                aVersion({ name: 'v2', last_used_at: RECENT }),
                aVersion({ name: 'v3', last_used_at: RECENT })
            ])
        ])
        await press(RETIRE)
        await choose('delete')

        expect(screenText()).toContain(RECENT_SEVERAL)
    })

    it('warns of nothing when the versions concerned were used earlier or never', async () => {
        await openApis('/apis/main', [
            listOf([
                aVersion({ name: 'v1' }),
                aVersion({ name: 'v2', last_used_at: OLD }),
                aVersion({ name: 'v3', last_used_at: RECENT })
            ])
        ])
        await press(RETIRE)
        await pick(KEEP, 'v3')
        await choose('delete')

        expect(screenText()).not.toContain('moins de 30 jours')
    })

    it('names the action after the count of versions concerned', async () => {
        await openApis('/apis/main', [THREE])
        await press(RETIRE)

        expect(isShown('Déprécier 3 versions')).toBe(true)
        await pick(KEEP, 'v2')

        expect(isShown('Déprécier 1 version')).toBe(true)
        await choose('delete')

        expect(isShown('Supprimer 1 version')).toBe(true)
    })

    it('disables deprecating when all the versions concerned are deprecated already', async () => {
        await openApis('/apis/main', [
            listOf([
                aVersion({ name: 'v1', deprecated_at: OLD }),
                aVersion({ name: 'v2', deprecated_at: OLD }),
                aVersion({ name: 'v3' })
            ])
        ])
        await press(RETIRE)

        expect(isDisabled('Déprécier 3 versions')).toBe(false)
        await pick(KEEP, 'v3')

        expect(isDisabled('Déprécier 2 versions')).toBe(true)
        await choose('delete')

        expect(isDisabled('Supprimer 2 versions')).toBe(false)
    })

    it('deprecates the versions concerned, then reads the APIs again', async () => {
        const { asked } = await openApis('/apis/main', [THREE], retiredAs(['v2', 'v1']))
        await press(RETIRE)
        await pick(KEEP, 'v3')
        await press('Déprécier 2 versions')

        expect(sentOf(asked)).toEqual(['POST /api/apis/main/versions/retire'])
        expect(retireBody(asked)).toEqual({ version: 3, keep: 'v3', how: 'deprecate' })
        expect(isShown(KEEP)).toBe(false)
        expect(screenText()).toContain('2 versions dépréciées.')
        expect(listReads(asked)).toBe(2)
    })

    it('deprecates the versions of a named API at its own address', async () => {
        const { asked } = await openApis(
            '/apis/shop',
            [
                withShop({
                    current: 'v4',
                    versions: [
                        aVersion({ name: 'v1' }),
                        aVersion({ name: 'v2' }),
                        aVersion({ name: 'v3' })
                    ]
                })
            ],
            retiredAs(['v2', 'v1'])
        )
        await press(RETIRE)
        await pick(KEEP, 'v3')
        await press('Déprécier 2 versions')

        expect(sentOf(asked)).toEqual(['POST /api/apis/shop/versions/retire'])
        expect(retireBody(asked)).toEqual({ version: 3, keep: 'v3', how: 'deprecate' })
    })

    it('deletes the versions concerned, and stays on the API', async () => {
        const { asked, router } = await openApis('/apis/main', [THREE], retiredAs(['v2', 'v1']))
        await press(RETIRE)
        await pick(KEEP, 'v3')
        await choose('delete')
        await press('Supprimer 2 versions')

        expect(sentOf(asked)).toEqual(['POST /api/apis/main/versions/retire'])
        expect(retireBody(asked)).toEqual({ version: 3, keep: 'v3', how: 'delete' })
        expect(router.currentRoute.value.path).toBe('/apis/main')
        expect(screenText()).toContain('2 versions supprimées.')
    })

    it('tells a refused retirement, reads the APIs again, and keeps the window open', async () => {
        const { asked } = await openApis('/apis/main', [THREE], refusedAs)
        await press(RETIRE)
        await press('Déprécier 3 versions')

        expect(screenText()).toContain(REFUSED)
        expect(listReads(asked)).toBe(2)
        expect(isShown(KEEP)).toBe(true)
    })

    it('shows a deprecated version in place of its active badge', async () => {
        await openApis('/apis/main', [
            listOf([
                aVersion({ name: 'v1', deprecated_at: OLD }),
                aVersion({ name: 'v2', on: false, deprecated_at: OLD }),
                aVersion({ name: 'v3' })
            ])
        ])

        expect(rowOf('v1')).toContain('Dépréciée')
        expect(rowOf('v1')).not.toContain('Active')
        expect(rowOf('v2')).toContain('Éteinte')
        expect(rowOf('v2')).toContain('Dépréciée')
        expect(rowOf('v3')).toContain('Active')
    })

    it('saves the deprecation of a version at once, with no confirmation', async () => {
        const { asked } = await openApis('/apis/main/v1', [
            listOf([aVersion({ name: 'v1' }), aVersion({ name: 'v2' })])
        ])
        await press('Dépréciée')
        await press('Enregistrer')

        expect(sentOf(asked)).toEqual(['PUT /api/apis/main/versions/v1'])
        expect(putBody(asked)).toEqual({ version: 3, on: true, deprecated: true, tables: [] })
    })
})
