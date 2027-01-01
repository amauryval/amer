import type { VueWrapper } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ARCHIVE_JOB, RESTORE_JOB } from '@/api/archives'
import type { Job, Run, RunState, Schedule } from '@/api/jobs'
import { formatNumber } from '@/i18n/formats'
import { MB } from '@/test/archives'
import { jsonResponse } from '@/test/fixtures'
import { aJob, aRun, runningJob } from '@/test/jobs'
import {
    byLabel,
    dialog,
    isShown,
    makeSchema,
    NBSP,
    openPage,
    press,
    readsOf,
    screenText,
    sentOf,
    serveSchema,
    type Asked
} from '@/test/server'

type Reply = Job[] | 'down'

const serveJobs = (replies: Reply[], action = jsonResponse({})) => {
    let reads = 0
    return serveSchema(makeSchema(), ({ method, url }) => {
        if (method !== 'GET') return url.startsWith('/api/jobs/') ? action : undefined
        if (url !== '/api/jobs') return undefined
        const reply = replies[Math.min(reads, replies.length - 1)]
        reads += 1
        return reply === 'down'
            ? jsonResponse({ code: 'unavailable' }, 503)
            : jsonResponse({ jobs: reply })
    })
}

const reads = (asked: Asked[]) => readsOf(asked, '/api/jobs')

const ARCHIVE_STEPS: [string, string][] = [
    ['archive', 'Création de l’archive'],
    ['send', 'Envoi vers le stockage'],
    ['fetch', 'Récupération de l’archive'],
    ['unpack', 'Décompression'],
    ['check', 'Vérification'],
    ['replace', 'Remplacement des données']
]

