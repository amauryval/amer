import { flushPromises, type VueWrapper } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { RecordData } from '@/api/records'
import { jsonResponse } from '@/test/fixtures'
import { aFile, type FileAnswer } from '@/test/files'
import {
    byLabel,
    isShown,
    makeSchema,
    NBSP,
    openPage,
    pick,
    press,
    readsOf,
    screenText,
    selectOf,
    serveSchema,
    type Asked
} from '@/test/server'

const CSV = 'text/csv'
const PARQUET = 'application/vnd.apache.parquet'
const FILE = '/api/files/c1'
const COLUMNS = `${FILE}/columns?as=admin`
const TYPES = ['Texte', 'Nombre entier', 'Nombre à virgule', 'Oui ou non', 'Date', 'Date et heure']

const dataFile = (given: RecordData = {}) =>
    aFile({ id: 'c1', name: 'data.csv', type: CSV, digest: 'd3', ...given })

const columns = (type: string, refused?: number) => ({
    columns: [
        { name: 'n', type, found: 'integer', refused },
        { name: 'title', type: 'text', found: 'text' }
    ],
    rows: 2
})

const triedOf = (url: string) => decodeURIComponent(url).match(/types\[n\]=(\w+)/)?.[1]

interface Setup {
    file?: RecordData
    type?: string
    lost?: Record<string, number>
    answer?: FileAnswer
}

