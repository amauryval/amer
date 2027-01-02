import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { FileColumn } from '@/api/dataFiles'
import type { FieldType } from '@/api/schema'
import type { CopyReport } from '@/api/tableCopy'
import { jsonResponse } from '@/test/fixtures'
import {
    bodyOf,
    CHECK_URL,
    COLUMNS_URL,
    elapse,
    invalidAnswer,
    report,
    sentTo,
    setupDataFiles,
    table,
    TABLE_URL,
    valueOf,
    type DataAnswer
} from '@/test/dataFiles'
import {
    byLabel,
    inputLabelled,
    isShown,
    makeSchema,
    makeTable,
    NBSP,
    press,
    readsOf,
    screenText,
    setChecked,
    type Asked,
    type
} from '@/test/server'
import { CHECK_DELAY_MS } from '@/views/table-copy/useCopyCheck'

const PATH = '/files/a/table'
const IMPORTED = `${PATH}?back=tables`
const open = setupDataFiles()

const column = (name: string, kind: FieldType = 'text', srid?: number | null): FileColumn => ({
    name,
    type: kind,
    found: kind,
    ...(srid !== undefined && { srid })
})

interface Served {
    columns?: FileColumn[]
    figures?: Partial<CopyReport>
    check?: () => Response | Promise<Response>
    copy?: () => Response | Promise<Response>
}

const served =
    ({ columns, figures = {}, check, copy }: Served = {}): DataAnswer =>
    (asked) => {
        if (asked.url === COLUMNS_URL && columns) return jsonResponse(table({ columns }))
        if (asked.url === CHECK_URL) return check?.() ?? jsonResponse(report(figures))
        if (asked.url === TABLE_URL) return copy?.()
        return undefined
    }

const openCopy = async (answer = served(), path = PATH) => {
    const server = await open(path, answer, makeSchema({ items: makeTable() }))
    await elapse()
    return server
}

const lineOf = (name: string) => {
    const line = [...document.querySelectorAll('li')].find((item) =>
        item.querySelector(`[aria-label="Copier la colonne ${name}"]`)
    )
    if (!line) throw new Error(`no line of ${name}`)
    return line
}

const optionsOf = (label: string, within: ParentNode) =>
    [...(byLabel(label, within) as HTMLSelectElement).options].map(({ value }) => value)

const checksOf = (asked: Asked[]) => sentTo(asked, CHECK_URL).length

