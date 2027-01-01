import { flushPromises } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import type { FileColumn } from '@/api/dataFiles'
import { formatSize } from '@/i18n/formats'
import { jsonResponse } from '@/test/fixtures'
import { addressOf } from '@/test/records'
import { COLUMNS_URL, file, ROWS, ROWS_URL, row, setupDataFiles, table } from '@/test/dataFiles'
import {
    byLabel,
    isShown,
    NBSP,
    pick,
    press,
    screenText,
    selectOf,
    type,
    type Asked
} from '@/test/server'

const PATH = '/files/a/data'
const FROM = `${PATH}?from=/records/items`

const headerOf = (title: string) => {
    const cell = [...document.querySelectorAll('th')].find((th) => th.textContent.trim() === title)
    if (!cell) throw new Error(`no column ${title}`)
    return cell
}

const pressSort = async (title: string) => {
    headerOf(title).querySelector('button')?.click()
    await flushPromises()
}

const headerTitles = () =>
    [...document.querySelectorAll('thead th')].map((th) => th.textContent.trim())

const optionTexts = (label: string) =>
    [...selectOf(label).options].map(({ textContent }) => textContent.trim())

const pagesOf = (asked: Asked) => {
    if (!asked.url.startsWith(ROWS)) return undefined
    return asked.url.includes('cursor=c2')
        ? jsonResponse({ items: [row({ title: 'three', n: 3 })], next: null })
        : jsonResponse({ items: [row(), row({ title: 'two', n: 2 })], next: 'c2' })
}

const noRow = (asked: Asked) =>
    asked.url.startsWith(ROWS) ? jsonResponse({ items: [], next: null }) : undefined

