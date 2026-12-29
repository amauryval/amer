import { flushPromises } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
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
    aVersion,
    aVersionList,
    openTable,
    rowOf,
    servedField,
    servedTable,
    setupVersionsPage,
    versionReads
} from '@/test/versions'

const NOW = new Date('2026-12-29T12:00:00Z')
const RECENT = '2026-12-20T10:00:00Z'
const OLD = '2026-06-01T10:00:00Z'
const RETIRE = 'Retirer les anciennes versions'
const KEEP = 'Plus ancienne version à garder'
const RETIRE_URL = '/api/versions/retire'
const NOT_SAVED = 'Des modifications ne sont pas enregistrées.'
const REFUSED = 'La version en place a changé entre-temps.'
const RECENT_ONE = `v3${NBSP}: utilisée il y a moins de 30 jours. Les applications qui la lisent cesseront de marcher.`
const RECENT_SEVERAL = `v3, v2${NBSP}: utilisées il y a moins de 30 jours. Les applications qui les lisent cesseront de marcher.`

const THREE = aVersionList({
    versions: [aVersion({ name: 'v1' }), aVersion({ name: 'v2' }), aVersion({ name: 'v3' })]
})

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
const retireBody = (asked: Asked[]) => asked.find(({ url }) => url === RETIRE_URL)?.body
const putBody = (asked: Asked[]) => asked.find(({ method }) => method === 'PUT')?.body
const retiredAs = (versions: string[]) => (asked: Asked) =>
    asked.url === RETIRE_URL ? jsonResponse({ version: 4, versions }) : undefined
const refusedAs = (asked: Asked) =>
    asked.url === RETIRE_URL ? jsonResponse({ code: 'conflict' }, 409) : undefined

