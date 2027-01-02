import { flushPromises } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { FieldDefinition } from '@/api/schema'
import { controlledFetch, jsonResponse } from '@/test/fixtures'
import { type Answer, setupRecords } from '@/test/records'
import {
    type Asked,
    byLabel,
    dialog,
    inputLabelled,
    isShown,
    makeSchema,
    makeTable,
    NBSP,
    pick,
    press,
    pressInMenu,
    screenText,
    setChecked,
    type
} from '@/test/server'

const plain: FieldDefinition[] = [
    { name: 'title', type: 'text' },
    { name: 'n', type: 'integer' }
]
const onePoint: FieldDefinition[] = [
    { name: 'title', type: 'text' },
    { name: 'shape', type: 'geometry', shape: 'point', srid: 2972 }
]
const twoShapes: FieldDefinition[] = [
    { name: 'a', type: 'geometry', srid: 2972 },
    { name: 'b', type: 'geometry', srid: 2972 }
]
const mixedShapes: FieldDefinition[] = [
    { name: 'a', type: 'geometry', srid: 2972 },
    { name: 'b', type: 'geometry', srid: 4326 }
]
const notCsv: [string, FieldDefinition[]][] = [
    ['Parquet', plain],
    ['GeoJSON', onePoint]
]

const WGS84_SENTENCE = 'Certains logiciels attendent un GeoJSON en WGS 84.'
const MIXED =
    'Les géométries de cette table n’ont pas la même projection\u00a0: toutes sont converties dans celle choisie.'
const UNKNOWN = 'Le code EPSG 9999 n’est pas connu du serveur.'
const unknownSrid = () => jsonResponse({ code: 'unknown_srid', params: { srid: '9999' } }, 400)

const schemaOf = (fields: FieldDefinition[]) =>
    makeSchema({ items: makeTable({ records: 2, fields }) })

const answerExport = (head: number, read = jsonResponse({}, head)) =>
    function answer({ method, url }: Asked) {
        if (!url.includes('/export?')) return undefined
        return method === 'HEAD' ? new Response(null, { status: head }) : read
    }

const exportsAsked = (asked: Asked[]) => asked.filter(({ url }) => url.includes('/export?'))

const paramsOf = (asked: Asked[]) => {
    const first = exportsAsked(asked).at(-1)
    if (!first) throw new Error('no export asked')
    return Object.fromEntries(new URL(first.url, 'http://amer').searchParams)
}

const downloads = () => {
    const clicks: { href: string | null; download: string | null }[] = []
    vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(function (
        this: HTMLAnchorElement
    ) {
        clicks.push({ href: this.getAttribute('href'), download: this.getAttribute('download') })
    })
    return clicks
}

const exportDialog = () => {
    const found = dialog()
    if (!found) throw new Error('no export dialog')
    return found
}

const exporting = () => byLabel('Exporter', exportDialog())

const run = async () => {
    exporting().click()
    await flushPromises()
}

const labelStarting = (start: string) => {
    const found = [...exportDialog().querySelectorAll('label')].find((line) =>
        line.textContent.trim().startsWith(start)
    )
    if (!found) throw new Error(`no choice ${start}`)
    return found
}

const choose = async (start: string) => {
    labelStarting(start).querySelector('input')?.click()
    await flushPromises()
}

const fieldInput = (start: string) => {
    const input = labelStarting(start).querySelector('input')
    if (!input) throw new Error(`no field ${start}`)
    return input
}

const untick = async (name: string) => {
    const input = fieldInput(name)
    input.checked = false
    input.dispatchEvent(new Event('change'))
    await flushPromises()
}

const code = (value: string) => type('Code EPSG', value, exportDialog())