describe('the data file page', () => {
    const open = setupDataFiles()

    describe('the requests', () => {
        it('reads the file, then its columns, then its rows', async () => {
            const { urls } = await open(PATH)

            expect(urls().at(0)?.startsWith('/api/files?')).toBe(true)
            expect(urls().filter((url) => !url.startsWith('/api/files?'))).toEqual([
                COLUMNS_URL,
                ROWS_URL
            ])
        })

        it('asks the rows with the sort and the filters of the address, never a search nor an include', async () => {
            const { urls } = await open(`${PATH}?sort=-title&filter[title][contains]=o`)

            expect(urls().at(-1)).toBe(`${ROWS_URL}&sort=-title&filter[title][contains]=o`)
            expect(urls().some((url) => /[?&](search|include)=/.test(url))).toBe(false)
        })
    })

    describe('the head', () => {
        it('gives the name, the size, the count of rows, and says the file is read only', async () => {
            await open(FROM)

            expect(screenText()).toContain('cities.csv')
            expect(screenText()).toContain(formatSize(file().size ?? 0))
            expect(screenText()).toContain('2 lignes')
            expect(screenText()).toContain(
                `Lecture seule${NBSP}: pour changer les données, remplacez le fichier.`
            )
        })

        it('links to the content of the file, to download it', async () => {
            await open(FROM)

            expect(byLabel('Télécharger cities.csv').getAttribute('href')).toContain(file().url)
        })

        it('goes back to the address of from', async () => {
            const { router } = await open(FROM)

            await press('Revenir')

            await vi.waitFor(() => expect(addressOf(router)).toBe('/records/items'))
        })

        it.each([PATH, `${PATH}?from=/files/b/data`, `${PATH}?from=//example.org/x`])(
            'goes back to the records when from is not a page of the administration: %s',
            async (path) => {
                const { router } = await open(path)

                await press('Revenir')

                await vi.waitFor(() => expect(router.currentRoute.value.name).toBe('records'))
            }
        )
    })

    describe('the rows', () => {
        it('shows the columns of the file, and its rows', async () => {
            await open(PATH)

            expect(headerTitles()).toEqual(['title', 'n'])
            expect(screenText()).toContain('one')
            expect(screenText()).toContain('two')
        })

        it('opens nothing when a row is clicked', async () => {
            const { router } = await open(FROM)
            const before = addressOf(router)

            document.querySelectorAll<HTMLElement>('tbody tr')[0]?.click()
            await flushPromises()

            expect(addressOf(router)).toBe(before)
            expect(router.currentRoute.value.name).toBe('file-data')
        })
    })

    describe('the sort', () => {
        it('cycles ascending, descending, then as at first, each pushed in the address and asked again', async () => {
            const { router, urls } = await open(PATH)

            await pressSort('title')
            expect(headerOf('title').getAttribute('aria-sort')).toBe('ascending')
            expect(addressOf(router)).toBe(`${PATH}?sort=title`)
            expect(urls().at(-1)).toBe(`${ROWS_URL}&sort=title`)
            await pressSort('title')
            expect(headerOf('title').getAttribute('aria-sort')).toBe('descending')
            expect(addressOf(router)).toBe(`${PATH}?sort=-title`)
            await pressSort('title')
            expect(headerOf('title').getAttribute('aria-sort')).toBeNull()
            expect(addressOf(router)).toBe(PATH)
            expect(urls().at(-1)).toBe(ROWS_URL)
        })
    })

    describe('the filters', () => {
        it('keeps the from of the address when a filter is added, and asks the rows filtered', async () => {
            const { router, urls } = await open(FROM)

            await press('Filtrer')
            await pick('Champ du filtre 1', 'title')
            await pick('Condition du filtre 1', 'contient')
            await type('Valeur du filtre 1', 'o')

            await vi.waitFor(() => expect(addressOf(router)).toContain('filter[title][contains]=o'))
            expect(addressOf(router)).toContain('from=/records/items')
            await vi.waitFor(() =>
                expect(urls().at(-1)).toBe(`${ROWS_URL}&filter[title][contains]=o`)
            )
        })

        it('keeps the name of a column called created_at in the list of filters', async () => {
            const columns: FileColumn[] = [
                { name: 'title', type: 'text', found: 'text' },
                { name: 'created_at', type: 'text', found: 'text' }
            ]
            const { urls } = await open(PATH, (asked) =>
                asked.url === COLUMNS_URL ? jsonResponse(table({ columns })) : undefined
            )

            await press('Filtrer')
            expect(optionTexts('Champ du filtre 1')).toContain('created_at')
            await pick('Champ du filtre 1', 'created_at')
            await pick('Condition du filtre 1', 'contient')
            await type('Valeur du filtre 1', 'x')

            await vi.waitFor(() =>
                expect(urls().at(-1)).toBe(`${ROWS_URL}&filter[created_at][contains]=x`)
            )
        })
    })

    describe('the pages', () => {
        it('gives the range of the rows and their count when unfiltered', async () => {
            await open(PATH, pagesOf)

            expect(screenText()).toContain('1–2 sur 2')
        })

        it('gives no count of the rows when filtered', async () => {
            await open(`${PATH}?filter[title][contains]=o`)

            expect(screenText()).toContain('Page 1')
            expect(screenText()).not.toContain('sur 2')
        })

        it('asks the next page with the cursor received', async () => {
            const { urls } = await open(PATH, pagesOf)

            await press('Page suivante')

            expect(urls().at(-1)).toBe(`${ROWS_URL}&cursor=c2`)
            expect(screenText()).toContain('three')
        })

        it('asks the first page again, without a cursor, when the cursor is refused', async () => {
            const { urls } = await open(PATH, (asked) =>
                asked.url.includes('cursor=')
                    ? jsonResponse(
                          {
                              code: 'invalid',
                              params: {
                                  problems: [{ path: 'cursor', code: 'invalid', params: {} }]
                              }
                          },
                          422
                      )
                    : pagesOf(asked)
            )

            await press('Page suivante')
            await press('Réessayer')

            expect(urls().at(-1)).toBe(ROWS_URL)
            expect(screenText()).toContain('one')
        })
    })

    describe('the empty states', () => {
        it('says the file holds no row, when unfiltered', async () => {
            await open(PATH, noRow)

            expect(screenText()).toContain('Aucune ligne')
            expect(screenText()).toContain('Ce fichier ne contient aucune ligne.')
        })

        it('says no row matches the filters, and clears them keeping the sort and the from', async () => {
            const { router, urls } = await open(
                `${FROM}&sort=-title&filter[title][contains]=zzz`,
                noRow
            )

            expect(screenText()).toContain('Aucun enregistrement ne correspond aux filtres.')
            await press('Retirer les filtres')

            expect(router.currentRoute.value.query).toEqual({
                from: '/records/items',
                sort: '-title'
            })
            expect(urls().at(-1)).toBe(`${ROWS_URL}&sort=-title`)
        })
    })

    describe('the copy into a table', () => {
        it('offers it once the file is read, and opens its page keeping the from', async () => {
            const { router } = await open(FROM)

            expect(isShown('Convertir en table')).toBe(true)
            await press('Convertir en table')

            await vi.waitFor(() =>
                expect(addressOf(router)).toBe('/files/a/table?from=/records/items')
            )
        })

        it('does not offer it when the file could not be read', async () => {
            await open(PATH, (asked) =>
                asked.url === COLUMNS_URL ? jsonResponse({ code: 'not_found' }, 404) : undefined
            )

            expect(isShown('Convertir en table')).toBe(false)
        })
    })

    describe('the loading', () => {
        it('says the file is read while its columns are', async () => {
            await open(PATH, (asked) =>
                asked.url === COLUMNS_URL ? new Promise<Response>(() => undefined) : undefined
            )

            expect(screenText()).toContain(
                'Lecture du fichier… La première lecture d’un gros CSV peut demander plusieurs secondes.'
            )
        })
    })
})