describe('retiring the former versions', () => {
    const openVersions = setupVersionsPage()

    beforeEach(() => {
        vi.useFakeTimers({ toFake: ['Date'] })
        vi.setSystemTime(NOW)
    })

    it('is offered from two frozen versions, not from one', async () => {
        await openVersions('/versions', [aVersionList({ versions: [aVersion({ name: 'v1' })] })])

        expect(isShown(RETIRE)).toBe(false)
    })

    it('is offered from two frozen versions', async () => {
        await openVersions('/versions', [
            aVersionList({ versions: [aVersion({ name: 'v1' }), aVersion({ name: 'v2' })] })
        ])

        expect(isShown(RETIRE)).toBe(true)
    })

    it('asks about the changes not saved before opening the window', async () => {
        await openVersions('/versions/v1', [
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
        await press(RETIRE)

        expect(screenText()).toContain(NOT_SAVED)
        expect(isShown(KEEP)).toBe(false)
        await press('Confirmer')

        expect(isShown(KEEP)).toBe(true)
    })

    it('offers the current version first and preselected, then the frozen ones but the oldest', async () => {
        await openVersions('/versions', [THREE])
        await press(RETIRE)

        expect(keepOptions()).toEqual(['v4 (actuelle)', 'v3', 'v2'])
        expect(keepValue()).toBe('v4')
    })

    it('lists the versions concerned, latest first, and follows the one kept', async () => {
        await openVersions('/versions', [THREE])
        await press(RETIRE)

        expect(concernedNames()).toEqual(['v3', 'v2', 'v1'])
        await pick(KEEP, 'v3')

        expect(concernedNames()).toEqual(['v2', 'v1'])
    })

    it('is on its defaults each time it is opened, after a cancel', async () => {
        await openVersions('/versions', [THREE])
        await press(RETIRE)
        await pick(KEEP, 'v3')
        await choose('delete')
        await press('Annuler')
        await press(RETIRE)

        expect(keepValue()).toBe('v4')
        expect(radioOf('deprecate').checked).toBe(true)
    })

    it('closes on cancel and sends nothing', async () => {
        const { asked } = await openVersions('/versions', [THREE])
        await press(RETIRE)
        await press('Annuler')

        expect(isShown(KEEP)).toBe(false)
        expect(sentOf(asked)).toEqual([])
    })

    it('warns, when deleting, of a version used less than 30 days ago', async () => {
        await openVersions('/versions', [
            aVersionList({
                versions: [
                    aVersion({ name: 'v1' }),
                    aVersion({ name: 'v2', last_used_at: OLD }),
                    aVersion({ name: 'v3', last_used_at: RECENT })
                ]
            })
        ])
        await press(RETIRE)

        expect(screenText()).not.toContain(RECENT_ONE)
        await choose('delete')

        expect(screenText()).toContain(RECENT_ONE)
    })

    it('names the versions used less than 30 days ago, latest first', async () => {
        await openVersions('/versions', [
            aVersionList({
                versions: [
                    aVersion({ name: 'v1' }),
                    aVersion({ name: 'v2', last_used_at: RECENT }),
                    aVersion({ name: 'v3', last_used_at: RECENT })
                ]
            })
        ])
        await press(RETIRE)
        await choose('delete')

        expect(screenText()).toContain(RECENT_SEVERAL)
    })

    it('warns of nothing when the versions concerned were used earlier or never', async () => {
        await openVersions('/versions', [
            aVersionList({
                versions: [
                    aVersion({ name: 'v1' }),
                    aVersion({ name: 'v2', last_used_at: OLD }),
                    aVersion({ name: 'v3', last_used_at: RECENT })
                ]
            })
        ])
        await press(RETIRE)
        await pick(KEEP, 'v3')
        await choose('delete')

        expect(screenText()).not.toContain('moins de 30 jours')
    })

    it('names the action after the count of versions concerned', async () => {
        await openVersions('/versions', [THREE])
        await press(RETIRE)

        expect(isShown('Déprécier 3 versions')).toBe(true)
        await pick(KEEP, 'v2')

        expect(isShown('Déprécier 1 version')).toBe(true)
        await choose('delete')

        expect(isShown('Supprimer 1 version')).toBe(true)
    })

    it('disables deprecating when all the versions concerned are deprecated already', async () => {
        await openVersions('/versions', [
            aVersionList({
                versions: [
                    aVersion({ name: 'v1', deprecated_at: OLD }),
                    aVersion({ name: 'v2', deprecated_at: OLD }),
                    aVersion({ name: 'v3' })
                ]
            })
        ])
        await press(RETIRE)

        expect(isDisabled('Déprécier 3 versions')).toBe(false)
        await pick(KEEP, 'v3')

        expect(isDisabled('Déprécier 2 versions')).toBe(true)
        await choose('delete')

        expect(isDisabled('Supprimer 2 versions')).toBe(false)
    })

    it('deprecates the versions concerned, then reads the list again', async () => {
        const { asked } = await openVersions('/versions', [THREE], retiredAs(['v2', 'v1']))
        await press(RETIRE)
        await pick(KEEP, 'v3')
        await press('Déprécier 2 versions')

        expect(sentOf(asked)).toEqual(['POST /api/versions/retire'])
        expect(retireBody(asked)).toEqual({ version: 3, keep: 'v3', how: 'deprecate' })
        expect(isShown(KEEP)).toBe(false)
        expect(screenText()).toContain('2 versions dépréciées.')
        expect(versionReads(asked)).toBe(2)
    })

    it('deletes the versions concerned, then goes back to the list when the one opened is among them', async () => {
        const { asked, router } = await openVersions(
            '/versions/v1',
            [THREE],
            retiredAs(['v2', 'v1'])
        )
        await press(RETIRE)
        await pick(KEEP, 'v3')
        await choose('delete')
        await press('Supprimer 2 versions')

        expect(sentOf(asked)).toEqual(['POST /api/versions/retire'])
        expect(retireBody(asked)).toEqual({ version: 3, keep: 'v3', how: 'delete' })
        expect(router.currentRoute.value.path).toBe('/versions')
        expect(screenText()).toContain('2 versions supprimées.')
    })

    it('keeps the one opened when it is not among those deleted', async () => {
        const { router } = await openVersions('/versions/v3', [THREE], retiredAs(['v2', 'v1']))
        await press(RETIRE)
        await pick(KEEP, 'v3')
        await choose('delete')
        await press('Supprimer 2 versions')

        expect(router.currentRoute.value.path).toBe('/versions/v3')
        expect(screenText()).toContain('2 versions supprimées.')
    })

    it('tells a refused retirement, reads the list again, and keeps the window open', async () => {
        const { asked } = await openVersions('/versions', [THREE], refusedAs)
        await press(RETIRE)
        await press('Déprécier 3 versions')

        expect(screenText()).toContain(REFUSED)
        expect(versionReads(asked)).toBe(2)
        expect(isShown(KEEP)).toBe(true)
    })

    it('shows a deprecated version in place of its active badge', async () => {
        await openVersions('/versions', [
            aVersionList({
                versions: [
                    aVersion({ name: 'v1', deprecated_at: OLD }),
                    aVersion({ name: 'v2', on: false, deprecated_at: OLD }),
                    aVersion({ name: 'v3' })
                ]
            })
        ])

        expect(rowOf('v1')).toContain('Dépréciée')
        expect(rowOf('v1')).not.toContain('Active')
        expect(rowOf('v2')).toContain('Éteinte')
        expect(rowOf('v2')).toContain('Dépréciée')
        expect(rowOf('v3')).toContain('Active')
    })

    it('saves the deprecation of a version at once, with no confirmation', async () => {
        const { asked } = await openVersions('/versions/v1', [
            aVersionList({ versions: [aVersion({ name: 'v1' }), aVersion({ name: 'v2' })] })
        ])
        await press('Dépréciée')
        await press('Enregistrer')

        expect(sentOf(asked)).toEqual(['PUT /api/versions/v1'])
        expect(putBody(asked)).toEqual({ version: 3, on: true, deprecated: true, tables: [] })
    })
})
