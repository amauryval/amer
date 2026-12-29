import { type VueWrapper } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { RecordData } from '@/api/records'
import type { FieldDefinition } from '@/api/schema'
import { jsonResponse } from '@/test/fixtures'
import { aFile, aLink, openFileRecord, type FileAnswer } from '@/test/files'
import { byLabel, dialog, isShown, press, screenText, type } from '@/test/server'

const ADDRESS = 'Adresse (https://…)'
const NAME = 'Nom du lien'

const typed = (label: string) => (byLabel(label) as HTMLInputElement).value

const noFiles: FileAnswer = ({ method, url }) =>
    method === 'GET' && url.startsWith('/api/files')
        ? jsonResponse({ items: [], next: null })
        : undefined

describe('adding a link to a file field', () => {
    let mounted: VueWrapper | undefined

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
        vi.unstubAllGlobals()
    })

    const open = async (
        field: Partial<FieldDefinition>,
        answer: FileAnswer = () => undefined,
        files: RecordData[] = [],
        value: string | string[] = []
    ) => {
        const opened = await openFileRecord(
            field,
            files,
            value,
            (asked) => noFiles(asked) ?? answer(asked)
        )
        mounted = opened.wrapper
        return opened
    }

    const addLink = async (address: string) => {
        await press('Ajouter un lien')
        await type(ADDRESS, address)
    }

    const addLinkFromWindow = async (address: string) => {
        await press('Ajouter des fichiers')
        await addLink(address)
    }

    it('offers a link where accept holds the star', async () => {
        await open({ accept: ['*'] })
        await press('Ajouter des fichiers')

        expect(isShown('Ajouter un lien')).toBe(true)
    })

    it('offers a link alone where accept holds a link type, its dialog opening at once', async () => {
        await open({ accept: ['link/page'] })

        expect(isShown('Ajouter un lien')).toBe(true)

        await press('Ajouter un lien')

        expect(isShown(ADDRESS)).toBe(true)
    })

    it('offers no link where accept holds contents only', async () => {
        await open({ accept: ['image/*'] })
        await press('Ajouter des fichiers')

        expect(isShown('Ajouter un lien')).toBe(false)
    })

    it('opens the link dialog at once to replace a link, where links are the only way', async () => {
        await open(
            { type: 'file', accept: ['link/page'] },
            undefined,
            [aLink({ type: 'link/page' })],
            'l1'
        )
        await press('Remplacer Doc')

        expect(isShown(ADDRESS)).toBe(true)
    })

    it('closes the window and opens the link dialog, for the link chosen in it', async () => {
        await open({ accept: ['*'] })
        await press('Ajouter des fichiers')
        await press('Ajouter un lien')

        expect(isShown(ADDRESS)).toBe(true)
        expect(isShown('Envoyer des fichiers')).toBe(false)
    })

    it.each(['link/page', 'link/video'])('offers no download of a held %s', async (kind) => {
        await open({ accept: ['*'] }, undefined, [aLink({ type: kind })], ['l1'])

        expect(document.querySelector('a[title="Ouvrir Doc dans un nouvel onglet"]')).not.toBeNull()
        expect(isShown('Télécharger Doc')).toBe(false)
    })

    it('names the link after its host, until the name is typed', async () => {
        await open({ accept: ['*'] })
        await addLinkFromWindow('https://example.com/doc')

        expect(typed(NAME)).toBe('example.com')
        await type(NAME, 'Doc')
        await type(ADDRESS, 'https://other.org/x')

        expect(typed(NAME)).toBe('Doc')
    })

    it('sends the address and the name, and adds the link chosen', async () => {
        const { changes } = await open({ accept: ['*'] }, ({ method }) =>
            method === 'POST' ? jsonResponse({ item: aLink() }, 201) : undefined
        )
        await addLinkFromWindow('https://example.com/doc')
        await press('Ajouter ce lien')

        expect(changes()).toEqual([
            {
                method: 'POST',
                url: '/api/files/links',
                body: { url: 'https://example.com/doc', name: 'example.com' }
            }
        ])
        expect(isShown(ADDRESS)).toBe(false)
        expect(screenText()).toContain('Doc')
    })

    it('shows a problem of the address beneath it, the dialog staying open', async () => {
        await open({ accept: ['*'] }, ({ method }) =>
            method === 'POST'
                ? jsonResponse(
                      {
                          code: 'invalid',
                          params: { problems: [{ path: 'url', code: 'required' }] }
                      },
                      400
                  )
                : undefined
        )
        await addLinkFromWindow('https://example.com/doc')
        await press('Ajouter ce lien')

        expect(isShown(ADDRESS)).toBe(true)
        expect(dialog()?.textContent).toContain('Obligatoire.')
    })

    it('refuses a link of a type accept does not take, and names the kinds taken', async () => {
        const { changes } = await open({ accept: ['link/image'] }, ({ method }) =>
            method === 'POST' ? jsonResponse({ item: aLink() }, 201) : undefined
        )
        await addLink('https://example.com/doc')
        await press('Ajouter ce lien')

        expect(changes()).toHaveLength(1)
        expect(isShown(ADDRESS)).toBe(true)
        expect(dialog()?.textContent).toContain('Types de fichiers acceptés')
        expect(screenText()).not.toContain('Doc')
    })

    it('shows a type refused by the server beneath the address', async () => {
        await open({ accept: ['link/image'] }, ({ method }) =>
            method === 'POST'
                ? jsonResponse(
                      {
                          code: 'invalid',
                          params: {
                              problems: [
                                  {
                                      path: 'type',
                                      code: 'accept',
                                      params: { accept: ['link/image'] }
                                  }
                              ]
                          }
                      },
                      400
                  )
                : undefined
        )
        await addLink('https://example.com/doc')
        await press('Ajouter ce lien')

        expect(dialog()?.textContent).toContain('Types de fichiers acceptés')
    })

    it('says the field takes no link, for a save refused on accept without its kinds', async () => {
        await open(
            { accept: ['*'] },
            ({ method }) =>
                method === 'PATCH'
                    ? jsonResponse(
                          {
                              code: 'invalid',
                              params: { problems: [{ path: 'pics', code: 'accept' }] }
                          },
                          400
                      )
                    : undefined,
            [aFile(), aFile({ id: 'p1', name: 'doc.pdf', type: 'application/pdf' })],
            ['f1', 'p1']
        )
        await press('Retirer photo.jpg')
        await press('Enregistrer')

        expect(screenText()).toContain('Ce champ ne prend pas les liens.')
    })
})
