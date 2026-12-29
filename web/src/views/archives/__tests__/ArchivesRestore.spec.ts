import { beforeEach, describe, expect, it, vi } from 'vitest'
import { RESTORE_JOB } from '@/api/archives'
import type { Run, RunState } from '@/api/jobs'
import {
    anArchive,
    aReply,
    type ArchivesReply,
    archiveReads,
    listed,
    setupArchivesPage,
    TIME
} from '@/test/archives'
import { jsonResponse } from '@/test/fixtures'
import { aJob, aRun } from '@/test/jobs'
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
import { reloadSoon } from '@/views/archives/reload'

vi.mock('@/views/archives/reload', () => ({ reloadSoon: vi.fn() }))

const RESTORE_LABEL = `Pour confirmer, écrivez «${NBSP}restaurer${NBSP}»`
const STALE = 'Le serveur ne répond plus'
const WAITING = 'Le serveur redémarre avec les données de l’archive…'

const beforeRestore = aJob({ name: RESTORE_JOB, runs: [aRun({ id: 1 })] })
const restoring = aJob({
    name: RESTORE_JOB,
    running: aRun({ id: 2, state: 'running', finished_at: null })
})
const restoreEnded = (given: Partial<Run>) =>
    aJob({ name: RESTORE_JOB, runs: [aRun({ id: 2, ...given })] })

describe('the restore of an archive', () => {
    const openArchives = setupArchivesPage()

    beforeEach(() => {
        vi.mocked(reloadSoon).mockClear()
    })

    const startRestore = async (replies: ArchivesReply[], action?: Response) => {
        const server = await openArchives(replies, action)
        await press(`Restaurer l’archive du ${TIME}`)
        await typeIn(RESTORE_LABEL, 'restaurer', dialog() as HTMLElement)
        await press('Restaurer')
        return server
    }

    it.each<[string, boolean]>([
        ['restaurer', true],
        ['Restaurer', false],
        ['restaurer ', false],
        ['restaure', false]
    ])('enables the restore only on the exact word, typed %j', async (typed, enabled) => {
        await openArchives([listed])
        await press(`Restaurer l’archive du ${TIME}`)
        await typeIn(RESTORE_LABEL, typed, dialog() as HTMLElement)

        expect((byLabel('Restaurer', dialog() as HTMLElement) as HTMLButtonElement).disabled).toBe(
            !enabled
        )
    })

    it('sends the restore once confirmed, then reads the list at once', async () => {
        const { asked } = await startRestore([listed, listed])

        expect(sentOf(asked)).toEqual(['POST /api/archives/a1/restore'])
        expect(archiveReads(asked)).toBe(2)
        expect(dialog()).toBeNull()
    })

    it('says the restart while the reads fail, and not the stale warning', async () => {
        await startRestore([listed, 'down'])

        expect(screenText()).toContain(WAITING)
        expect(screenText()).not.toContain(STALE)
    })

    it('hides the archive button and reads again every 2 s while the restore is awaited', async () => {
        const { asked } = await startRestore([listed, listed])

        expect(isShown('Faire une archive maintenant')).toBe(false)
        expect(archiveReads(asked)).toBe(2)
        await vi.advanceTimersByTimeAsync(1999)
        expect(archiveReads(asked)).toBe(2)
        await vi.advanceTimersByTimeAsync(1)
        expect(archiveReads(asked)).toBe(3)
    })

    it('does not take a run left from before the request for the outcome', async () => {
        const before = aReply({ archives: [anArchive()] }, [beforeRestore])
        const after = aReply({ archives: [anArchive()] }, [restoreEnded({})])
        await startRestore([before, before, after])

        expect(screenText()).not.toContain('Restauration faite.')
        expect(vi.mocked(reloadSoon)).not.toHaveBeenCalled()
        await vi.advanceTimersByTimeAsync(2000)
        expect(screenText()).toContain('Restauration faite.')
        expect(vi.mocked(reloadSoon)).toHaveBeenCalledTimes(1)
    })

    it.each<[RunState, string, string, boolean]>([
        ['done', '', 'Restauration faite.', true],
        ['canceled', '', 'Restauration arrêtée.', false],
        ['interrupted', '', 'Restauration interrompue.', false],
        ['failed', 'unreadable: bad file', 'Cette archive ne peut pas être lue.', false],
        [
            'failed',
            'damaged: bad sum',
            `Cette archive est abîmée${NBSP}: rien n’a été changé.`,
            false
        ],
        [
            'failed',
            'key: other key',
            `Cette archive est chiffrée avec une autre clé${NBSP}: rien n’a été changé.`,
            false
        ],
        [
            'failed',
            'newer: v9',
            `Cette archive vient d’une version plus récente${NBSP}: rien n’a été changé.`,
            false
        ],
        ['failed', 'disk full', 'disk full', false]
    ])(
        'tells the outcome of a restore that ends %s with %j',
        async (state, error, text, reloads) => {
            await startRestore([
                aReply({ archives: [anArchive()] }, [beforeRestore]),
                aReply({ archives: [anArchive()] }, [restoring]),
                aReply({ archives: [anArchive()] }, [restoreEnded({ state, error })])
            ])
            await vi.advanceTimersByTimeAsync(2000)

            expect(screenText()).toContain(text)
            expect(vi.mocked(reloadSoon)).toHaveBeenCalledTimes(reloads ? 1 : 0)
        }
    )

    it('stops the waiting when the restore is refused', async () => {
        await startRestore([listed, listed], jsonResponse({ code: 'running' }, 409))

        expect(screenText()).toContain('Cette tâche tourne déjà.')
        expect(screenText()).not.toContain(WAITING)
        expect(isShown('Faire une archive maintenant')).toBe(true)
    })
})
