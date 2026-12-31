import type { VueWrapper } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { ARCHIVE_JOB, RESTORE_JOB } from '@/api/archives'
import { aList, anArchive } from '@/test/archives'
import { jsonResponse, leafTexts, makeStatus, setupParisClock } from '@/test/fixtures'
import { aJob, aRun } from '@/test/jobs'
import { aMigration, aMigrationList } from '@/test/migrations'
import { makeSchema, makeTable, openPage, readsOf, serveSchema } from '@/test/server'

type Reply = object | 'down' | 'failed' | 'pending'

const answer = (reply: Reply) => {
    if (reply === 'pending') return new Promise<Response>(() => undefined)
    if (reply === 'down') return jsonResponse({ code: 'unavailable' }, 503)
    if (reply === 'failed') return jsonResponse({ code: 'internal' }, 500)
    return jsonResponse(reply)
}

const HEALTHY = aList({ archives: [anArchive({ on_storage: true })] })

// The four reads of the page; a test changes an answer in `answers` to make the next read differ.
const serveState = (replies: Record<string, Reply> = {}) => {
    const answers: Record<string, Reply> = {
        '/api/status': makeStatus(),
        '/api/jobs': { jobs: [] },
        '/api/archives': HEALTHY,
        '/api/schema': makeSchema(),
        '/api/migrations': aMigrationList({ given: false }),
        ...replies
    }
    const served = serveSchema(makeSchema(), ({ method, url }) =>
        method === 'GET' && url in answers ? answer(answers[url]) : undefined
    )
    return { ...served, answers }
}

const verdictOf = (wrapper: VueWrapper) => wrapper.get('[role="status"]').text()
const RED = '[--color-beacon:var(--color-error)]'
const ORANGE = '[--color-beacon:var(--color-warning)]'
const beaconHas = (wrapper: VueWrapper, tone: string) =>
    wrapper.get('.beacon-sweep').element.parentElement?.classList.contains(tone)
const linkOf = (wrapper: VueWrapper, start: string) =>
    wrapper.findAll('a').find((link) => link.text().startsWith(start))