describe('the copy form', () => {
    beforeEach(() => vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] }))

    describe('the proposals', () => {
        it('proposes the table named after the file, and the names of the columns', async () => {
            await openCopy(served({ columns: [column('Nom Été (2)'), column('2020')] }))

            expect(valueOf('Nom de la table')).toBe('cities')
            expect(valueOf('Nom du champ', lineOf('Nom Été (2)'))).toBe('nom_ete_2')
            expect(valueOf('Nom du champ', lineOf('2020'))).toBe('champ_2020')
        })

        it('numbers the names of the reserved columns and of the duplicates', async () => {
            await openCopy(served({ columns: [column('id'), column('a'), column('A')] }))

            expect(valueOf('Nom du champ', lineOf('id'))).toBe('id_2')
            expect(valueOf('Nom du champ', lineOf('A'))).toBe('a_2')
        })
    })

    describe('the columns', () => {
        it('keeps every column, of its type or of text', async () => {
            await openCopy()

            expect(optionsOf('Type', lineOf('n'))).toEqual(['integer', 'text'])
            expect(optionsOf('Type', lineOf('title'))).toEqual(['text'])
        })

        it('offers no unique on a geometry', async () => {
            await openCopy(served({ columns: [column('geom', 'geometry')] }))

            expect(lineOf('geom').textContent).not.toContain('Unique')
        })

        it('leaves out of the fields a column unticked', async () => {
            const server = await openCopy()

            await press('Copier la colonne n')
            await elapse(CHECK_DELAY_MS)

            expect(bodyOf(server.asked, CHECK_URL)).toMatchObject({
                fields: [{ column: 'title' }]
            })
        })
    })

    describe('the geometries', () => {
        it('takes the most frequent shape of the file, unless one is chosen', async () => {
            await openCopy(
                served({
                    columns: [column('geom', 'geometry')],
                    figures: { shapes: { geom: { point: 1, polygon: 3 } } }
                })
            )
            expect(valueOf('Forme', lineOf('geom'))).toBe('polygon')

            await type('Forme', 'point', lineOf('geom'))
            await type('Nom de la table', 'autre')
            await elapse(CHECK_DELAY_MS)

            expect(valueOf('Forme', lineOf('geom'))).toBe('point')
        })

        it('sends no projection when the file tells one', async () => {
            const server = await openCopy(served({ columns: [column('geom', 'geometry', 4326)] }))

            expect(isShown('Code EPSG')).toBe(false)
            expect(bodyOf(server.asked, CHECK_URL)).toMatchObject({
                fields: [{ column: 'geom' }]
            })
            expect(bodyOf(server.asked, CHECK_URL)).not.toHaveProperty('fields.0.srid')
        })

        it('sends the projection typed when the file tells none', async () => {
            const server = await openCopy(served({ columns: [column('geom', 'geometry', null)] }))

            await type('Code EPSG', '3857', lineOf('geom'))
            await elapse(CHECK_DELAY_MS)

            expect(bodyOf(server.asked, CHECK_URL)).toMatchObject({
                fields: [{ column: 'geom', srid: 3857 }]
            })
        })
    })

    describe('the check', () => {
        it('asks the check at once, then 500 ms after a change', async () => {
            const server = await openCopy()
            expect(checksOf(server.asked)).toBe(1)

            await type('Nom de la table', 'autre')
            await elapse(CHECK_DELAY_MS - 1)
            expect(checksOf(server.asked)).toBe(1)

            await elapse(1)
            expect(checksOf(server.asked)).toBe(2)
        })

        it.each([
            ['the name of the table', () => type('Nom de la table', 'autre'), { name: 'autre' }],
            [
                'the name of a field',
                () => type('Nom du champ', 'titre', lineOf('title')),
                { fields: [{ column: 'title', name: 'titre' }, { column: 'n' }] }
            ],
            [
                'a column left out',
                () => press('Copier la colonne n'),
                { fields: [{ column: 'title' }] }
            ],
            [
                'the type of a column',
                () => type('Type', 'text', lineOf('n')),
                { fields: [{ column: 'title' }, { column: 'n', type: 'text' }] }
            ]
        ])('asks the check again with the body changed by %s', async (_, change, expected) => {
            const server = await openCopy()
            const before = checksOf(server.asked)

            await change()
            await elapse(CHECK_DELAY_MS)

            expect(checksOf(server.asked)).toBe(before + 1)
            expect(bodyOf(server.asked, CHECK_URL)).toMatchObject(expected)
        })

        it('says the file is read, and creating waits for the check', async () => {
            await openCopy(served({ check: () => new Promise<Response>(() => undefined) }))

            expect(screenText()).toContain('Lecture du fichier en cours…')
            expect(byLabel('Créer la table').hasAttribute('disabled')).toBe(true)
        })

        it('asks again a check that failed, when retried', async () => {
            const server = await openCopy(
                served({ check: () => jsonResponse({ code: 'unavailable' }, 500) })
            )
            const before = checksOf(server.asked)

            await press('Réessayer')
            await elapse()

            expect(checksOf(server.asked)).toBe(before + 1)
        })

        it('reads the schema again on a conflict', async () => {
            const server = await openCopy(
                served({ check: () => jsonResponse({ code: 'conflict' }, 409) })
            )

            expect(readsOf(server.asked, '/api/schema')).toBe(2)
        })
    })

    describe('the report', () => {
        it('gives the rows copied and the rows refused', async () => {
            await openCopy(served({ figures: { rows: 5, refused: 2 } }))

            expect(screenText()).toContain('3 lignes seraient copiées.')
            expect(screenText()).toContain('2 lignes seraient refusées.')
        })

        it('gives each reason in words, with its count and its examples', async () => {
            await openCopy(
                served({
                    figures: {
                        rows: 5,
                        refused: 2,
                        reasons: [
                            {
                                path: 'n',
                                code: 'required',
                                rows: 2,
                                examples: [
                                    { row: 3, value: null },
                                    { row: 5, value: 'x' }
                                ]
                            }
                        ]
                    }
                })
            )

            expect(screenText()).toContain(`n${NBSP}: Obligatoire.`)
            expect(screenText()).toContain('Ligne 3')
            expect(screenText()).toContain('(vide)')
            expect(screenText()).toContain('Ligne 5')
        })

        it('moves focus from a refusal to its column and back to the report', async () => {
            await openCopy(
                served({
                    figures: {
                        rows: 5,
                        refused: 2,
                        reasons: [{ path: 'n', code: 'required', rows: 2, examples: [] }]
                    }
                })
            )

            const buttonWithText = (root: ParentNode, text: string) =>
                [...root.querySelectorAll('button')].find(
                    (button) => button.textContent.trim() === text
                )
            const reason = buttonWithText(document, 'Corriger la colonne n')
            expect(reason).toBeDefined()
            reason?.click()
            await elapse(0)
            expect(document.activeElement).toBe(lineOf('n'))

            const back = buttonWithText(lineOf('n'), 'Revenir au bilan')
            expect(back).toBeDefined()
            back?.click()
            expect(document.activeElement?.textContent).toContain('Ce que ferait la copie')
        })

        it('says the copy is to be corrected when the form is invalid', async () => {
            await openCopy(served({ check: () => invalidAnswer([]) }))

            expect(screenText()).toContain(
                'Corrigez les points signalés pour voir ce que ferait la copie.'
            )
        })
    })

    describe('the problems', () => {
        it('places a problem of a field on the column kept at its rank', async () => {
            await openCopy(
                served({
                    check: () =>
                        invalidAnswer([{ path: 'fields.0.name', code: 'required', params: {} }])
                })
            )

            await press('Copier la colonne title')
            await elapse(CHECK_DELAY_MS)

            expect(lineOf('n').textContent).toContain('Obligatoire.')
            expect(lineOf('title').textContent).not.toContain('Obligatoire.')
        })

        it('places a problem of the table name under its name', async () => {
            await openCopy(
                served({
                    check: () => invalidAnswer([{ path: 'name', code: 'required', params: {} }])
                })
            )

            expect(screenText()).toContain('Obligatoire.')
        })

        it('says the file has too many rows', async () => {
            await openCopy(
                served({
                    check: () =>
                        invalidAnswer([{ path: 'rows', code: 'max', params: { max: 100 } }])
                })
            )

            expect(screenText()).toContain(
                `Le fichier a trop de lignes${NBSP}: 100 au plus peuvent être copiées.`
            )
        })
    })

    describe('the creation', () => {
        it('creates the table with its name, the version read and its fields', async () => {
            const server = await openCopy()

            await press('Créer la table')

            expect(bodyOf(server.asked, TABLE_URL)).toMatchObject({
                name: 'cities',
                version: 3,
                fields: [
                    {
                        column: 'title',
                        name: 'title',
                        type: 'text',
                        required: false,
                        unique: false
                    },
                    { column: 'n', name: 'n', type: 'integer', required: false, unique: false }
                ]
            })
        })

        it('says the copy is being prepared, until it is asked', async () => {
            await openCopy(served({ copy: () => new Promise<Response>(() => undefined) }))

            await press('Créer la table')

            expect(screenText()).toContain('Préparation de la copie…')
        })

        it('sends no leave_out when no row is refused', async () => {
            const server = await openCopy()

            await press('Créer la table')

            expect(bodyOf(server.asked, TABLE_URL)).not.toHaveProperty('leave_out')
        })

        it('creates with the refused rows left aside only once it is ticked', async () => {
            const server = await openCopy(served({ figures: { rows: 5, refused: 2 } }))

            await press('Créer la table')
            expect(sentTo(server.asked, TABLE_URL)).toHaveLength(0)

            await setChecked('Laisser les lignes refusées de côté')
            await press('Créer la table')

            expect(bodyOf(server.asked, TABLE_URL)).toMatchObject({ leave_out: true })
        })

        it('unticks the leaving aside on any change, and never sends it to a check', async () => {
            const server = await openCopy(served({ figures: { rows: 5, refused: 2 } }))

            await setChecked('Laisser les lignes refusées de côté')
            await type('Nom de la table', 'autre')
            await elapse(CHECK_DELAY_MS)

            expect(inputLabelled('Laisser les lignes refusées de côté').checked).toBe(false)
            expect(byLabel('Créer la table').hasAttribute('disabled')).toBe(true)
            expect(
                sentTo(server.asked, CHECK_URL).some(({ body }) =>
                    JSON.stringify(body).includes('leave_out')
                )
            ).toBe(false)
        })

        it('shows the refusal of the creation, and asks the check again', async () => {
            const server = await openCopy(
                served({
                    copy: () => jsonResponse({ code: 'refused_rows', params: { rows: 2 } }, 422)
                })
            )
            const before = checksOf(server.asked)

            await press('Créer la table')
            await elapse()

            expect(screenText()).toContain(
                'Des lignes seraient refusées (2). Laissez-les de côté, ou corrigez le fichier.'
            )
            expect(checksOf(server.asked)).toBe(before + 1)
        })
    })

    describe('the way back', () => {
        it('goes back to the tables for a file imported from them', async () => {
            const server = await openCopy(served(), IMPORTED)

            expect(isShown('Revenir aux tables')).toBe(true)
            await press('Revenir aux tables')

            await vi.waitFor(() => expect(server.router.currentRoute.value.path).toBe('/tables'))
        })

        it('reads the same way back in the report of the refused rows', async () => {
            await openCopy(served({ figures: { rows: 5, refused: 2 } }), IMPORTED)

            expect(document.querySelectorAll('[aria-label="Revenir aux tables"]')).toHaveLength(2)
        })

        it('goes back to the file, not the tables, for a file opened from its page', async () => {
            const server = await openCopy()

            expect(isShown('Revenir au fichier')).toBe(true)
            expect(isShown('Revenir aux tables')).toBe(false)
            await press('Revenir au fichier')

            await vi.waitFor(() => expect(server.router.currentRoute.value.name).toBe('file-data'))
        })
    })
})
