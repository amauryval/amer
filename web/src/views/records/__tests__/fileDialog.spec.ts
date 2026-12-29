import { flushPromises, type VueWrapper } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { formatSize } from '@/i18n/formats'
import { jsonResponse } from '@/test/fixtures'
import { aFile, aLink, openFileRecord, type FileAnswer } from '@/test/files'
import { byLabel, dialog, press, screenText } from '@/test/server'
import {
    choose,
    dragOver,
    drop,
    LIMIT,
    progress,
    serveUploads,
    sized,
    withLimit,
    type FakeRequest
} from '@/test/uploads'
import type { FieldDefinition } from '@/api/schema'

describe('the window to add files to a file field', () => {
    let mounted: VueWrapper | undefined
    let requests: FakeRequest[]

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
        vi.unstubAllGlobals()
    })

    const open = async (field: Partial<FieldDefinition>, other?: FileAnswer) => {
        requests = serveUploads()
        const opened = await openFileRecord(field, [], '', withLimit(other))
        mounted = opened.wrapper
        return opened
    }

    it('is titled as its button, and names in it the ways, the kinds and the largest size', async () => {
        await open({ accept: ['*'] })
        await press('Ajouter des fichiers')

        expect(dialog()?.textContent).toContain('Ajouter des fichiers')
        expect(screenText()).toContain('Envoyer des fichiers')
        expect(screenText()).toContain('Ajouter un lien')
        expect(screenText()).toContain(
            `Des fichiers et des liens, de tout genre · ${formatSize(LIMIT)} au plus`
        )
    })

    it('closes once files are chosen to send, their progress showing in the field', async () => {
        await open({})
        await press('Ajouter des fichiers')
        await choose([sized('a.jpg', 4)])
        progress(requests[0], 1, 4)
        await flushPromises()

        expect(dialog()).toBeNull()
        expect(document.querySelector('progress')).not.toBeNull()
    })

    it('sends a file dropped in it, and closes', async () => {
        await open({})
        await press('Ajouter des fichiers')
        await drop([sized('a.jpg', 3)], byLabel('Envoyer des fichiers'))

        expect(requests.map(({ url }) => url)).toEqual(['/api/files?name=a.jpg'])
        expect(dialog()).toBeNull()
    })

    it('says to release while a file is dragged over it', async () => {
        await open({ accept: ['*'] })
        await press('Ajouter des fichiers')
        await dragOver(byLabel('Envoyer des fichiers'))

        expect(dialog()?.textContent).toContain('Lâchez pour envoyer')
    })

    it('refuses a file dragged or dropped on it, where links alone are taken', async () => {
        await open({ accept: ['link/page'] }, ({ url }) =>
            url.startsWith('/api/files')
                ? jsonResponse({ items: [aLink({ type: 'link/page' })], next: null })
                : undefined
        )
        await press('Ajouter des fichiers')
        const linkButton = byLabel('Ajouter un lien')
        const over = await dragOver(linkButton)

        expect(over.defaultPrevented).toBe(true)
        expect(dialog()?.textContent).not.toContain('Lâchez pour envoyer')

        const dropped = await drop([sized('a.jpg', 3)], linkButton)
        expect(dropped.defaultPrevented).toBe(true)
        expect(requests).toHaveLength(0)
    })

    it('opens with the focus on the send button, not on the search', async () => {
        await open({ type: 'file', accept: ['*'] }, ({ url }) =>
            url.startsWith('/api/files')
                ? jsonResponse({ items: [aFile()], next: null })
                : undefined
        )
        await press('Ajouter un fichier')

        expect(document.activeElement).toBe(byLabel('Envoyer un fichier'))
    })
})