describe('StateView', () => {
    setupParisClock()

    let mounted: VueWrapper | undefined

    const openState = async (replies: Record<string, Reply> = {}) => {
        const server = serveState(replies)
        const { wrapper } = await openPage('/')
        mounted = wrapper
        return { ...server, wrapper }
    }

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
    })

    it('shows the age of the newest remote archive and mentions the newer local archive', async () => {
        const { wrapper } = await openState({
            '/api/archives': aList({
                archives: [
                    anArchive({ name: 'local' }),
                    anArchive({ made_at: '2026-12-25T03:00:00Z', on_storage: true })
                ]
            })
        })
        expect(linkOf(wrapper, 'Dernière copie distante')?.text()).toContain('il y a 2 jours')
        expect(wrapper.text()).toContain('La dernière archive n’est pas encore sur le stockage.')
    })

    it('does not present a remote recovery point when storage cannot be read', async () => {
        const { wrapper } = await openState({
            '/api/archives': aList({ ...HEALTHY, storage_error: true })
        })
        expect(linkOf(wrapper, 'Dernière copie distante')).toBeUndefined()
    })

    it('shows the loading message until the first read answers', async () => {
        const { wrapper } = await openState({ '/api/status': 'pending' })

        expect(leafTexts(wrapper)).toContain('Chargement…')
    })

    it('shows the message of the code of a first failure, and reads again on retry', async () => {
        const { asked, wrapper } = await openState({ '/api/status': 'failed' })

        expect(wrapper.get('[role="alert"]').text()).toContain('Le serveur a rencontré une erreur.')
        await wrapper.get('[aria-label="Réessayer"]').trigger('click')
        expect(readsOf(asked, '/api/status')).toBe(2)
    })

    it('keeps the last values when a refresh fails, and says when they date from', async () => {
        const { answers, wrapper } = await openState()
        expect(leafTexts(wrapper)).not.toContain('Chargement…')

        answers['/api/status'] = 'down'
        await vi.advanceTimersByTimeAsync(5000)

        expect(wrapper.get('[role="alert"]').text()).toContain(
            'Le serveur ne répond plus. Dernières valeurs\u00a0: 14:32:05'
        )
        expect(wrapper.text()).toContain('abc1234')

        answers['/api/status'] = makeStatus()
        await vi.advanceTimersByTimeAsync(5000)
        expect(wrapper.find('[role="alert"]').exists()).toBe(false)
    })

    it('says the server does not answer first, without a link, and keeps the last values', async () => {
        const { answers, wrapper } = await openState()

        answers['/api/status'] = 'down'
        await vi.advanceTimersByTimeAsync(5000)

        expect(verdictOf(wrapper)).toBe('Un point demande votre attention.')
        expect(wrapper.findAll('li')[0]?.text()).toBe('Le serveur ne répond plus.')
        expect(wrapper.findAll('li')[0]?.find('a').exists()).toBe(false)
        expect(wrapper.text()).toContain('abc1234')
    })

    it('lights the beacon yellow when all is well', async () => {
        const { wrapper } = await openState()

        expect(wrapper.find('.beacon-sweep').exists()).toBe(true)
        expect(beaconHas(wrapper, RED)).toBe(false)
        expect(beaconHas(wrapper, ORANGE)).toBe(false)
    })

    it('lights the beacon orange when a point asks for attention', async () => {
        const { wrapper } = await openState({
            '/api/jobs': { jobs: [aJob({ name: 'backup', runs: [aRun({ state: 'failed' })] })] }
        })

        expect(wrapper.find('.beacon-sweep').exists()).toBe(true)
        expect(beaconHas(wrapper, ORANGE)).toBe(true)
        expect(beaconHas(wrapper, RED)).toBe(false)
    })

    it('lights the beacon orange when the watch is not fully read', async () => {
        const { answers, wrapper } = await openState()

        answers['/api/jobs'] = 'down'
        await vi.advanceTimersByTimeAsync(15000)

        expect(wrapper.find('.beacon-sweep').exists()).toBe(true)
        expect(beaconHas(wrapper, ORANGE)).toBe(true)
        expect(beaconHas(wrapper, RED)).toBe(false)
    })

    it('lights the beacon red, and not orange, when the server stops answering', async () => {
        const { answers, wrapper } = await openState()

        answers['/api/status'] = 'down'
        await vi.advanceTimersByTimeAsync(5000)

        expect(wrapper.find('.beacon-sweep').exists()).toBe(true)
        expect(beaconHas(wrapper, RED)).toBe(true)
        expect(beaconHas(wrapper, ORANGE)).toBe(false)
        expect(verdictOf(wrapper)).toBe('Un point demande votre attention.')
        expect(wrapper.findAll('li')[0]?.text()).toBe('Le serveur ne répond plus.')
    })

    it('does not light the beacon before the watch is first read', async () => {
        const { wrapper } = await openState({ '/api/jobs': 'pending' })

        expect(wrapper.find('.beacon-sweep').exists()).toBe(false)
    })

    it('lights the beacon yellow again when the server answers after an outage', async () => {
        const { answers, wrapper } = await openState()

        answers['/api/status'] = 'down'
        await vi.advanceTimersByTimeAsync(5000)
        answers['/api/status'] = makeStatus()
        await vi.advanceTimersByTimeAsync(5000)

        expect(wrapper.find('.beacon-sweep').exists()).toBe(true)
        expect(beaconHas(wrapper, RED)).toBe(false)
        expect(beaconHas(wrapper, ORANGE)).toBe(false)
    })

    it('shows the realtime block with the open connections', async () => {
        const { wrapper } = await openState({
            '/api/status': { ...makeStatus(), realtime: { connections: 3 } }
        })

        expect(wrapper.text()).toContain('Temps réel')
        expect(leafTexts(wrapper)).toEqual(expect.arrayContaining(['Connexions ouvertes', '3']))

        const diagnostics = wrapper.get('#diagnostics-title').element.parentElement
        const realtime = wrapper.get('#realtime-title').element.parentElement
        expect(diagnostics?.parentElement).toBe(realtime?.parentElement)
        expect(diagnostics?.nextElementSibling).toBe(realtime)
    })

    it('shows the schema version and file size limit from status', async () => {
        const { wrapper } = await openState({
            '/api/status': { ...makeStatus(), files: { max_bytes: 1048576 } }
        })

        expect(leafTexts(wrapper)).toEqual(
            expect.arrayContaining([
                'Version du schéma',
                '1',
                'Taille maximale d’un fichier',
                '1\u00a0Mo'
            ])
        )
    })

    it('has no realtime block without realtime figures', async () => {
        const { wrapper } = await openState()

        expect(wrapper.text()).not.toContain('Temps réel')
    })

    it('says the watch is being checked until its first read answers', async () => {
        const { wrapper } = await openState({ '/api/jobs': 'pending' })

        expect(verdictOf(wrapper)).toBe('Vérification en cours…')
    })

    it('says all is well when nothing needs attention', async () => {
        const { wrapper } = await openState()

        expect(verdictOf(wrapper)).toBe('Tout va bien.')
        expect(wrapper.text()).toContain('Tâches et archives vérifiées à 14:32:05')
    })

    it('never says all is well when the watch cannot be read', async () => {
        const { wrapper } = await openState({ '/api/jobs': 'down' })

        expect(verdictOf(wrapper)).toBe(
            'La veille est incomplète\u00a0: les tâches, les archives ou les tables n’ont pas pu être lues.'
        )
    })

    it('says one point needs attention, and links a failed job to the jobs', async () => {
        const { wrapper } = await openState({
            '/api/jobs': { jobs: [aJob({ name: 'backup', runs: [aRun({ state: 'failed' })] })] }
        })

        expect(verdictOf(wrapper)).toBe('Un point demande votre attention.')
        expect(linkOf(wrapper, 'La tâche «\u00a0backup')?.attributes('href')).toBe('/jobs')
    })

    it('counts the points that need attention', async () => {
        const jobs = [
            aJob({ name: 'backup', runs: [aRun({ state: 'failed' })] }),
            aJob({ name: 'sync', runs: [aRun({ state: 'failed' })] })
        ]
        const { wrapper } = await openState({ '/api/jobs': { jobs } })

        expect(verdictOf(wrapper)).toBe('2 points demandent votre attention.')
    })

    it('links a failed restore to the archives', async () => {
        const { wrapper } = await openState({
            '/api/jobs': { jobs: [aJob({ name: RESTORE_JOB, runs: [aRun({ state: 'failed' })] })] }
        })

        expect(linkOf(wrapper, 'La tâche «\u00a0Restauration')?.attributes('href')).toBe(
            '/archives'
        )
    })

    it('leaves a failed archive job to the archive risks, which link to the archives', async () => {
        const { wrapper } = await openState({
            '/api/jobs': { jobs: [aJob({ name: ARCHIVE_JOB, runs: [aRun({ state: 'failed' })] })] }
        })

        expect(verdictOf(wrapper)).toBe('Un point demande votre attention.')
        expect(wrapper.text()).not.toContain('La tâche')
        expect(linkOf(wrapper, 'La dernière archive a échoué')?.attributes('href')).toBe(
            '/archives'
        )
    })

    it('links an archive risk to the archives', async () => {
        const { wrapper } = await openState({ '/api/archives': aList() })

        expect(linkOf(wrapper, 'Aucune archive n’a encore été faite.')?.attributes('href')).toBe(
            '/archives'
        )
    })

    it('says how many tables are served, and how many the public reads', async () => {
        const { wrapper } = await openState({
            '/api/schema': makeSchema({
                items: makeTable({ api: true, public: { fields: ['title'], where: {} } }),
                other: makeTable({ api: true }),
                hidden: makeTable()
            })
        })

        expect(wrapper.text()).toContain('2 tables servies sur 3')
        expect(wrapper.text()).toContain('Le public en lit 1.')
    })

    it('says when the public reads no table', async () => {
        const { wrapper } = await openState({
            '/api/schema': makeSchema({ items: makeTable({ api: true }) })
        })

        expect(wrapper.text()).toContain('1 table servie sur 1')
        expect(wrapper.text()).toContain('Le public n’en lit aucune.')
    })

    it('says there is no table yet', async () => {
        const { wrapper } = await openState()

        expect(wrapper.text()).toContain('Aucune table pour le moment.')
    })

    it.each<[number, string]>([
        [1, '1 migration faite ici manque à l’application.'],
        [2, '2 migrations faites ici manquent à l’application.']
    ])(
        'says the migrations made here are missing, %s of them, and links to them',
        async (count, text) => {
            const { wrapper } = await openState({
                '/api/migrations': aMigrationList({
                    applied: Array.from({ length: count }, () =>
                        aMigration({ origin: 'admin', missing: true })
                    )
                })
            })

            expect(verdictOf(wrapper)).toBe('Un point demande votre attention.')
            expect(linkOf(wrapper, text)?.attributes('href')).toBe('/migrations')
        }
    )

    it('says nothing of the migrations missing when they are not given', async () => {
        const { wrapper } = await openState({
            '/api/migrations': aMigrationList({
                given: false,
                applied: [aMigration({ origin: 'admin', missing: true })]
            })
        })

        expect(wrapper.text()).not.toContain('manque à l’application')
    })

    it('says nothing of the migrations missing when they cannot be read', async () => {
        const { wrapper } = await openState({ '/api/migrations': 'down' })

        expect(wrapper.text()).not.toContain('manque à l’application')
    })
})
