import { flushPromises, type VueWrapper } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { FieldDefinition, Schema } from '@/api/schema'
import {
    byLabel,
    makeSchema,
    makeTable,
    openSchema,
    press,
    refusedBy,
    screenText,
    type,
    type Asked
} from '@/test/server'

const WORD = [
    'application/vnd.openxmlformats-officedocument.wordprocessingml.document',
    'application/msword'
]
const NOT_TAKEN = [
    'Valeur par défaut',
    'Format (expression régulière)',
    'Minimum',
    'Maximum',
    'Longueur minimale',
    'Longueur maximale',
    'Valeurs autorisées, une par ligne',
    'À la suppression (ON DELETE)'
]

const filesSchema = (field: Partial<FieldDefinition> = {}): Schema =>
    makeSchema({
        items: makeTable({ fields: [{ name: 'pics', type: 'files', ...field }] })
    })

const labelsShown = () =>
    [...document.querySelectorAll('label')].map((label) => label.textContent.trim())

const checkbox = (label: string) => {
    const found = [...document.querySelectorAll('label')].find(
        (element) => element.textContent.trim() === label
    )
    const input = found?.querySelector('input')
    if (!input) throw new Error(`no checkbox ${label}`)
    return input
}

const tick = async (label: string, checked = true) => {
    const input = checkbox(label)
    input.checked = checked
    input.dispatchEvent(new Event('change'))
    await flushPromises()
}

const sentField = (changes: () => Asked[]) => {
    const body = changes().at(-1)?.body as { fields: Record<string, unknown>[] }
    return body.fields[0]
}

describe('the settings of a file field', () => {
    let mounted: VueWrapper | undefined

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
        vi.unstubAllGlobals()
    })

    const open = async (schema: Schema, answer?: (asked: Asked) => Response | undefined) => {
        const page = await openSchema('/tables/items', schema, answer)
        mounted = page.wrapper
        return page
    }

    const edit = async (schema: Schema, answer?: (asked: Asked) => Response | undefined) => {
        const page = await open(schema, answer)
        await press('Réglages du champ')
        return page
    }

    it('offers the types Fichier and Fichiers', async () => {
        await open(filesSchema())
        const options = [...byLabel('Type').querySelectorAll('option')].map((option) =>
            option.textContent.trim()
        )

        expect(options).toContain('Fichier')
        expect(options).toContain('Fichiers')
    })

    it('shows Obligatoire and Unique for a file', async () => {
        await edit(filesSchema({ type: 'file' }))

        expect(labelsShown()).toContain('Obligatoire')
        expect(labelsShown()).toContain('Unique')
    })

    it('shows neither Obligatoire nor Unique for files', async () => {
        await edit(filesSchema())

        expect(labelsShown()).not.toContain('Obligatoire')
        expect(labelsShown()).not.toContain('Unique')
    })

    it.each(['file', 'files'])('shows none of the properties not taken by a %s', async (kind) => {
        await edit(filesSchema({ type: kind as FieldDefinition['type'] }))

        for (const label of NOT_TAKEN) expect(screenText()).not.toContain(label)
    })

    it('sends no accept for any kind of content', async () => {
        const { changes } = await edit(filesSchema({ accept: ['*'] }))
        await type('Ce champ accepte', 'files')
        await press('Enregistrer')

        expect(sentField(changes)).not.toHaveProperty('accept')
    })

    it('sends the star for contents and links', async () => {
        const { changes } = await edit(filesSchema())
        await type('Ce champ accepte', 'all')
        await press('Enregistrer')

        expect(sentField(changes)).toHaveProperty('accept', ['*'])
    })

    it('sends the types of the kinds ticked, Word giving its two types', async () => {
        const { changes } = await edit(filesSchema())
        await type('Ce champ accepte', 'some')
        await tick('Word')
        await press('Enregistrer')

        expect(sentField(changes)).toHaveProperty('accept', WORD)
    })

    it('shows a type no box covers as a removable line, and keeps it on a save', async () => {
        const { changes } = await edit(filesSchema({ accept: ['application/zip'] }))

        expect(screenText()).toContain('application/zip')
        await tick('Images')
        await press('Enregistrer')

        expect(sentField(changes)).toHaveProperty('accept', ['application/zip', 'image/*'])
    })

    it('adds another type, and removes it', async () => {
        const { changes } = await edit(filesSchema())
        await type('Ce champ accepte', 'some')
        await press('Autre type…')
        await type('Type de fichier', 'model/*')
        await press('Ajouter le type')
        await press('Retirer le type model/*')
        await press('Enregistrer')

        expect(sentField(changes)).toHaveProperty('accept', [])
    })

    it('refuses a type badly written, and a type already accepted', async () => {
        await edit(filesSchema({ accept: ['application/zip'] }))
        await press('Autre type…')
        for (const typed of ['Zip', '*']) {
            await type('Type de fichier', typed)
            await press('Ajouter le type')
            expect(screenText()).toContain(
                'Un type s’écrit type/sous-type, ou type/*, en minuscules.'
            )
        }
        await type('Type de fichier', 'application/zip')
        await press('Ajouter le type')

        expect(screenText()).toContain('Ce type est déjà accepté.')
    })

    it('shows the problem of the choice beneath it', async () => {
        await edit(
            filesSchema(),
            refusedBy([{ path: 'fields.pics.accept', code: 'required', params: {} }])
        )
        await type('Ce champ accepte', 'some')
        await press('Enregistrer')

        expect(screenText()).toContain('Obligatoire.')
    })

    it.each([
        [1, '1 enregistrement contient un fichier que ce champ ne prendrait plus.'],
        [2, '2 enregistrements contiennent un fichier que ce champ ne prendrait plus.']
    ])('tells the %i records holding a file the choice would not take', async (records, text) => {
        await edit(
            filesSchema(),
            refusedBy([
                { path: 'fields.pics', code: 'accept', params: { accept: ['image/*'], records } }
            ])
        )
        await type('Ce champ accepte', 'all')
        await press('Enregistrer')

        expect(screenText()).toContain(text)
    })
})
