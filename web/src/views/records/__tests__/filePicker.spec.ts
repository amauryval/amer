import type { VueWrapper } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { RecordData } from '@/api/records'
import type { FieldDefinition } from '@/api/schema'
import { jsonResponse } from '@/test/fixtures'
import { aFile, openFileRecord, type FileAnswer } from '@/test/files'
import { dialog, isShown, NBSP, press, screenText, type } from '@/test/server'

const photo = aFile()
const other = aFile({ id: 'f4', name: 'other.jpg' })
const pdf = aFile({ id: 'f2', name: 'doc.pdf', type: 'application/pdf' })
const held = aFile({ id: 'f3', name: 'held.png', type: 'image/png' })

const FIRST_PAGE = '/api/files?as=admin&limit=24'
const ADD = 'Ajouter des fichiers'
const ADD_ONE = 'Ajouter un fichier'
const ALREADY = 'Fichiers déjà envoyés'

const listing = (items: RecordData[], next: string | null = null) => jsonResponse({ items, next })

const answerFiles =
    (first: RecordData[], next: string | null = null, more: RecordData[] = []): FileAnswer =>
    ({ url }) => {
        if (!url.startsWith('/api/files')) return undefined
        return url.includes('cursor=c2') ? listing(more) : listing(first, next)
    }

const filesThenNone = (first: RecordData[]): FileAnswer => {
    let reads = 0
    return ({ url }) => {
        if (!url.startsWith('/api/files')) return undefined
        reads += 1
        return listing(reads === 1 ? first : [])
    }
}

const noneNamed: FileAnswer = (asked) =>
    decodeURIComponent(asked.url).includes('[contains]=zz')
        ? listing([])
        : answerFiles([photo])(asked)

const pendingFiles: FileAnswer = ({ url }) =>
    url.startsWith('/api/files') ? new Promise<Response>(() => undefined) : undefined

const failingFiles: FileAnswer = ({ url }) =>
    url.startsWith('/api/files') ? jsonResponse({ code: 'internal' }, 500) : undefined

describe('the picker of files', () => {
    let mounted: VueWrapper | undefined

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
        vi.useRealTimers()
        vi.unstubAllGlobals()
    })

    const mountRecord = async (
        field: Partial<FieldDefinition>,
        value: string | string[],
        answer: FileAnswer,
        files: RecordData[] = []
    ) => {
        const opened = await openFileRecord(field, files, value, answer)
        mounted = opened.wrapper
        return opened
    }

    const open = async (
        field: Partial<FieldDefinition>,
        value: string | string[],
        answer: FileAnswer
    ) => {
        const opened = await mountRecord(field, value, answer)
        await press(ADD)
        return opened
    }

    const fileUrls = (asked: { url: string }[]) =>
        asked
            .map(({ url }) => decodeURIComponent(url))
            .filter((url) => url.startsWith('/api/files'))

    it('asks the first page of the files, as admin, at the opening and at the picking', async () => {
        const { asked } = await open({ accept: ['image/*'] }, [], answerFiles([photo]))

        expect(fileUrls(asked)).toEqual([FIRST_PAGE, FIRST_PAGE])
    })

    it('searches by a part of the name once typing stops', async () => {
        const { asked } = await open({ accept: ['image/*'] }, [], answerFiles([photo]))
        vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
        await type('Chercher un fichier par une partie de son nom', 'pho')

        expect(fileUrls(asked)).toHaveLength(2)
        await vi.advanceTimersByTimeAsync(300)
        expect(fileUrls(asked)).toHaveLength(3)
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

    it('says that no file is to offer when the files went meanwhile', async () => {
        await open({ accept: ['image/*'] }, [], filesThenNone([photo]))

        expect(screenText()).toContain('Aucun fichier à proposer.')
    })

    it('says which name it searched for when none matches', async () => {
        await open({ accept: ['image/*'] }, [], noneNamed)
        vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
        await type('Chercher un fichier par une partie de son nom', 'zz')
        await vi.advanceTimersByTimeAsync(300)

        expect(screenText()).toContain(`Aucun fichier dont le nom contient «${NBSP}zz${NBSP}».`)
        expect(screenText()).not.toContain('Aucun fichier à proposer.')
    })

    it.each<[string, string[], FileAnswer, boolean]>([
        ['a file of an accepted kind not held', [], answerFiles([photo]), true],
        ['a file of another kind only', [], answerFiles([pdf]), false],
        ['a file the field holds already only', ['f1'], answerFiles([photo]), false],
        ['no file at all', [], answerFiles([]), false],
        ['a next page, its first one being of no use', [], answerFiles([pdf], 'c2'), true],
        ['a read not answered yet', [], pendingFiles, false],
        ['a read that fails', [], failingFiles, true]
    ])('offers the files already sent for %s', async (name, value, answer, shown) => {
        await mountRecord({ accept: ['image/*'] }, value, answer)
        await press(ADD)

        expect(screenText().includes(ALREADY), name).toBe(shown)
    })

    it('asks again when the field changes, and the section goes once none is left', async () => {
        await open({ accept: ['image/*'] }, [], answerFiles([photo]))
        await press('Choisir photo.jpg')

        expect(screenText().includes(ALREADY)).toBe(false)
    })

    it('offers the add button again once the only file is unlinked', async () => {
        await mountRecord({ type: 'file', accept: ['image/*'] }, 'f1', answerFiles([photo]), [
            photo
        ])
        expect(isShown(ADD_ONE)).toBe(false)

        await press('Retirer le lien pics')

        expect(isShown(ADD_ONE)).toBe(true)
    })

    it('closes after a choice, for a file', async () => {
        await mountRecord({ type: 'file', accept: ['image/*'] }, '', answerFiles([photo]))
        await press(ADD_ONE)
        await press('Choisir photo.jpg')

        expect(dialog()).toBeNull()
        expect(screenText()).toContain('photo.jpg')
    })

    it('opens under the name of the file held, and the choice replaces it', async () => {
        await mountRecord(
            { type: 'file', accept: ['image/*'] },
            'f1',
            answerFiles([photo, other]),
            [photo]
        )
        await press('Remplacer photo.jpg')

        expect(dialog()?.textContent).toContain('Remplacer photo.jpg')
        expect(isShown('Choisir photo.jpg')).toBe(false)

        await press('Choisir other.jpg')

        expect(dialog()).toBeNull()
        expect(screenText()).toContain('other.jpg')
        expect(screenText()).not.toContain('photo.jpg')
    })

    it('stays open after a choice, for files', async () => {
        await open({ accept: ['image/*'] }, [], answerFiles([photo, other]))
        await press('Choisir photo.jpg')

        expect(dialog()).not.toBeNull()
        expect(isShown('Choisir photo.jpg')).toBe(false)
        expect(isShown('Choisir other.jpg')).toBe(true)
    })
})