describe('the jobs page', () => {
    let mounted: VueWrapper | undefined

    beforeEach(() => {
        vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
    })

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
        vi.useRealTimers()
        vi.unstubAllGlobals()
    })

    const openJobs = async (replies: Reply[], action?: Response) => {
        const server = serveJobs(replies, action)
        const { wrapper } = await openPage('/jobs')
        mounted = wrapper
        return { ...server, wrapper }
    }

    it.each<[string, Job[], number]>([
        ['while a job runs', [runningJob()], 2000],
        ['at rest', [aJob()], 2000]
    ])('reads again %s, after the delay of the last answer', async (when, jobs, delay) => {
        const { asked } = await openJobs([jobs])

        expect(reads(asked), when).toBe(1)
        await vi.advanceTimersByTimeAsync(delay - 1)
        expect(reads(asked), when).toBe(1)
        await vi.advanceTimersByTimeAsync(1)
        expect(reads(asked), when).toBe(2)
    })

    it('keeps the list when a read fails after a success, telling the time of the last values', async () => {
        const { asked } = await openJobs([[aJob()], 'down'])
        await vi.advanceTimersByTimeAsync(2000)

        expect(reads(asked)).toBe(2)
        expect(screenText()).toContain('backup')
        expect(screenText()).toMatch(
            new RegExp(
                `Le serveur ne répond plus\\. Dernières valeurs${NBSP}: \\d{2}:\\d{2}:\\d{2}`
            )
        )
    })

    it('shows the failure of a first read, and reads again on request', async () => {
        const { asked } = await openJobs(['down', [aJob()]])

        expect(screenText()).toContain('Le service ne répond pas pour le moment.')
        await press('Réessayer')

        expect(reads(asked)).toBe(2)
        expect(screenText()).toContain('backup')
    })

    it('says that no job is declared, and where one is', async () => {
        await openJobs([[]])

        expect(screenText()).toContain('Aucune tâche')
        expect(screenText()).toContain('Une tâche se déclare dans le code Go du projet.')
    })

    it.each<[Schedule | null, string]>([
        [{ every_seconds: 21600 }, 'Toutes les 6 heures'],
        [{ every_seconds: 7776000 }, 'Tous les 90 jours'],
        [{ every_seconds: 5400 }, 'Toutes les 90 minutes'],
        [{ every_seconds: 3600 }, 'Toutes les heures'],
        [{ every_seconds: 86400 }, 'Tous les jours'],
        [{ every_seconds: 60 }, 'Toutes les minutes'],
        [{ daily: '03:00' }, 'Chaque jour à 03:00, heure du serveur'],
        [{ daily: '03:00', days: 1 }, 'Chaque jour à 03:00, heure du serveur'],
        [{ daily: '03:00', days: 2 }, 'Tous les 2 jours à 03:00, heure du serveur'],
        [null, 'Lancée à la main ou par le projet']
    ])('says the schedule %j', async (schedule, text) => {
        await openJobs([[aJob({ schedule })]])

        expect(screenText()).toContain(text)
    })

    it.each<[string | null, boolean]>([
        ['2026-12-28T03:00:00Z', true],
        [null, false]
    ])('says the next run only when it is known (%s)', async (next, shown) => {
        await openJobs([[aJob({ schedule: { daily: '03:00' }, next_at: next })]])

        expect(screenText().includes(`Prochaine fois${NBSP}: `)).toBe(shown)
    })

    it.each<[RunState | null, string]>([
        ['running', 'En cours'],
        ['done', 'Terminée'],
        ['failed', 'Échouée'],
        ['canceled', 'Arrêtée'],
        ['interrupted', 'Interrompue'],
        [null, 'Jamais lancée.']
    ])('says the state of the latest run: %s', async (state, text) => {
        const job =
            state === 'running' ? runningJob() : aJob({ runs: state ? [aRun({ state })] : [] })
        await openJobs([[job]])

        expect(screenText()).toContain(text)
    })

    it.each<[string, Job, boolean, boolean]>([
        ['at rest', aJob(), true, false],
        ['running', runningJob(), false, true]
    ])('offers to start a job at rest and to stop one running: %s', async (_, job, start, stop) => {
        await openJobs([[job]])

        expect(isShown('Lancer backup')).toBe(start)
        expect(isShown('Arrêter backup')).toBe(stop)
    })

    it('says that a stop is asked, in place of its button', async () => {
        await openJobs([[runningJob({ canceling: true })]])

        expect(screenText()).toContain('Arrêt demandé…')
        expect(isShown('Arrêter backup')).toBe(false)
    })

    it('shows the progress of a run with a total', async () => {
        const { wrapper } = await openJobs([
            [runningJob({ step: 'Export', done: 120, total: 400 })]
        ])
        const bar = byLabel('Avancement de backup')

        expect(bar).toBeInstanceOf(HTMLProgressElement)
        expect((bar as HTMLProgressElement).value).toBe(120)
        expect((bar as HTMLProgressElement).max).toBe(400)
        expect(screenText()).toContain('120 sur 400')
        expect(wrapper.text()).toContain('Export')
    })

    it('shows the count alone for a run without total', async () => {
        await openJobs([[runningJob({ done: 1500, total: 0 })]])

        expect(isShown('Avancement de backup')).toBe(false)
        expect(screenText()).toContain(formatNumber(1500))
    })

    it('sends the start, then reads the list at once', async () => {
        const { asked } = await openJobs([[aJob()], [runningJob()]])
        await press('Lancer backup')

        expect(sentOf(asked)).toEqual(['POST /api/jobs/backup/start'])
        expect(reads(asked)).toBe(2)
        expect(isShown('Arrêter backup')).toBe(true)
    })

    it('shows a run started elsewhere while the page is at rest, without any action', async () => {
        const { asked } = await openJobs([[aJob()], [runningJob({ started_by: 'project' })]])

        expect(isShown('Arrêter backup')).toBe(false)
        await vi.advanceTimersByTimeAsync(2000)

        expect(reads(asked)).toBe(2)
        expect(isShown('Arrêter backup')).toBe(true)
    })

    it.each<[string, string, string[]]>([
        ['cancelled', 'Annuler', []],
        ['confirmed', 'Confirmer', ['POST /api/jobs/backup/cancel']]
    ])('asks before a stop, and when %s', async (_, answer, requests) => {
        const { asked } = await openJobs([[runningJob()], [aJob()]])
        await press('Arrêter backup')

        expect(dialog()?.textContent).toContain(`Arrêter la tâche «${NBSP}backup${NBSP}»${NBSP}?`)
        await press(answer)

        expect(sentOf(asked)).toEqual(requests)
        expect(reads(asked)).toBe(requests.length ? 2 : 1)
    })

    it('tells a refused start on the card, and reads the list at once', async () => {
        const { asked } = await openJobs(
            [[aJob()], [aJob()]],
            jsonResponse({ code: 'running' }, 409)
        )
        await press('Lancer backup')

        expect(screenText()).toContain('Cette tâche tourne déjà.')
        expect(reads(asked)).toBe(2)
    })

    it('tells a refused stop on the card, and reads the list at once', async () => {
        const { asked } = await openJobs(
            [[runningJob()], [aJob()]],
            jsonResponse({ code: 'not_running' }, 409)
        )
        await press('Arrêter backup')
        await press('Confirmer')

        expect(screenText()).toContain('Cette tâche ne tourne pas.')
        expect(reads(asked)).toBe(2)
    })

    it.each<[Run['started_by'], string]>([
        ['schedule', 'à son heure'],
        ['administrator', 'par l’administrateur'],
        ['project', 'par le projet']
    ])('says who started a past run: %s', async (startedBy, text) => {
        await openJobs([[aJob({ runs: [aRun({ started_by: startedBy })] })]])

        expect(screenText()).toContain(text)
    })

    it('lists the past runs with their duration and state', async () => {
        await openJobs([[aJob({ runs: [aRun()] })]])

        expect(screenText()).toContain('Dernières exécutions')
        expect(screenText()).toContain(`3${NBSP}min 12${NBSP}s`)
        expect(screenText()).toContain('Terminée')
    })

    it.each<RunState>(['done', 'failed'])(
        'shows the final step and result of a %s run',
        async (state) => {
            await openJobs([
                [
                    aJob({
                        runs: [
                            aRun({
                                state,
                                step: 'Export',
                                done: 12,
                                total: 15,
                                summary: '12 fiches exportées.'
                            })
                        ]
                    })
                ]
            ])

            expect(screenText()).toContain(`Dernière étape${NBSP}: Export`)
            expect(screenText()).toContain('12 fiches exportées.')
            expect(screenText()).toContain('Progression finale')
        }
    )

    it('shows the error of a past run in a block of its own', async () => {
        const { wrapper } = await openJobs([
            [aJob({ runs: [aRun({ state: 'failed', error: 'disk full' })] })]
        ])

        expect(wrapper.find('pre').text()).toBe('disk full')
    })

    it('names the archive works in words, links them to the archives, and offers no start', async () => {
        await openJobs([[aJob({ name: ARCHIVE_JOB }), aJob({ name: RESTORE_JOB, runs: [aRun()] })]])

        expect(screenText()).toContain('Archivage')
        expect(screenText()).toContain('Restauration d’une archive')
        expect(byLabel('Ouvrir les archives').getAttribute('href')).toBe('/archives')
        expect(isShown(`Lancer ${ARCHIVE_JOB}`)).toBe(false)
        expect(isShown(`Lancer ${RESTORE_JOB}`)).toBe(false)
    })

    it('shows the progress of an archive work in bytes', async () => {
        await openJobs([
            [runningJob({ step: 'Copie', done: 12 * MB, total: 40 * MB }, { name: ARCHIVE_JOB })]
        ])
        const bar = byLabel('Avancement de Archivage')

        expect((bar as HTMLProgressElement).value).toBe(12 * MB)
        expect((bar as HTMLProgressElement).max).toBe(40 * MB)
        expect(screenText()).toContain(`12${NBSP}Mo sur 40${NBSP}Mo`)
    })

    it.each(ARCHIVE_STEPS)(
        'names the step %s of an archive work, while it runs',
        async (step, text) => {
            await openJobs([[runningJob({ step }, { name: ARCHIVE_JOB })]])

            expect(screenText()).toContain(text)
        }
    )

    it.each(ARCHIVE_STEPS)(
        'names the step %s of an archive work, once it ended',
        async (step, text) => {
            await openJobs([[aJob({ name: ARCHIVE_JOB, runs: [aRun({ state: 'failed', step })] })]])

            expect(screenText()).toContain(`Dernière étape${NBSP}: ${text}`)
        }
    )

    it('names the steps of a restore in words too', async () => {
        await openJobs([[runningJob({ step: 'fetch' }, { name: RESTORE_JOB })]])

        expect(screenText()).toContain('Récupération de l’archive')
    })

    it('keeps an unknown step of an archive work as it is', async () => {
        await openJobs([[runningJob({ step: 'Copie' }, { name: ARCHIVE_JOB })]])

        expect(screenText()).toContain('Copie')
    })

    it.each<[string, Job]>([
        ['while it runs', runningJob({ step: 'archive' })],
        ['once it ended', aJob({ runs: [aRun({ state: 'failed', step: 'archive' })] })]
    ])(
        'keeps the step of a project job as it is, even one named as an archive step: %s',
        async (_, job) => {
            await openJobs([[job]])

            expect(screenText()).toContain('archive')
            expect(screenText()).not.toContain('Création de l’archive')
        }
    )

    it.each<[Run[], boolean]>([
        [[], false],
        [[aRun()], true]
    ])('shows the restore only once one was asked, with %j runs', async (runs, shown) => {
        await openJobs([[aJob({ name: RESTORE_JOB, runs })]])

        expect(screenText().includes('Restauration d’une archive')).toBe(shown)
    })
})