describe('the export of a table', () => {
    const open = setupRecords()

    afterEach(() => {
        vi.restoreAllMocks()
    })

    const openTable = async (fields: FieldDefinition[], answer: Answer = answerExport(200)) => {
        const page = await open('/tables/items', answer, schemaOf(fields))
        await pressInMenu('items', 'Exporter')
        return page
    }

    const openRecords = async (
        path: string,
        fields: FieldDefinition[],
        answer: Answer = answerExport(200)
    ) => {
        const page = await open(path, answer, schemaOf(fields))
        await press('Exporter')
        return page
    }

    it('returns keyboard focus to the export button after Escape', async () => {
        await open('/records/items', answerExport(200), schemaOf(plain))
        const trigger = byLabel('Exporter')
        trigger.focus()
        trigger.click()
        await flushPromises()
        expect(exportDialog().contains(document.activeElement)).toBe(true)
        document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
        await flushPromises()
        expect(dialog()).toBeNull()
        expect(document.activeElement).toBe(trigger)
    })

    describe('opening', () => {
        it('is chosen in the menu of the table, which titles it', async () => {
            await openTable(plain)

            expect(dialog()?.textContent).toContain(`Exporter la table «${NBSP}items${NBSP}»`)
        })

        it('is started by the button of the list', async () => {
            await openRecords('/records/items', plain)

            expect(dialog()?.textContent).toContain(`Exporter la table «${NBSP}items${NBSP}»`)
        })
    })

    describe('the format', () => {
        it('is CSV by default, with Parquet, and no GeoJSON without a geometry field', async () => {
            await openTable(plain)

            expect(labelStarting('CSV').querySelector('input')?.checked).toBe(true)
            expect(labelStarting('Parquet').textContent).toContain('Parquet')
            expect(() => labelStarting('GeoJSON')).toThrow()
        })

        it('offers GeoJSON with a geometry field', async () => {
            await openTable(onePoint)

            expect(labelStarting('GeoJSON').textContent).toContain('GeoJSON')
        })
    })

    describe('the geometry', () => {
        it('is asked only for a GeoJSON with several geometry fields', async () => {
            await openTable(twoShapes)
            expect(isShown('Géométrie du GeoJSON')).toBe(false)

            await choose('GeoJSON')
            expect(isShown('Géométrie du GeoJSON')).toBe(true)
        })

        it('is not asked for a GeoJSON with a single geometry field', async () => {
            await openTable(onePoint)
            await choose('GeoJSON')

            expect(isShown('Géométrie du GeoJSON')).toBe(false)
        })

        it('is sent for a GeoJSON only', async () => {
            const { asked } = await openTable(twoShapes)
            await run()

            expect(paramsOf(asked)).toEqual({ as: 'admin', format: 'csv' })
        })

        it('is the first geometry field when none is chosen', async () => {
            const { asked } = await openTable(twoShapes)
            await choose('GeoJSON')
            await run()

            expect(paramsOf(asked)).toEqual({ as: 'admin', format: 'geojson', geometry: 'a' })
        })

        it('is the one chosen', async () => {
            const { asked } = await openTable(twoShapes)
            await choose('GeoJSON')
            await pick('Géométrie du GeoJSON', 'b')
            await run()

            expect(paramsOf(asked)).toEqual({ as: 'admin', format: 'geojson', geometry: 'b' })
        })
    })

    describe('the fields', () => {
        it('shows each field type, including the system fields', async () => {
            await openTable(plain)

            expect(labelStarting('title').textContent).toContain('Texte')
            expect(labelStarting('n').textContent).toContain('Nombre entier')
            expect(labelStarting('Identifiant').textContent).toContain('Texte')
            expect(labelStarting('Créé le').textContent).toContain('Date et heure')
            expect(labelStarting('Modifié le').textContent).toContain('Date et heure')
        })

        it('shows the shape of geometry fields', async () => {
            await openTable(onePoint)

            expect(labelStarting('shape').textContent).toContain('Point')
        })

        it('shows the searchable field list with all fields selected by default', async () => {
            await openTable(plain)

            expect(fieldInput('title')).toHaveProperty('checked', true)
            expect(exportDialog().textContent).toContain('Champs à exporter')
            expect(exportDialog().textContent).toContain('5 sur 5')
            expect(byLabel('Tout désélectionner', exportDialog()).textContent).toContain(
                'Tout désélectionner'
            )
        })

        it('searches fields without changing the selection', async () => {
            const { asked } = await openTable(plain)
            await type('Chercher un champ', 'title', exportDialog())

            expect(fieldInput('title')).toHaveProperty('checked', true)
            expect(() => fieldInput('n')).toThrow()
            expect(exportDialog().textContent).toContain('5 sur 5')

            await type('Chercher un champ', 'no-such-field', exportDialog())
            expect(exportDialog().textContent).toContain(
                'Aucun champ ne correspond à cette recherche.'
            )
            expect(exportDialog().textContent).toContain('5 sur 5')

            await run()
            expect(paramsOf(asked)).toEqual({ as: 'admin', format: 'csv' })
        })

        it('toggles all fields and selects all again after a partial selection', async () => {
            const { asked } = await openTable(plain)
            byLabel('Tout désélectionner', exportDialog()).click()
            await flushPromises()
            expect(exportDialog().textContent).toContain('0 sur 5')
            expect(exporting()).toHaveProperty('disabled', true)
            expect(byLabel('Tout sélectionner', exportDialog())).toBeTruthy()
            byLabel('Tout sélectionner', exportDialog()).click()
            await flushPromises()
            expect(exportDialog().textContent).toContain('5 sur 5')
            expect(byLabel('Tout désélectionner', exportDialog())).toBeTruthy()

            await untick('title')
            expect(exportDialog().textContent).toContain('4 sur 5')
            byLabel('Tout sélectionner', exportDialog()).click()
            await flushPromises()
            expect(exportDialog().textContent).toContain('5 sur 5')

            await run()
            expect(paramsOf(asked)).toEqual({ as: 'admin', format: 'csv' })
        })

        it('sends no fields while all are taken', async () => {
            const { asked } = await openTable(plain)
            await run()

            expect(paramsOf(asked)).toEqual({ as: 'admin', format: 'csv' })
        })

        it('sends the others, in order, when one is left out', async () => {
            const { asked } = await openTable(plain)
            await untick('n')
            await run()

            expect(paramsOf(asked)).toEqual({
                as: 'admin',
                format: 'csv',
                fields: 'id,title,created_at,updated_at'
            })
        })

        it('keeps the drawn geometry of a GeoJSON out of the chooser, and sends it', async () => {
            const { asked } = await openTable(onePoint)
            await choose('GeoJSON')
            expect(() => inputLabelled('shape', exportDialog())).toThrow()
            await untick('title')
            await run()

            expect(paramsOf(asked)).toEqual({
                as: 'admin',
                format: 'geojson',
                fields: 'id,shape,created_at,updated_at'
            })
        })

        it('is disabled when nothing is taken', async () => {
            await openTable(plain)
            for (const name of ['Identifiant (id)', 'title', 'n', 'Créé le', 'Modifié le']) {
                await untick(name)
            }

            expect(exporting()).toHaveProperty('disabled', true)
        })

        it('stays enabled for a GeoJSON, its geometry being taken, and sends it alone', async () => {
            const { asked } = await openTable(onePoint)
            await choose('GeoJSON')
            for (const name of ['Identifiant (id)', 'title', 'Créé le', 'Modifié le']) {
                await untick(name)
            }

            expect(exporting()).toHaveProperty('disabled', false)
            await run()
            expect(paramsOf(asked)).toEqual({ as: 'admin', format: 'geojson', fields: 'shape' })
        })
    })

    describe('the raw', () => {
        it('is sent as raw=true for a CSV made for a program', async () => {
            const { asked } = await openTable(plain)
            await setChecked('Pour un programme', true, exportDialog())
            await run()

            expect(paramsOf(asked)).toEqual({ as: 'admin', format: 'csv', raw: 'true' })
        })

        it.each(notCsv)('is not offered for %s', async (format, fields) => {
            await openTable(fields)
            await choose(format)

            expect(() => inputLabelled('Pour un programme', exportDialog())).toThrow()
        })
    })

    describe('the separator', () => {
        it('is offered for a CSV, comma by default, and nothing is sent for it', async () => {
            const { asked } = await openTable(plain)

            expect(isShown('Séparateur')).toBe(true)
            await run()

            expect(paramsOf(asked)).toEqual({ as: 'admin', format: 'csv' })
        })

        it.each(notCsv)('is not offered for %s', async (format, fields) => {
            await openTable(fields)
            await choose(format)

            expect(isShown('Séparateur')).toBe(false)
        })

        it('sends the semicolon chosen for a CSV', async () => {
            const { asked } = await openTable(plain)
            await pick('Séparateur', 'Point-virgule')
            await run()

            expect(paramsOf(asked)).toEqual({ as: 'admin', format: 'csv', separator: 'semicolon' })
        })

        it('is not sent once the format is another one', async () => {
            const { asked } = await openTable(plain)
            await pick('Séparateur', 'Point-virgule')
            await choose('Parquet')
            await run()

            expect(paramsOf(asked)).toEqual({ as: 'admin', format: 'parquet' })
        })
    })

    describe('the projection', () => {
        it.each([
            ['CSV', 'csv'],
            ['Parquet', 'parquet']
        ])('%s proposes the code of the field and sends none', async (format, sent) => {
            const { asked } = await openTable(onePoint)
            await choose(format)
            expect(byLabel('Code EPSG', exportDialog())).toHaveProperty('value', '2972')
            await run()

            expect(paramsOf(asked)).toEqual({ as: 'admin', format: sent })
        })

        it('sends the code typed for a CSV', async () => {
            const { asked } = await openTable(onePoint)
            await code('2975')
            await run()

            expect(paramsOf(asked)).toEqual({ as: 'admin', format: 'csv', srid: '2975' })
        })

        it('proposes WGS 84 for a GeoJSON and sends none', async () => {
            const { asked } = await openTable(onePoint)
            await choose('GeoJSON')
            expect(byLabel('Code EPSG', exportDialog())).toHaveProperty('value', '4326')
            expect(screenText()).not.toContain(WGS84_SENTENCE)
            await run()

            expect(paramsOf(asked)).toEqual({ as: 'admin', format: 'geojson' })
        })

        it('sends the code typed for a GeoJSON, and says it is not WGS 84', async () => {
            const { asked } = await openTable(onePoint)
            await choose('GeoJSON')
            await code('2975')
            expect(screenText()).toContain(WGS84_SENTENCE)
            await run()

            expect(paramsOf(asked)).toEqual({ as: 'admin', format: 'geojson', srid: '2975' })
        })

        it('keeps the code chosen when the format changes', async () => {
            const { asked } = await openTable(onePoint)
            await code('2975')
            await choose('GeoJSON')
            expect(byLabel('Code EPSG', exportDialog())).toHaveProperty('value', '2975')
            await run()

            expect(paramsOf(asked)).toEqual({ as: 'admin', format: 'geojson', srid: '2975' })
        })

        it.each([
            ['CSV', 'csv'],
            ['Parquet', 'parquet']
        ])(
            'sends the code of the first field for a %s when the fields differ, and says so',
            async (format, sent) => {
                const { asked } = await openTable(mixedShapes)
                expect(screenText()).toContain(MIXED)
                await choose(format)
                await run()

                expect(paramsOf(asked)).toEqual({ as: 'admin', format: sent, srid: '2972' })
            }
        )

        it('sends no code for a GeoJSON when the fields differ', async () => {
            const { asked } = await openTable(mixedShapes)
            await choose('GeoJSON')
            await run()

            expect(paramsOf(asked)).toEqual({ as: 'admin', format: 'geojson', geometry: 'a' })
        })

        it('is disabled with an emptied code', async () => {
            await openTable(onePoint)
            await code('')

            expect(exporting()).toHaveProperty('disabled', true)
        })
    })

    describe('the records', () => {
        it('shows the table count without a sort or filter', async () => {
            await openTable(plain)
            expect(exportDialog().textContent).toContain('2 enregistrements')
        })

        it('shows the matching count independently of the table count', async () => {
            const { asked } = await openRecords(
                '/records/items?filter[title][contains]=abc',
                plain,
                ({ url }) => {
                    if (url.includes('/export?'))
                        return new Response(null, { headers: { 'X-Total-Count': '1' } })
                }
            )
            expect(exportsAsked(asked).map(({ method }) => method)).toEqual(['HEAD'])
            expect(paramsOf(asked)['filter[title][contains]']).toBe('abc')
            expect(labelStarting('Comme la liste').textContent).toContain('(1 enregistrement)')
            expect(labelStarting('Tous').textContent).toContain('(2 enregistrements)')
        })

        it('asks the list with its filter and sort by default', async () => {
            const { asked } = await openRecords(
                '/records/items?sort=-title&filter[title][contains]=abc',
                plain
            )
            await run()

            expect(paramsOf(asked)).toEqual({
                as: 'admin',
                format: 'csv',
                sort: '-title',
                'filter[title][contains]': 'abc'
            })
        })

        it('asks the whole table, with neither filter nor sort, when chosen', async () => {
            const { asked } = await openRecords(
                '/records/items?sort=-title&filter[title][contains]=abc',
                plain
            )
            await choose('Tous')
            await run()

            expect(paramsOf(asked)).toEqual({ as: 'admin', format: 'csv' })
        })

        it.each([
            ['/records/items', false],
            ['/records/items?sort=-title', true],
            ['/records/items?filter[title][contains]=abc', true]
        ])('offers the list for %s: %s', async (path, offered) => {
            await openRecords(path, plain)

            const found = [...exportDialog().querySelectorAll('label')].some((line) =>
                line.textContent.trim().startsWith('Comme la liste')
            )
            expect(found).toBe(offered)
        })

        it.each([
            ['sort=-title', true],
            ['filter[title][contains]=abc', false]
        ])(
            'never substitutes the table count for a missing filtered count, %s',
            async (query, counted) => {
                await openRecords(`/records/items?${query}`, plain)

                expect(
                    labelStarting('Comme la liste').textContent.includes('(2 enregistrements)')
                ).toBe(counted)
                expect(labelStarting('Tous').textContent).toContain('(2 enregistrements)')
            }
        )
    })

    describe('the download', () => {
        it('asks the address first, downloads that address through a link, then closes', async () => {
            const clicks = downloads()
            const { asked } = await openTable(plain)
            await run()

            expect(exportsAsked(asked).map(({ method }) => method)).toEqual(['HEAD'])
            expect(clicks).toEqual([
                { href: '/api/table/items/export?as=admin&format=csv', download: '' }
            ])
            expect(dialog()).toBeNull()
            expect(screenText()).toContain('Export lancé')
        })

        it('is busy while the address is asked, its button disabled', async () => {
            const clicks = downloads()
            await openTable(plain)
            const fetched = controlledFetch()
            await run()

            expect(screenText()).toContain('Préparation…')
            expect(exporting()).toHaveProperty('disabled', true)

            fetched.answer(new Response(null, { status: 200 }))
            await flushPromises()
            expect(clicks).toHaveLength(1)
            expect(dialog()).toBeNull()
        })

        it('is aborted when closed meanwhile, and downloads nothing', async () => {
            const clicks = downloads()
            await openTable(plain)
            const fetched = controlledFetch()
            await run()

            byLabel('Annuler', exportDialog()).click()
            await flushPromises()

            expect(fetched.requests[0]?.signal?.aborted).toBe(true)
            expect(clicks).toEqual([])
        })
    })

    describe('a refusal', () => {
        it.each([
            [
                429,
                'too_many_requests',
                'Trop de demandes en peu de temps\u00a0: réessayez dans un instant.'
            ],
            [503, 'unavailable', 'Le service ne répond pas pour le moment.']
        ])(
            'is refused with %i (%s): nothing downloaded, the dialog stays and tells why',
            async (status, code, text) => {
                const clicks = downloads()
                const { asked } = await openTable(
                    plain,
                    answerExport(status, jsonResponse({ code }, status))
                )
                await run()

                expect(clicks).toEqual([])
                expect(dialog()).not.toBeNull()
                expect(exportDialog().querySelector('[role="alert"]')?.textContent).toContain(text)
                expect(
                    asked.filter(({ method, url }) => method === 'GET' && url.includes('/export?'))
                ).toHaveLength(1)
            }
        )

        it('says an unknown code beside the code field', async () => {
            await openTable(onePoint, answerExport(400, unknownSrid()))
            await code('9999')
            await run()

            expect(screenText()).toContain(UNKNOWN)
        })

        it.each([
            ['the code is typed again', () => code('4326')],
            ['the format is changed', () => choose('Parquet')]
        ])('clears the unknown code when %s', async (_, change) => {
            await openTable(onePoint, answerExport(400, unknownSrid()))
            await code('9999')
            await run()
            expect(screenText()).toContain(UNKNOWN)

            await change()
            expect(screenText()).not.toContain(UNKNOWN)
        })

        it('cancels the read of the reason when the address answers 200 after all', async () => {
            const clicks = downloads()
            await openTable(plain)
            const fetched = controlledFetch()
            await run()

            fetched.answer(new Response(null, { status: 429 }))
            await flushPromises()
            const cancelled = vi.fn()
            fetched.answer(new Response(new ReadableStream({ cancel: cancelled }), { status: 200 }))
            await flushPromises()

            expect(cancelled).toHaveBeenCalledOnce()
            expect(clicks).toHaveLength(1)
        })
    })
})
