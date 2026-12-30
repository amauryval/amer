import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { Job, Run } from '@/api/jobs'
import { TABLE_JOB } from '@/api/tableCopy'
import {
    CANCEL_URL,
    elapse,
    JOBS_URL,
    jobsAnswer,
    sentTo,
    setupDataFiles,
    TABLE_URL,
    valueOf,
    type DataAnswer
} from '@/test/dataFiles'
import { aJob, aRun, runningJob } from '@/test/jobs'
import { addressOf } from '@/test/records'
import {
    isShown,
    makeSchema,
    makeTable,
    NBSP,
    press,
    readsOf,
    screenText,
    type
} from '@/test/server'
import { CHECK_DELAY_MS } from '@/views/table-copy/useCopyCheck'

const PATH = '/files/a/table'
const RUN = 7
const COPY_REFRESH_MS = 500
const open = setupDataFiles()

let jobs: Job[] = []

const jobsOf: DataAnswer = ({ url }) => (url === JOBS_URL ? jobsAnswer(...jobs) : undefined)

const running = (given: Partial<Run> = {}) =>
    runningJob(
        { id: RUN, step: 'Lecture des lignes', done: 2, total: 5, ...given },
        { name: TABLE_JOB }
    )

const ended = (given: Partial<Run>) =>
    aJob({ name: TABLE_JOB, runs: [aRun({ id: RUN, ...given })] })

const starting: DataAnswer = (asked) => {
    if (asked.url === TABLE_URL) jobs = [running()]
    return jobsOf(asked)
}

const startCopy = async () => {
    const server = await open(PATH, starting)
    await elapse()
    await press('Créer la table')
    return server
}

beforeEach(() => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
    jobs = []
})

describe('the copy under way', () => {
    it('shows the copy it asked, its table and its progress', async () => {
        await startCopy()

        expect(screenText()).toContain('Copie en cours')
        expect(screenText()).toContain(`Table${NBSP}:`)
        expect(screenText()).toContain('cities')
        expect(screenText()).toContain('2 sur 5')
        expect(screenText()).toContain('Lecture des lignes')
    })

    it('stops the copy only once the stop is confirmed', async () => {
        jobs = [running()]
        const server = await open(PATH, jobsOf)
        await elapse()

        await press('Arrêter Copie d’un fichier en table')
        await press('Annuler')
        expect(sentTo(server.asked, CANCEL_URL)).toHaveLength(0)

        await press('Arrêter Copie d’un fichier en table')
        await press('Confirmer')
        expect(sentTo(server.asked, CANCEL_URL)).toHaveLength(1)
    })

    it('says the copy is being stopped', async () => {
        jobs = [running({ canceling: true })]
        await open(PATH, jobsOf)
        await elapse()

        expect(screenText()).toContain('Arrêt demandé…')
    })

    it('shows the same run when the page is left and asked again', async () => {
        await startCopy()

        await open(PATH, jobsOf)
        await elapse()

        expect(screenText()).toContain('Copie en cours')
        expect(screenText()).toContain('cities')
    })

    it('shows a copy asked elsewhere, and the form back once it ends', async () => {
        jobs = [running()]
        await open(PATH, jobsOf)
        await elapse()

        expect(screenText()).toContain(
            'Une copie est en cours. Une seule peut avoir lieu à la fois.'
        )

        jobs = []
        await elapse(COPY_REFRESH_MS)

        expect(isShown('Créer la table')).toBe(true)
    })

    it('says the table made, its records and the rows left out, and opens the table', async () => {
        const server = await startCopy()

        jobs = [ended({ state: 'done', done: 3, total: 5 })]
        await elapse(COPY_REFRESH_MS)

        expect(screenText()).toContain('Table créée')
        expect(screenText()).toContain('3 enregistrements créés.')
        expect(screenText()).toContain('2 lignes écartées.')

        await press('Ouvrir la table')

        expect(addressOf(server.router)).toBe('/records/cities')
    })

    it.each([
        ['failed', `La copie a échoué${NBSP}: sa table a été retirée.`],
        ['canceled', `La copie a été arrêtée${NBSP}: sa table a été retirée.`],
        ['interrupted', `La copie a été interrompue${NBSP}: sa table est retirée.`]
    ] as const)(
        'says a copy %s removed its table, and gives what it said',
        async (state, message) => {
            await startCopy()

            jobs = [ended({ state, error: 'boom' })]
            await elapse(COPY_REFRESH_MS)

            expect(screenText()).toContain(message)
            expect(screenText()).toContain('boom')
        }
    )

    it('gives the way back to the form, with the draft kept', async () => {
        await open(PATH, starting)
        await elapse()
        await type('Nom de la table', 'nouveau')
        await elapse(CHECK_DELAY_MS)
        await press('Créer la table')

        jobs = [ended({ state: 'failed' })]
        await elapse(COPY_REFRESH_MS)
        await press('Revenir aux réglages')
        await elapse()

        expect(valueOf('Nom de la table')).toBe('nouveau')
    })

    it('reads the progress of the copy again every 500 ms', async () => {
        jobs = [running()]
        const server = await open(PATH, jobsOf)
        await elapse()
        const reads = readsOf(server.asked, JOBS_URL)

        await elapse(COPY_REFRESH_MS - 1)
        expect(readsOf(server.asked, JOBS_URL)).toBe(reads)
        await elapse(1)
        expect(readsOf(server.asked, JOBS_URL)).toBe(reads + 1)
    })
})

describe('a copy come back to', () => {
    const withCities = makeSchema({ cities: makeTable() })

    it('asks the file anew when the table of its copy was deleted since', async () => {
        await startCopy()
        jobs = [ended({ state: 'done', done: 3, total: 5 })]
        const server = await open(PATH, jobsOf)
        await elapse()

        expect(isShown('Créer la table')).toBe(true)
        expect(valueOf('Nom de la table')).toBe('cities')
        expect(screenText()).not.toContain('Table créée')

        await press('Créer la table')

        expect(sentTo(server.asked, TABLE_URL)).toHaveLength(1)
    })

    it('says the table made when the table of its copy is still there', async () => {
        await startCopy()
        jobs = [ended({ state: 'done', done: 3, total: 5 })]
        await open(PATH, jobsOf, withCities)
        await elapse()

        expect(screenText()).toContain('Table créée')
        expect(screenText()).toContain('3 enregistrements créés.')
    })

    it.each([
        ['failed', `La copie a échoué${NBSP}: sa table a été retirée.`],
        ['canceled', `La copie a été arrêtée${NBSP}: sa table a été retirée.`]
    ] as const)(
        'still says a copy %s, its table removed, when it is come back to',
        async (state, message) => {
            await startCopy()
            jobs = [ended({ state, error: 'boom' })]
            await open(PATH, jobsOf)
            await elapse()

            expect(screenText()).toContain(message)
            expect(screenText()).toContain('boom')
        }
    )

    it('follows a copy still running, then says the table made and keeps it', async () => {
        await startCopy()
        await open(PATH, jobsOf, withCities)
        await elapse()

        expect(screenText()).toContain('Copie en cours')

        jobs = [ended({ state: 'done', done: 3, total: 5 })]
        await elapse(COPY_REFRESH_MS)

        expect(screenText()).toContain('Table créée')

        await elapse(COPY_REFRESH_MS)

        expect(screenText()).toContain('Table créée')
    })
})
