import type { VueWrapper } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import { ARCHIVE_JOB, type Archive, type ArchiveList, RESTORE_JOB } from '@/api/archives'
import type { RunState } from '@/api/jobs'
import { formatDate, formatSize } from '@/i18n/formats'
import {
    anArchive,
    aReply,
    type ArchivesReply,
    archiveReads,
    listed,
    MB,
    setupArchivesPage,
    TIME
} from '@/test/archives'
import { jsonResponse } from '@/test/fixtures'
import { aJob, aRun, runningJob } from '@/test/jobs'
import {
    byLabel,
    dialog,
    isShown,
    NBSP,
    press,
    screenText,
    sentOf,
    type as typeIn
} from '@/test/server'

const SENT = 'Copie envoyée sur le stockage'
const NOT_SENT = 'La dernière archive n’est pas encore sur le stockage.'
const NO_STORAGE = `Aucun stockage n’est réglé${NBSP}: si ce serveur est perdu, les archives le sont aussi.`
const STORAGE_ERROR = `Le stockage ne répond pas${NBSP}: seules les archives de ce serveur sont listées.`
const PINNED_REMOVAL = `L’archive du ${TIME} est épinglée${NBSP}: retirez l’épingle d’abord.`

describe('the archives page', () => {
    const openArchives = setupArchivesPage()

    const cardText = (wrapper: VueWrapper) => wrapper.find('article').text()

    it.each<[string, ArchivesReply, number]>([
        ['while the archive runs', aReply({}, [runningJob({}, { name: ARCHIVE_JOB })]), 2000],
        ['while a restore runs', aReply({}, [runningJob({}, { name: RESTORE_JOB })]), 2000],
        ['otherwise', aReply(), 15000]
    ])('reads again %s, after the delay of the last answer', async (when, reply, delay) => {
        const { asked } = await openArchives([reply])

        expect(archiveReads(asked), when).toBe(1)
        await vi.advanceTimersByTimeAsync(delay - 1)
        expect(archiveReads(asked), when).toBe(1)
        await vi.advanceTimersByTimeAsync(1)
        expect(archiveReads(asked), when).toBe(2)
    })

    it('tells the last archive and the next one', async () => {
        await openArchives([aReply({ archives: [anArchive()], next_at: '2026-12-28T03:00:00Z' })])

        expect(screenText()).toContain(`Dernière archive${NBSP}: ${TIME}`)
        expect(screenText()).toContain(`Prochaine${NBSP}: ${formatDate('2026-12-28T03:00:00Z')}`)
    })

    it.each<[string, Partial<ArchiveList>, string[], string[]]>([
        [
            'on storage',
            { archives: [anArchive({ on_storage: true })] },
            [SENT],
            [NOT_SENT, NO_STORAGE, STORAGE_ERROR]
        ],
        [
            'not on storage',
            { archives: [anArchive()] },
            [NOT_SENT],
            [SENT, NO_STORAGE, STORAGE_ERROR]
        ],
        [
            'no storage',
            { storage: false, archives: [anArchive()] },
            [NO_STORAGE],
            [SENT, NOT_SENT, STORAGE_ERROR]
        ],
        [
            'storage failing',
            { storage_error: true, archives: [anArchive({ on_storage: true })] },
            [STORAGE_ERROR],
            [SENT, NOT_SENT, NO_STORAGE]
        ]
    ])('tells where the latest archive is kept, %s', async (_, list, shown, hidden) => {
        await openArchives([aReply(list)])

        for (const text of shown) expect(screenText()).toContain(text)
        for (const text of hidden) expect(screenText()).not.toContain(text)
    })

    it.each<[RunState, boolean]>([
        ['failed', true],
        ['done', false]
    ])('tells that the last archive failed, when its run is %s', async (state, shown) => {
        await openArchives([
            aReply({ archives: [anArchive()] }, [
                aJob({ name: ARCHIVE_JOB, runs: [aRun({ state, error: 'disk full' })] })
            ])
        ])

        expect(screenText().includes(`La dernière archive a échoué${NBSP}: disk full`)).toBe(shown)
    })

    it.each<[string, ArchivesReply, string]>([
        [
            'on storage',
            aReply({ archives: [anArchive({ on_storage: true })] }),
            'Vos données sont à l’abri.'
        ],
        ['not on storage', listed, 'Vos données ne sont pas bien à l’abri.'],
        ['no archive', aReply(), 'Vos données ne sont pas bien à l’abri.']
    ])('tells whether the data is safe, %s', async (_, reply, text) => {
        await openArchives([reply])

        expect(screenText()).toContain(text)
    })

    it.each<[string, ArchivesReply]>([
        ['with archives', listed],
        ['with none', aReply()]
    ])('shows one make button on screen, %s', async (_, reply) => {
        await openArchives([reply])

        expect(
            document.querySelectorAll('[aria-label="Faire une archive maintenant"]')
        ).toHaveLength(1)
    })

    it('says that no archive is made yet', async () => {
        await openArchives([aReply()])

        expect(screenText()).toContain('Aucune archive')
        expect(screenText()).toContain('Une archive est faite automatiquement, et à la demande.')
    })

    it('makes an archive on request, then reads the list at once', async () => {
        const { asked } = await openArchives([aReply(), aReply()])
        await press('Faire une archive maintenant')

        expect(sentOf(asked)).toEqual(['POST /api/archives'])
        expect(archiveReads(asked)).toBe(2)
    })

    it('tells an archive refused because one runs, then reads the list at once', async () => {
        const { asked } = await openArchives(
            [aReply(), aReply()],
            jsonResponse({ code: 'running' }, 409)
        )
        await press('Faire une archive maintenant')

        expect(screenText()).toContain('Cette tâche tourne déjà.')
        expect(archiveReads(asked)).toBe(2)
    })

    it.each([ARCHIVE_JOB, RESTORE_JOB])('offers no archive while %s runs', async (name) => {
        await openArchives([aReply({}, [runningJob({}, { name })])])

        expect(isShown('Faire une archive maintenant')).toBe(false)
    })

    it.each<[string, string]>([
        [ARCHIVE_JOB, 'Archivage'],
        [RESTORE_JOB, 'Restauration d’une archive']
    ])('shows the work under way, %s', async (name, title) => {
        await openArchives([
            aReply({}, [runningJob({ step: 'Export', done: 12 * MB, total: 40 * MB }, { name })])
        ])
        const bar = byLabel(`Avancement de ${title}`) as HTMLProgressElement

        expect(screenText()).toContain(title)
        expect(screenText()).toContain('Export')
        expect(bar.value).toBe(12 * MB)
        expect(bar.max).toBe(40 * MB)
        expect(screenText()).toContain(`12${NBSP}Mo sur 40${NBSP}Mo`)
    })

    it('says that a stop is asked, in place of its button', async () => {
        await openArchives([aReply({}, [runningJob({ canceling: true }, { name: ARCHIVE_JOB })])])

        expect(screenText()).toContain('Arrêt demandé…')
        expect(isShown('Arrêter Archivage')).toBe(false)
    })

    it.each<[string, string, string[]]>([
        ['cancelled', 'Annuler', []],
        ['confirmed', 'Confirmer', ['POST /api/jobs/_archive/cancel']]
    ])('asks before a stop of the archive, and when %s', async (_, answer, requests) => {
        const { asked } = await openArchives([
            aReply({}, [runningJob({}, { name: ARCHIVE_JOB })]),
            aReply()
        ])
        await press('Arrêter Archivage')

        expect(dialog()?.textContent).toContain(
            `Arrêter la tâche «${NBSP}Archivage${NBSP}»${NBSP}?`
        )
        await press(answer)

        expect(sentOf(asked)).toEqual(requests)
        expect(archiveReads(asked)).toBe(requests.length ? 2 : 1)
    })

    it.each<[Archive['reason'], string]>([
        ['night', 'Automatique'],
        ['asked', 'Demandée'],
        ['restore', 'Avant une restauration'],
        ['change', 'Avant une mise à jour']
    ])('says why an archive was made, %s', async (reason, text) => {
        const { wrapper } = await openArchives([aReply({ archives: [anArchive({ reason })] })])

        expect(cardText(wrapper)).toContain(text)
    })

    it('tells the size of an archive', async () => {
        const { wrapper } = await openArchives([listed])

        expect(cardText(wrapper)).toContain(formatSize(12 * MB))
    })

    it.each<[Partial<Archive>, string, boolean]>([
        [{ on_disk: true }, 'Ce serveur', true],
        [{ on_disk: false }, 'Ce serveur', false],
        [{ on_storage: true }, 'Stockage', true],
        [{ on_storage: false }, 'Stockage', false]
    ])('tells where an archive is kept, given %j', async (given, text, shown) => {
        const { wrapper } = await openArchives([aReply({ archives: [anArchive(given)] })])

        expect(cardText(wrapper).includes(text)).toBe(shown)
    })

    it.each<[string, string]>([
        ['Nuit de prod', 'Nuit de prod'],
        ['', 'Épinglée']
    ])('tells a pinned archive by its label, or as pinned without one: %j', async (label, text) => {
        const { wrapper } = await openArchives([
            aReply({ archives: [anArchive({ pinned: true, label })] })
        ])

        expect(cardText(wrapper)).toContain(text)
    })

    it('keeps a label on an archive, and closes the window once saved', async () => {
        const { asked } = await openArchives([listed, listed])
        await press(`Épingler l’archive du ${TIME}`)

        expect(dialog()?.textContent).toContain('Garder cette archive')
        await typeIn('Libellé', 'Nuit de prod', dialog() as HTMLElement)
        await press('Enregistrer')

        expect(sentOf(asked)).toEqual(['PUT /api/archives/a1/pin'])
        expect(asked.find(({ method }) => method === 'PUT')?.body).toEqual({
            label: 'Nuit de prod'
        })
        expect(dialog()).toBeNull()
    })

    it('keeps the window open when the label is refused', async () => {
        await openArchives([listed], jsonResponse({ code: 'unavailable' }, 503))
        await press(`Épingler l’archive du ${TIME}`)
        await typeIn('Libellé', 'Nuit de prod', dialog() as HTMLElement)
        await press('Enregistrer')

        expect(dialog()).not.toBeNull()
    })

    it('starts the window from the label in place', async () => {
        await openArchives([
            aReply({ archives: [anArchive({ pinned: true, label: 'Nuit de prod' })] })
        ])
        await press(`Changer le libellé de l’archive du ${TIME}`)

        expect((byLabel('Libellé', dialog() as HTMLElement) as HTMLInputElement).value).toBe(
            'Nuit de prod'
        )
    })

    it('unpins an archive', async () => {
        const pinned = aReply({ archives: [anArchive({ pinned: true, label: 'Nuit de prod' })] })
        const { asked } = await openArchives([pinned, pinned])
        await press(`Désépingler l’archive du ${TIME}`)

        expect(sentOf(asked)).toEqual(['DELETE /api/archives/a1/pin'])
    })

    it('links an archive to its content', async () => {
        await openArchives([listed])

        expect(byLabel(`Télécharger l’archive du ${TIME}`).getAttribute('href')).toBe(
            '/api/archives/a1/content'
        )
    })

    it.each<[string, string, string[]]>([
        ['cancelled', 'Annuler', []],
        ['confirmed', 'Confirmer', ['DELETE /api/archives/a1']]
    ])('asks before a removal, and when %s', async (_, answer, requests) => {
        const { asked } = await openArchives([listed, aReply()])
        await press(`Supprimer l’archive du ${TIME}`)

        expect(dialog()?.textContent).toContain(`Supprimer l’archive du ${TIME}${NBSP}?`)
        await press(answer)

        expect(sentOf(asked)).toEqual(requests)
        expect(archiveReads(asked)).toBe(requests.length ? 2 : 1)
    })

    it('tells a removal refused because the archive is pinned, then reads the list', async () => {
        const { asked } = await openArchives(
            [listed, listed],
            jsonResponse({ code: 'pinned' }, 409)
        )
        await press(`Supprimer l’archive du ${TIME}`)
        await press('Confirmer')

        expect(screenText()).toContain(
            `Cette archive est épinglée${NBSP}: retirez l’épingle d’abord.`
        )
        expect(archiveReads(asked)).toBe(2)
    })

    it('does not remove a pinned archive', async () => {
        await openArchives([
            aReply({ archives: [anArchive({ pinned: true, label: 'Nuit de prod' })] })
        ])

        expect((byLabel(PINNED_REMOVAL) as HTMLButtonElement).disabled).toBe(true)
    })
})
