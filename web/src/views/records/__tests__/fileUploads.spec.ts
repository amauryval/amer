import { flushPromises, type VueWrapper } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { FieldDefinition } from '@/api/schema'
import { formatNumber, formatSize } from '@/i18n/formats'
import { jsonResponse, makeStatus } from '@/test/fixtures'
import { aFile, openFileRecord, type FileAnswer } from '@/test/files'
import { answer, fail, progress, serveUploads, type FakeRequest } from '@/test/uploads'
import { byLabel, isShown, NBSP, press, screenText } from '@/test/server'

const LIMIT = 10

const withLimit =
    (other: FileAnswer = () => undefined): FileAnswer =>
    (asked) =>
        asked.url === '/api/status'
            ? jsonResponse({ ...makeStatus(), files: { max_bytes: LIMIT } })
            : other(asked)

const sized = (name: string, size: number, type = 'image/jpeg') =>
    new File(['x'.repeat(size)], name, { type })

const saved = (name: string, id: string, type = 'image/jpeg') =>
    JSON.stringify({ item: aFile({ id, name, type }) })

const input = () => {
    const found = document.querySelector<HTMLInputElement>('input[type="file"]')
    if (!found) throw new Error('no file input')
    return found
}

const choose = async (files: File[]) => {
    const picked = input()
    Object.defineProperty(picked, 'files', { value: files, configurable: true })
    picked.dispatchEvent(new Event('change'))
    await flushPromises()
}

const drop = async (files: File[]) => {
    const event = new Event('drop', { bubbles: true, cancelable: true })
    Object.defineProperty(event, 'dataTransfer', { value: { files, types: ['Files'] } })
    input().closest('fieldset')?.dispatchEvent(event)
    await flushPromises()
}

const saveButton = () => byLabel('Enregistrer') as HTMLButtonElement

