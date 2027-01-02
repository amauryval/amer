import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { AmerFile } from '@/api/files'
import type { Job, Run } from '@/api/jobs'
import { GEOJSON_MAX_BYTES, type FileLayers } from '@/api/layers'
import { TABLE_JOB } from '@/api/tableCopy'
import { formatSize } from '@/i18n/formats'
import { jsonResponse } from '@/test/fixtures'
import {
    aLayer,
    bodyOf,
    CHECK_URL,
    COLUMNS_URL,
    elapse,
    geoFile,
    JOBS_URL,
    jobsAnswer,
    LAYERS_URL,
    layersOf,
    listing,
    setupDataFiles,
    TABLE_URL,
    valueOf,
    type DataAnswer
} from '@/test/dataFiles'
import { aJob, aRun, runningJob } from '@/test/jobs'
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

const PATH = '/files/a/table?back=tables'
const RUN = 7
const COPY_REFRESH_MS = 500
const open = setupDataFiles()

const several = layersOf(
    aLayer({ name: 'cities' }),
    aLayer({ name: 'roads', rows: 5, srid: null }),
    aLayer({ name: 'notes', rows: 1, columns: [{ name: 'title', type: 'text' }] })
)
const withCities = makeSchema({ cities: makeTable() })

let jobs: Job[] = []

const running = () =>
    runningJob({ id: RUN, step: 'Lecture des lignes', done: 2, total: 5 }, { name: TABLE_JOB })

const ended = (given: Partial<Run>) =>
    aJob({ name: TABLE_JOB, runs: [aRun({ id: RUN, ...given })] })

interface Served {
    file?: Partial<AmerFile>
    layers?: FileLayers
    failure?: () => Response | undefined
}

const served =
    ({ file: given, layers: found, failure }: Served = {}): DataAnswer =>
    (asked) => {
        if (asked.url.startsWith('/api/files?')) return listing(geoFile(given))
        if (asked.url === LAYERS_URL)
            return failure?.() ?? jsonResponse(found ?? layersOf(aLayer()))
        if (asked.method === 'POST' && asked.url === TABLE_URL) jobs = [running()]
        if (asked.url === JOBS_URL) return jobsAnswer(...jobs)
        return undefined
    }

const openFile = async (
    path = PATH,
    answer = served(),
    schema = makeSchema({ items: makeTable() })
) => {
    const server = await open(path, answer, schema)
    await elapse()
    return server
}

const linkTo = (text: string) => {
    const link = [...document.querySelectorAll('a')].find(({ textContent }) =>
        textContent?.includes(text)
    )
    if (!link) throw new Error(`no link with ${text}`)
    return link
}

const leafOf = (text: string) => {
    const found = [...document.querySelectorAll('*')].find(
        ({ children, textContent }) => children.length === 0 && textContent?.includes(text)
    )
    if (!found) throw new Error(`no text ${text}`)
    return found
}

beforeEach(() => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
    jobs = []
})

