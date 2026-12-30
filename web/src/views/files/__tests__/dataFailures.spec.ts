import { describe, expect, it } from 'vitest'
import { jsonResponse } from '@/test/fixtures'
import { COLUMNS_URL, ROWS, setupDataFiles } from '@/test/dataFiles'
import { isShown, NBSP, press, screenText, type Asked } from '@/test/server'

const PATH = '/files/a/data'

const failing = (path: string, body: object, status: number) => (asked: Asked) =>
    asked.url.startsWith(path) ? jsonResponse(body, status) : undefined

const cases = [
    {
        $desc: 'of a format the table cannot read',
        path: COLUMNS_URL,
        body: { code: 'unreadable_data', params: { reason: 'format' } },
        status: 422,
        text: 'Ce fichier n’est pas d’un genre qui se lit comme un tableau.'
    },
    {
        $desc: 'of a broken content',
        path: COLUMNS_URL,
        body: { code: 'unreadable_data', params: { reason: 'content' } },
        status: 422,
        text: `Ce fichier ne se lit pas${NBSP}: il est abîmé. Un CSV doit être en UTF-8 ou en Windows-1252.`
    },
    {
        $desc: 'too long to read, its columns',
        path: COLUMNS_URL,
        body: { code: 'too_long' },
        status: 504,
        text: 'La lecture a pris trop de temps. Ajoutez un filtre, ou remplacez le fichier par un Parquet.'
    },
    {
        $desc: 'too long to read, its rows',
        path: ROWS,
        body: { code: 'too_long' },
        status: 504,
        text: 'La lecture a pris trop de temps. Ajoutez un filtre, ou remplacez le fichier par un Parquet.'
    },
    {
        $desc: 'unavailable, its columns',
        path: COLUMNS_URL,
        body: { code: 'unavailable' },
        status: 503,
        text: 'La lecture de ce fichier n’est pas disponible pour le moment.'
    },
    {
        $desc: 'unavailable, its rows',
        path: ROWS,
        body: { code: 'unavailable' },
        status: 503,
        text: 'La lecture de ce fichier n’est pas disponible pour le moment.'
    }
]

describe('the failures of a data file', () => {
    const open = setupDataFiles()

    it.each(cases)(
        'says why the file cannot be read, $desc, and still downloads it',
        async ({ path, body, status, text }) => {
            await open(PATH, failing(path, body, status))

            expect(screenText()).toContain(text)
            expect(isShown('Télécharger cities.csv')).toBe(true)
        }
    )

    it('keeps the filters usable when only the rows cannot be read', async () => {
        await open(PATH, failing(ROWS, { code: 'too_long' }, 504))

        expect(isShown('Filtrer')).toBe(true)
        expect(isShown('Relire le fichier')).toBe(true)
    })

    it('says the file is gone, with no download link, when it is not found', async () => {
        await open(PATH, (asked) =>
            asked.url.startsWith('/api/files?')
                ? jsonResponse({ items: [], next: null })
                : undefined
        )

        expect(screenText()).toContain('Ce fichier n’existe plus.')
        expect(document.querySelector('[aria-label^="Télécharger"]')).toBeNull()
    })

    it.each([
        { $desc: 'the columns', path: COLUMNS_URL },
        { $desc: 'the rows', path: ROWS }
    ])('asks $desc again on « Réessayer », and shows the rows', async ({ path }) => {
        let fails = true
        const { urls } = await open(PATH, (asked) =>
            fails && asked.url.startsWith(path)
                ? jsonResponse({ code: 'unavailable' }, 503)
                : undefined
        )
        expect(screenText()).toContain(
            'La lecture de ce fichier n’est pas disponible pour le moment.'
        )

        fails = false
        await press('Réessayer')

        expect(urls().filter((url) => url.startsWith(path))).toHaveLength(2)
        expect(screenText()).toContain('one')
    })
})