describe('uploading files to a file field', () => {
    let mounted: VueWrapper | undefined
    let requests: FakeRequest[]

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
        vi.unstubAllGlobals()
    })

    const open = async (
        field: Partial<FieldDefinition>,
        value: string | string[] = [],
        other?: FileAnswer
    ) => {
        requests = serveUploads()
        const opened = await openFileRecord(field, [], value, withLimit(other))
        mounted = opened.wrapper
        return opened
    }

    it('sends the files one after the other, and keeps them in the order chosen', async () => {
        await open({})
        await choose([sized('a.jpg', 3), sized('b.jpg', 2)])

        expect(requests.map(({ url }) => url)).toEqual(['/api/files?name=a.jpg'])
        answer(requests[0], 201, saved('a.jpg', 'n1'))
        await flushPromises()
        expect(requests.map(({ url }) => url)).toEqual([
            '/api/files?name=a.jpg',
            '/api/files?name=b.jpg'
        ])
        answer(requests[1], 201, saved('b.jpg', 'n2'))
        await flushPromises()

        const text = screenText()
        expect(text.indexOf('a.jpg')).toBeGreaterThan(-1)
        expect(text.indexOf('a.jpg')).toBeLessThan(text.indexOf('b.jpg'))
    })

    it('shows the part of a file sent, in percent', async () => {
        await open({})
        await choose([sized('a.jpg', 4)])
        progress(requests[0], 1, 4)
        await flushPromises()

        expect((document.querySelector('progress') as HTMLProgressElement).value).toBe(0.25)
        expect(screenText()).toContain(formatNumber(0.25, 'percent'))
    })

    it('stops a send, which leaves the value unchanged and lets the next go on', async () => {
        await open({})
        await choose([sized('a.jpg', 3), sized('b.jpg', 2)])
        await press('Arrêter l’envoi de a.jpg')

        expect(requests.map(({ url }) => url)).toEqual([
            '/api/files?name=a.jpg',
            '/api/files?name=b.jpg'
        ])
        expect(screenText()).not.toContain('a.jpg')
        answer(requests[1], 201, saved('b.jpg', 'n2'))
        await flushPromises()

        expect(screenText()).toContain('b.jpg')
        expect(screenText()).not.toContain('a.jpg')
    })

    it('holds Save while a send is under way, and says why', async () => {
        await open({})
        await choose([sized('a.jpg', 3)])

        expect(saveButton()).toHaveProperty('disabled', true)
        expect(screenText()).toContain(
            `Un envoi est en cours${NBSP}: enregistrez quand il sera terminé.`
        )

        answer(requests[0], 201, saved('a.jpg', 'n1'))
        await flushPromises()

        expect(saveButton()).toHaveProperty('disabled', false)
    })

    it('shows the failure of a send, and goes on with the next file', async () => {
        await open({})
        await choose([sized('a.jpg', 3), sized('b.jpg', 2)])
        answer(requests[0], 500, '{"code":"unknown"}')
        await flushPromises()

        expect(screenText()).toContain(`a.jpg${NBSP}: Une erreur est survenue.`)
        expect(requests).toHaveLength(2)
        answer(requests[1], 201, saved('b.jpg', 'n2'))
        await flushPromises()

        expect(screenText()).toContain('b.jpg')
    })

    it('says the server does not answer when a send does not arrive', async () => {
        await open({})
        await choose([sized('a.jpg', 3)])
        fail(requests[0])
        await flushPromises()

        expect(screenText()).toContain(`a.jpg${NBSP}: Le serveur ne répond pas.`)
    })

    it('refuses a file heavier than the limit, without sending it', async () => {
        await open({})
        await choose([sized('big.jpg', LIMIT + 1)])

        expect(requests).toHaveLength(0)
        expect(screenText()).toContain(
            `big.jpg${NBSP}: Fichier trop lourd${NBSP}: ${formatSize(LIMIT)} au plus.`
        )
    })

    it('refuses at the server a file too large, with the same message', async () => {
        await open({})
        await choose([sized('a.jpg', 3)])
        answer(requests[0], 413, '{"code":"too_large"}')
        await flushPromises()

        expect(screenText()).toContain(
            `a.jpg${NBSP}: Fichier trop lourd${NBSP}: ${formatSize(LIMIT)} au plus.`
        )
    })

    it('does not keep a file of a kind accept does not take, and names the kinds taken', async () => {
        await open({ accept: ['image/*'] })
        await choose([sized('a.txt', 3, 'text/plain')])
        answer(requests[0], 201, saved('a.txt', 'n1', 'text/plain'))
        await flushPromises()

        expect(screenText()).toContain('a.txt')
        expect(screenText()).toContain('Types de fichiers acceptés')
        expect(screenText()).toContain('Images.')
        expect(document.querySelector('a[title="Ouvrir a.txt dans un nouvel onglet"]')).toBeNull()
    })

    it('sends the files dropped on the field, all of them for files', async () => {
        await open({})
        await drop([sized('a.jpg', 3), sized('b.jpg', 2)])

        expect(requests.map(({ url }) => url)).toEqual(['/api/files?name=a.jpg'])
        answer(requests[0], 201, saved('a.jpg', 'n1'))
        await flushPromises()

        expect(requests.map(({ url }) => url)).toEqual([
            '/api/files?name=a.jpg',
            '/api/files?name=b.jpg'
        ])
    })

    it('sends only the first file dropped on a file field', async () => {
        await open({ type: 'file' }, '')
        await drop([sized('a.jpg', 3), sized('b.jpg', 2)])
        answer(requests[0], 201, saved('a.jpg', 'n1'))
        await flushPromises()

        expect(requests.map(({ url }) => url)).toEqual(['/api/files?name=a.jpg'])
    })

    it('offers no upload where accept holds only links', async () => {
        await open({ accept: ['link/page'] })

        expect(document.querySelector('input[type="file"]')).toBeNull()
        expect(isShown('Envoyer des fichiers')).toBe(false)
        expect(isShown('Envoyer un fichier')).toBe(false)
    })

    it('gives the input the kinds accept names, and several files for files', async () => {
        await open({ accept: ['image/png', 'application/pdf'] })

        expect(input().getAttribute('accept')).toBe('image/png,application/pdf')
        expect(input().multiple).toBe(true)
    })

    it('gives the input no accept for the star, and one file for file', async () => {
        await open({ type: 'file', accept: ['*'] }, '')

        expect(input().hasAttribute('accept')).toBe(false)
        expect(input().multiple).toBe(false)
    })
})