describe('a file read by layers', () => {
    describe('the reading', () => {
        it('asks the layers of a file that is not a CSV, never its columns', async () => {
            const server = await openFile()

            expect(server.urls()).toContain(LAYERS_URL)
            expect(server.urls()).not.toContain(COLUMNS_URL)
        })

        it('asks the columns of a CSV, never its layers, and sends no layer', async () => {
            const server = await openFile(PATH, () => undefined)

            expect(server.urls()).toContain(COLUMNS_URL)
            expect(readsOf(server.asked, LAYERS_URL)).toBe(0)
            expect(bodyOf(server.asked, CHECK_URL)).not.toHaveProperty('layer')
        })
    })

    describe('one layer', () => {
        it('opens the form at once, and sends the layer with the check and the creation', async () => {
            const server = await openFile()

            expect(isShown('Créer la table')).toBe(true)
            expect(bodyOf(server.asked, CHECK_URL)).toMatchObject({ layer: 'cities' })

            await press('Créer la table')

            expect(bodyOf(server.asked, TABLE_URL)).toMatchObject({ layer: 'cities' })
        })

        it('proposes the name of the file as the name of its table', async () => {
            await openFile(PATH, served({ file: { name: 'trips.geojson' } }))

            expect(valueOf('Nom de la table')).toBe('trips')
        })

        it('does not ask the EPSG code of a layer that tells one', async () => {
            await openFile()

            expect(isShown('Code EPSG')).toBe(false)
        })

        it('asks the EPSG code of a layer that tells none, and sends the one typed', async () => {
            const server = await openFile(
                PATH,
                served({ layers: layersOf(aLayer({ srid: null })) })
            )

            expect(isShown('Code EPSG')).toBe(true)
            await type('Code EPSG', '3857')
            await elapse(CHECK_DELAY_MS)

            expect(bodyOf(server.asked, CHECK_URL)).toMatchObject({
                layer: 'cities',
                fields: [{ column: 'title' }, { column: 'geom', srid: 3857 }]
            })
        })

        it('says what a KML takes', async () => {
            await openFile(
                PATH,
                served({
                    file: { name: 'cities.kml' },
                    layers: { ...layersOf(aLayer()), format: 'kml' }
                })
            )

            expect(screenText()).toContain(
                'D’un KML, seuls le nom, la description et la géométrie sont repris.'
            )
        })
    })

    describe('several layers', () => {
        it('lists the layers with their rows, geometry and projection, or their absence', async () => {
            await openFile(PATH, served({ layers: several }))

            expect(screenText()).toContain('Choisissez une couche')
            expect(screenText()).toContain('2 lignes')
            expect(screenText()).toContain('5 lignes')
            expect(screenText()).toContain('1 ligne')
            expect(screenText()).toContain('EPSG:4326')
            expect(screenText()).toContain('Avec géométries, sans code EPSG')
            expect(screenText()).toContain('Sans géométrie')
            expect(isShown('Créer la table')).toBe(false)
        })

        it('opens the form of a layer at its address when clicked, and goes back with the browser', async () => {
            const server = await openFile(PATH, served({ layers: several }))

            linkTo('roads').click()
            await elapse()

            expect(server.router.currentRoute.value.fullPath).toBe(`${PATH}&layer=roads`)
            expect(screenText()).toContain(`Couche${NBSP}: roads`)
            expect(isShown('Créer la table')).toBe(true)

            server.router.back()
            await vi.waitFor(() => expect(screenText()).toContain('Choisissez une couche'))
        })

        it('opens a layer address directly, with its form and a link back to the choice', async () => {
            const server = await openFile(`${PATH}&layer=roads`, served({ layers: several }))

            expect(screenText()).toContain(`Couche${NBSP}: roads`)
            expect(isShown('Créer la table')).toBe(true)

            linkTo(`Couche${NBSP}: roads`).click()
            await elapse()

            expect(server.router.currentRoute.value.fullPath).toBe(PATH)
            expect(screenText()).toContain('Choisissez une couche')
        })

        it('takes the name of its layer for the table', async () => {
            await openFile(`${PATH}&layer=roads`, served({ layers: several }))

            expect(valueOf('Nom de la table')).toBe('roads')
        })

        it('warns of an unknown layer above the choice', async () => {
            await openFile(`${PATH}&layer=nope`, served({ layers: several }))

            expect(screenText()).toContain(`Ce fichier n’a pas de couche «${NBSP}nope${NBSP}».`)
            expect(screenText()).toContain('Choisissez une couche')
            expect(isShown('Créer la table')).toBe(false)
            expect(
                leafOf('n’a pas de couche').compareDocumentPosition(
                    leafOf('Choisissez une couche')
                ) & Node.DOCUMENT_POSITION_FOLLOWING
            ).toBeTruthy()
        })

        it('says a file with no layer, and gives the way back to the tables', async () => {
            const server = await openFile(PATH, served({ layers: layersOf() }))

            expect(screenText()).toContain('Aucune couche')
            expect(screenText()).toContain('Ce fichier ne contient aucune couche à copier.')

            await press('Revenir aux tables')

            await vi.waitFor(() => expect(server.router.currentRoute.value.path).toBe('/tables'))
        })
    })

    describe('the failures', () => {
        it.each([
            [
                'a format not read',
                { code: 'unreadable_data', params: { reason: 'format' } },
                422,
                'Ce fichier n’est pas reconnu, ou il renvoie vers d’autres fichiers\u00a0: il ne peut pas être importé.'
            ],
            [
                'a content not read',
                { code: 'unreadable_data', params: { reason: 'content' } },
                422,
                `Ce fichier ne se lit pas${NBSP}: il est abîmé ou incomplet, un de ses nombres est trop grand, ou deux de ses champs ne diffèrent que par les majuscules.`
            ],
            [
                'a reading too long',
                { code: 'too_long', params: {} },
                422,
                'La lecture a pris trop de temps.'
            ],
            [
                'a GeoJSON too large',
                {
                    code: 'invalid',
                    params: { problems: [{ path: 'size', code: 'max', params: {} }] }
                },
                422,
                `Un GeoJSON de plus de ${formatSize(GEOJSON_MAX_BYTES)} ne peut pas être importé${NBSP}: convertissez-le en GeoPackage.`
            ],
            ['a file gone', { code: 'not_found', params: {} }, 404, 'Ce fichier n’existe plus.']
        ])('says %s, with a retry and the way back', async (_, body, status, message) => {
            await openFile(PATH, served({ failure: () => jsonResponse(body, status) }))

            expect(screenText()).toContain(message)
            expect(isShown('Réessayer')).toBe(true)
            expect(isShown('Revenir aux tables')).toBe(true)
        })

        it('reads the layers again when retried, and shows the choice once read', async () => {
            let failing = true
            const server = await openFile(
                PATH,
                served({
                    layers: several,
                    failure: () =>
                        failing
                            ? jsonResponse(
                                  { code: 'unreadable_data', params: { reason: 'content' } },
                                  422
                              )
                            : undefined
                })
            )

            failing = false
            await press('Réessayer')

            expect(readsOf(server.asked, LAYERS_URL)).toBe(2)
            expect(screenText()).toContain('Choisissez une couche')
        })

        it('goes back to the tables from a file that failed', async () => {
            const server = await openFile(
                PATH,
                served({ failure: () => jsonResponse({ code: 'too_long', params: {} }, 422) })
            )

            await press('Revenir aux tables')

            expect(server.router.currentRoute.value.path).toBe('/tables')
        })
    })

    describe('the copy of several layers', () => {
        it('leads from a done copy back to the choice, through another layer', async () => {
            const server = await openFile(`${PATH}&layer=cities`, served({ layers: several }))

            await press('Créer la table')
            jobs = [ended({ state: 'done', done: 3, total: 5 })]
            await elapse(COPY_REFRESH_MS)

            expect(screenText()).toContain('Table créée')

            linkTo('Importer une autre couche').click()
            await elapse()

            expect(server.router.currentRoute.value.fullPath).toBe(PATH)
            expect(screenText()).toContain('Choisissez une couche')
        })

        it('offers no other layer after a copy that failed', async () => {
            await openFile(`${PATH}&layer=cities`, served({ layers: several }))

            await press('Créer la table')
            jobs = [ended({ state: 'failed', error: 'boom' })]
            await elapse(COPY_REFRESH_MS)

            expect(screenText()).toContain(`La copie a échoué${NBSP}: sa table a été retirée.`)
            expect(screenText()).not.toContain('Importer une autre couche')
        })

        it('offers no other layer for a file of one layer', async () => {
            await openFile()

            await press('Créer la table')
            jobs = [ended({ state: 'done', done: 3, total: 5 })]
            await elapse(COPY_REFRESH_MS)

            expect(screenText()).toContain('Table créée')
            expect(screenText()).not.toContain('Importer une autre couche')
        })

        it('gives another layer its own form, and keeps the copy of each layer', async () => {
            await openFile(`${PATH}&layer=cities`, served({ layers: several }), withCities)

            await press('Créer la table')
            jobs = [ended({ state: 'done', done: 3, total: 5 })]
            await elapse(COPY_REFRESH_MS)
            linkTo('Importer une autre couche').click()
            await elapse()
            linkTo('roads').click()
            await elapse()

            expect(isShown('Créer la table')).toBe(true)
            expect(screenText()).not.toContain('Table créée')

            linkTo(`Couche${NBSP}: roads`).click()
            await elapse()
            linkTo('cities').click()
            await elapse()

            expect(screenText()).toContain('Table créée')
        })
    })
})