describe('the type of a column of a CSV', () => {
    let mounted: VueWrapper | undefined

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
        vi.unstubAllGlobals()
    })

    const openDataFile = async ({
        file = dataFile(),
        type = 'integer',
        lost = {},
        answer = () => undefined
    }: Setup = {}) => {
        const read = ({ method, url }: Asked) => {
            if (method === 'PATCH') return jsonResponse({ item: { ...file, _version: 2 } })
            if (method !== 'GET') return undefined
            if (url.startsWith('/api/files?')) return jsonResponse({ items: [file], next: null })
            if (url.startsWith(`${FILE}/columns?`)) {
                const tried = triedOf(url)
                return jsonResponse(
                    columns(type, tried === undefined ? undefined : (lost[tried] ?? 0))
                )
            }
            if (url.startsWith(`${FILE}/rows?`))
                return jsonResponse({
                    items: [{ id: 'r1', n: 1, title: 'one' }],
                    next: url.includes('cursor=c2') ? null : 'c2'
                })
            return undefined
        }
        const server = serveSchema(makeSchema(), (asked) => answer(asked) ?? read(asked))
        const opened = await openPage('/files/c1/data')
        mounted = opened.wrapper
        return server
    }

    const openColumn = () => press('Changer le type de la colonne n')
    const choose = (option: string) => pick('Nouveau type', option)
    const save = () => press('Enregistrer')

    it('gives each column of a CSV a button to change its type', async () => {
        await openDataFile()

        expect(isShown('Changer le type de la colonne n')).toBe(true)
    })

    it('gives a Parquet no such button', async () => {
        await openDataFile({ file: dataFile({ name: 'data.parquet', type: PARQUET }) })

        expect(isShown('Changer le type de la colonne n')).toBe(false)
    })

    it('says the type found and the current type, and offers the six types', async () => {
        await openDataFile()
        await openColumn()

        expect(screenText()).toContain('Type de la colonne n')
        expect(screenText()).toContain(`Type trouvé dans le fichier${NBSP}: Nombre entier`)
        expect(screenText()).toContain(`Type actuel${NBSP}: Nombre entier`)
        expect(
            [...selectOf('Nouveau type').options].map((option) => option.textContent.trim())
        ).toEqual(TYPES)
    })

    it('says the current type of a corrected column', async () => {
        await openDataFile({ type: 'decimal' })
        await openColumn()

        expect(screenText()).toContain(`Type actuel${NBSP}: Nombre à virgule`)
    })

    it.each([
        { type: 'integer', shown: false },
        { type: 'decimal', shown: true }
    ])(
        'shows the reset to the type found: $shown, for a column of type $type',
        async ({ type, shown }) => {
            await openDataFile({ type })
            await openColumn()

            expect(isShown('Revenir au type trouvé')).toBe(shown)
        }
    )

    it.each([
        { count: 0, text: 'Aucune valeur ne sera vidée.' },
        { count: 1, text: '1 valeur ne va pas avec ce type et sera vide.' },
        { count: 12, text: '12 valeurs ne vont pas avec ce type et seront vides.' }
    ])('says that $count values would be emptied', async ({ count, text }) => {
        await openDataFile({ lost: { decimal: count } })
        await openColumn()
        await choose('Nombre à virgule')

        expect(screenText()).toContain(text)
        expect(byLabel('Enregistrer')).toHaveProperty('disabled', false)
    })

    it('shows the checking until the count is known, and keeps saving disabled meanwhile', async () => {
        let release: (response: Response) => void = () => undefined
        await openDataFile({
            answer: ({ url }) =>
                triedOf(url) === 'decimal'
                    ? new Promise((resolve) => {
                          release = resolve
                      })
                    : undefined
        })
        await openColumn()
        await choose('Nombre à virgule')

        expect(screenText()).toContain('Vérification des valeurs…')
        expect(byLabel('Enregistrer')).toHaveProperty('disabled', true)

        release(jsonResponse(columns('integer', 12)))
        await flushPromises()

        expect(screenText()).toContain('12 valeurs ne vont pas avec ce type et seront vides.')
        expect(byLabel('Enregistrer')).toHaveProperty('disabled', false)
    })

    it('keeps saving disabled while the choice is the current type', async () => {
        await openDataFile()
        await openColumn()

        expect(byLabel('Enregistrer')).toHaveProperty('disabled', true)
    })

    it('keeps saving disabled and says why when the count fails', async () => {
        await openDataFile({
            answer: ({ method, url }) =>
                method === 'GET' && triedOf(url) === 'decimal'
                    ? jsonResponse({ code: 'unavailable' }, 503)
                    : undefined
        })
        await openColumn()
        await choose('Nombre à virgule')

        expect(screenText()).toContain(
            'La lecture de ce fichier n’est pas disponible pour le moment.'
        )
        expect(byLabel('Enregistrer')).toHaveProperty('disabled', true)
    })

    it('keeps the count of the latest choice when the answer of a former one comes late', async () => {
        let late: (response: Response) => void = () => undefined
        await openDataFile({
            answer: ({ url }) => {
                const tried = triedOf(url)
                if (tried === 'decimal') return new Promise((resolve) => (late = resolve))
                if (tried === 'text') return jsonResponse(columns('integer', 3))
                return undefined
            }
        })
        await openColumn()
        await choose('Nombre à virgule')
        await choose('Texte')
        late(jsonResponse(columns('integer', 99)))
        await flushPromises()

        expect(screenText()).toContain('3 valeurs ne vont pas avec ce type et seront vides.')
        expect(screenText()).not.toContain('99 valeurs')
    })

    it('saves the new type with the version read, then closes and says it', async () => {
        const server = await openDataFile({ lost: { decimal: 12 } })
        await openColumn()
        await choose('Nombre à virgule')
        await save()

        expect(server.changes()).toEqual([
            { method: 'PATCH', url: FILE, body: { columns: { n: 'decimal' }, _version: 1 } }
        ])
        expect(isShown('Enregistrer')).toBe(false)
        expect(screenText()).toContain('Type de la colonne enregistré.')
    })

    it('reads the columns again and the rows from the first page after a save', async () => {
        const server = await openDataFile({ lost: { decimal: 12 } })
        await press('Page suivante')
        expect(screenText()).toContain('Page 2')
        await openColumn()
        await choose('Nombre à virgule')
        await save()

        expect(readsOf(server.asked, COLUMNS)).toBe(2)
        expect(
            server.asked
                .filter(({ method, url }) => method === 'GET' && url.startsWith(`${FILE}/rows?`))
                .at(-1)?.url
        ).not.toContain('cursor=')
        expect(screenText()).not.toContain('Page 2')
    })

    it('saves the type found as no correction', async () => {
        const server = await openDataFile({ type: 'decimal' })
        await openColumn()
        await choose('Nombre entier')
        await save()

        expect(server.changes()).toEqual([
            { method: 'PATCH', url: FILE, body: { columns: { n: null }, _version: 1 } }
        ])
    })

    it('gives back the type found with the reset, sending null', async () => {
        const server = await openDataFile({ type: 'decimal' })
        await openColumn()
        await press('Revenir au type trouvé')

        expect(server.changes()).toEqual([
            { method: 'PATCH', url: FILE, body: { columns: { n: null }, _version: 1 } }
        ])
        expect(isShown('Enregistrer')).toBe(false)
        expect(screenText()).toContain('Type de la colonne enregistré.')
    })

    it('tells the file changed and keeps the dialog, then saves again with the version read', async () => {
        let stored = 1
        const server = await openDataFile({
            lost: { decimal: 12 },
            answer: ({ method, url }) => {
                if (method === 'PATCH') {
                    if (stored === 1) {
                        stored = 2
                        return jsonResponse({ code: 'conflict' }, 409)
                    }
                    return jsonResponse({ item: dataFile({ _version: 3 }) })
                }
                if (method === 'GET' && url.startsWith('/api/files?'))
                    return jsonResponse({ items: [dataFile({ _version: stored })], next: null })
                return undefined
            }
        })
        await openColumn()
        await choose('Nombre à virgule')
        await save()

        expect(screenText()).toContain(
            `Le fichier a changé entre-temps${NBSP}: le voici tel qu’il est.`
        )
        expect(isShown('Enregistrer')).toBe(true)

        await save()

        expect(server.changes()).toEqual([
            { method: 'PATCH', url: FILE, body: { columns: { n: 'decimal' }, _version: 1 } },
            { method: 'PATCH', url: FILE, body: { columns: { n: 'decimal' }, _version: 2 } }
        ])
        expect(isShown('Enregistrer')).toBe(false)
    })

    it('marks a corrected column with a badge titled with the type found', async () => {
        await openDataFile({ type: 'decimal' })

        expect(
            document.querySelector(`[title="Type corrigé. Type trouvé${NBSP}: Nombre entier"]`)
                ?.textContent
        ).toBe('corrigé')
    })

    it('marks no column that is not corrected', async () => {
        await openDataFile()

        expect(document.querySelector('[title^="Type corrigé"]')).toBeNull()
    })
})
