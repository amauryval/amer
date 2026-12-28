import type { VueWrapper } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { RecordData } from '@/api/records'
import type { FieldDefinition } from '@/api/schema'
import { jsonResponse } from '@/test/fixtures'
import { aFile, openFileRecord, type FileAnswer } from '@/test/files'
import { dialog, isShown, press, screenText, type } from '@/test/server'

const photo = aFile()
const other = aFile({ id: 'f4', name: 'other.jpg' })
const pdf = aFile({ id: 'f2', name: 'doc.pdf', type: 'application/pdf' })
const held = aFile({ id: 'f3', name: 'held.png', type: 'image/png' })

const listing = (items: RecordData[], next: string | null = null) => jsonResponse({ items, next })

const answerFiles =
    (first: RecordData[], next: string | null = null, more: RecordData[] = []): FileAnswer =>
    ({ url }) => {
        if (!url.startsWith('/api/files')) return undefined
        return url.includes('cursor=c2') ? listing(more) : listing(first, next)
    }

describe('the picker of files', () => {
    let mounted: VueWrapper | undefined

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
        vi.useRealTimers()
        vi.unstubAllGlobals()
    })

    const open = async (
        field: Partial<FieldDefinition>,
        value: string | string[],
        answer: FileAnswer
    ) => {
        const opened = await openFileRecord(field, [], value, answer)
        mounted = opened.wrapper
        await press('Choisir un fichier déjà envoyé')
        return opened
    }

    const fileUrls = (asked: { url: string }[]) =>
        asked
            .map(({ url }) => decodeURIComponent(url))
            .filter((url) => url.startsWith('/api/files'))

    it('asks the first page of the files, as admin', async () => {
        const { asked } = await open({ accept: ['image/*'] }, [], answerFiles([]))

        expect(fileUrls(asked)).toEqual(['/api/files?as=admin&limit=24'])
    })

    it('searches by a part of the name once typing stops', async () => {
        const { asked } = await open({ accept: ['image/*'] }, [], answerFiles([photo]))
        vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
        await type('Chercher un fichier par une partie de son nom', 'pho')

        expect(fileUrls(asked)).toHaveLength(1)
        await vi.advanceTimersByTimeAsync(300)
        expect(fileUrls(asked)).toHaveLength(2)
        expect(fileUrls(asked).at(-1)).toContain('filter[name][contains]=pho')
        expect(fileUrls(asked).at(-1)).not.toContain('[gte]')
        expect(fileUrls(asked).at(-1)).not.toContain('[lt]')
    })

    it('offers only the files of the kinds accepted and not held already', async () => {
        await open({ accept: ['image/*'] }, ['f3'], answerFiles([photo, pdf, held]))

        expect(isShown('Choisir photo.jpg')).toBe(true)
        expect(isShown('Choisir doc.pdf')).toBe(false)
        expect(isShown('Choisir held.png')).toBe(false)
    })

    it('loads the next page on request, keeping those shown', async () => {
        const { asked } = await open(
            { accept: ['image/*'] },
            [],
            answerFiles([photo], 'c2', [other])
        )
        await press('Charger plus')

        expect(fileUrls(asked).at(-1)).toContain('cursor=c2')
        expect(isShown('Choisir other.jpg')).toBe(true)
        expect(isShown('Choisir photo.jpg')).toBe(true)
    })

    it('says that no file is to offer', async () => {
        await open({ accept: ['image/*'] }, [], answerFiles([]))

        expect(screenText()).toContain('Aucun fichier à proposer.')
    })

    it('closes after a choice, for a file', async () => {
        await open({ type: 'file', accept: ['image/*'] }, '', answerFiles([photo]))
        await press('Choisir photo.jpg')

        expect(dialog()).toBeNull()
        expect(screenText()).toContain('photo.jpg')
    })

    it('stays open after a choice, for files', async () => {
        await open({ accept: ['image/*'] }, [], answerFiles([photo, other]))
        await press('Choisir photo.jpg')

        expect(dialog()).not.toBeNull()
        expect(isShown('Choisir photo.jpg')).toBe(false)
        expect(isShown('Choisir other.jpg')).toBe(true)
    })
})
