import { flushPromises, type VueWrapper } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { RecordData } from '@/api/records'
import type { FieldDefinition } from '@/api/schema'
import { formatSize } from '@/i18n/formats'
import { jsonResponse } from '@/test/fixtures'
import { aFile, aLink, fileSchema, openFileRecord, type FileAnswer } from '@/test/files'
import {
    byLabel,
    enter,
    isShown,
    NBSP,
    openPage,
    press,
    screenText,
    serveSchema,
    type
} from '@/test/server'

const photo = aFile()
const pdf = aFile({ id: 'p1', name: 'doc.pdf', type: 'application/pdf', digest: 'd2' })
const imageSources = () =>
    [...document.querySelectorAll('img')].map((img) => img.getAttribute('src'))

describe('a file field of a record', () => {
    let mounted: VueWrapper | undefined

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
        vi.unstubAllGlobals()
    })

    const open = async (
        field: Partial<FieldDefinition>,
        files: RecordData[],
        value: string | string[],
        answer?: FileAnswer
    ) => {
        const opened = await openFileRecord(field, files, value, answer)
        mounted = opened.wrapper
        return opened
    }

    it('reads the files with the record, and shows their names in the list', async () => {
        const server = serveSchema(fileSchema(), ({ method, url }) =>
            method === 'GET' && url.startsWith('/api/table/items?')
                ? jsonResponse({
                      items: [{ id: 'a', _version: 1, title: 'one', pics: ['f1', 'p1'] }],
                      next: null,
                      included: { _files: { f1: photo, p1: pdf } }
                  })
                : undefined
        )
        mounted = (await openPage('/records/items')).wrapper

        expect(server.asked.some(({ url }) => url.includes('include=pics'))).toBe(true)
        expect(screenText()).toContain('photo.jpg')
        expect(screenText()).toContain('doc.pdf')
    })

    it.each(['image/jpeg', 'image/png', 'image/webp'])(
        'shows a %s as its reduced view',
        async (kind) => {
            await open({}, [aFile({ type: kind })], ['f1'])

            expect(imageSources()).toEqual(['/api/files/f1?v=d1&width=256'])
        }
    )

    it('shows a pdf as an icon, not as an image', async () => {
        await open({}, [pdf], ['p1'])

        expect(imageSources()).toEqual([])
    })

    it('shows the icon when the image fails to load', async () => {
        await open({}, [photo], ['f1'])
        document.querySelector('img')?.dispatchEvent(new Event('error'))
        await flushPromises()

        expect(imageSources()).toEqual([])
    })

    it('links the name to the content, in a new tab', async () => {
        await open({}, [photo], ['f1'])
        const link = document.querySelector('a[title="Ouvrir photo.jpg dans un nouvel onglet"]')

        expect(link?.getAttribute('href')).toBe('/api/files/f1?v=d1')
        expect(link?.getAttribute('target')).toBe('_blank')
        expect(link?.getAttribute('rel')).toBe('noopener noreferrer')
    })

    it('offers the download of a content, from its name', async () => {
        await open({}, [photo], ['f1'])

        expect(byLabel('Télécharger photo.jpg').getAttribute('href')).toBe(
            '/api/files/f1?v=d1&download=true'
        )
    })

    it('offers no download for a link', async () => {
        await open({ accept: ['link/page'] }, [aLink()], ['l1'])

        expect(isShown('Télécharger Doc')).toBe(false)
    })

    it('links the name of a link to its address, with its host shown', async () => {
        await open({ accept: ['link/page'] }, [aLink()], ['l1'])
        const link = document.querySelector('a[title="Ouvrir Doc dans un nouvel onglet"]')

        expect(link?.getAttribute('href')).toBe('https://example.com/doc')
        expect(screenText()).toContain('example.com')
    })

    it('shows the size of a content', async () => {
        await open({}, [photo], ['f1'])

        expect(screenText()).toContain(formatSize(1024))
    })

    it('removes a file, and saves the others', async () => {
        const { changes } = await open({}, [photo, pdf], ['f1', 'p1'])
        await press('Retirer photo.jpg')
        await press('Enregistrer')

        expect(changes()).toEqual([
            {
                method: 'PATCH',
                url: '/api/table/items/a?as=admin',
                body: { pics: ['p1'], _version: 1 }
            }
        ])
    })

    it('saves the files in the order shown', async () => {
        const { changes } = await open({}, [photo, pdf], ['f1', 'p1'])
        expect(byLabel('Monter photo.jpg')).toHaveProperty('disabled', true)
        await press('Monter doc.pdf')
        await press('Enregistrer')

        expect(changes()).toEqual([
            {
                method: 'PATCH',
                url: '/api/table/items/a?as=admin',
                body: { pics: ['p1', 'f1'], _version: 1 }
            }
        ])
    })

    it('sends the private switch alone, over the version read', async () => {
        const { changes } = await open({}, [photo], ['f1'], ({ method }) =>
            method === 'PATCH'
                ? jsonResponse({ item: aFile({ private: true, _version: 2 }) })
                : undefined
        )
        await press(`photo.jpg${NBSP}: privé`)

        expect(changes()).toEqual([
            { method: 'PATCH', url: '/api/files/f1', body: { private: true, _version: 1 } }
        ])
        expect(screenText()).toContain('Privé')
    })

    it('renames a file on Enter', async () => {
        const { changes } = await open({}, [photo], ['f1'], ({ method }) =>
            method === 'PATCH'
                ? jsonResponse({ item: aFile({ name: 'new.jpg', _version: 2 }) })
                : undefined
        )
        await press('Renommer photo.jpg')
        await type('Nouveau nom de photo.jpg', 'new.jpg')
        await enter('Nouveau nom de photo.jpg')

        expect(changes()).toEqual([
            { method: 'PATCH', url: '/api/files/f1', body: { name: 'new.jpg', _version: 1 } }
        ])
        expect(screenText()).toContain('new.jpg')
    })

    it('keeps the name on Escape, sending nothing', async () => {
        const { changes } = await open({}, [photo], ['f1'])
        await press('Renommer photo.jpg')
        await type('Nouveau nom de photo.jpg', 'new.jpg')
        byLabel('Nouveau nom de photo.jpg').dispatchEvent(
            new KeyboardEvent('keydown', { key: 'Escape', bubbles: true })
        )
        await flushPromises()

        expect(changes()).toEqual([])
        expect(isShown('Nouveau nom de photo.jpg')).toBe(false)
    })

    it('reads the file again when it changed meanwhile', async () => {
        await open({}, [photo], ['f1'], ({ method, url }) => {
            if (method === 'PATCH') return jsonResponse({ code: 'conflict' }, 409)
            if (url.startsWith('/api/files?'))
                return jsonResponse({
                    items: [aFile({ name: 'other.jpg', _version: 3 })],
                    next: null
                })
            return undefined
        })
        await press('Renommer photo.jpg')
        await type('Nouveau nom de photo.jpg', 'new.jpg')
        await enter('Nouveau nom de photo.jpg')

        expect(screenText()).toContain('Le fichier a changé entre-temps')
        expect(isShown('Nouveau nom de other.jpg')).toBe(true)
    })

    it('says the file is gone when it no longer exists', async () => {
        await open({}, [photo], ['f1'], ({ method, url }) => {
            if (method === 'PATCH') return jsonResponse({ code: 'not_found' }, 404)
            if (url.startsWith('/api/files?')) return jsonResponse({ items: [], next: null })
            return undefined
        })
        await press('Renommer photo.jpg')
        await type('Nouveau nom de photo.jpg', 'new.jpg')
        await enter('Nouveau nom de photo.jpg')

        expect(screenText()).toContain('Ce fichier n’existe plus.')
    })
})
