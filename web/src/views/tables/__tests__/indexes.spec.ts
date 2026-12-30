import type { VueWrapper } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { TableDescription } from '@/api/schema'
import { makeSchema, makeTable, openSchema, press, setChecked } from '@/test/server'

const columnsOffered = () => {
    const legend = [...document.querySelectorAll('legend')].find(
        (found) => found.textContent.trim() === 'Champs de l’index'
    )
    return [...(legend?.parentElement?.querySelectorAll('label') ?? [])].map((label) =>
        label.textContent.trim()
    )
}

describe('the indexes of a table', () => {
    let mounted: VueWrapper | undefined

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
        vi.unstubAllGlobals()
    })

    const open = async (table: Partial<TableDescription> = {}) => {
        const page = await openSchema(
            '/tables/items',
            makeSchema({
                items: makeTable({ fields: [{ name: 'title', type: 'text' }], ...table })
            })
        )
        mounted = page.wrapper
        return page
    }

    it('offer the columns every record has after the fields', async () => {
        await open()
        await press('Ajouter un index')

        expect(columnsOffered()).toEqual(['title', 'id', 'created_at', 'updated_at', '_version'])
    })

    it('do not offer a geometry for an index', async () => {
        await open({
            fields: [
                { name: 'title', type: 'text' },
                { name: 'area', type: 'geometry', shape: 'point', srid: 4326 }
            ]
        })
        await press('Ajouter un index')

        expect(columnsOffered()).toEqual(['title', 'id', 'created_at', 'updated_at', '_version'])
    })

    it('index a column every record has, and send it', async () => {
        const { changes } = await open()
        await press('Ajouter un index')
        await setChecked('id')
        await press('Enregistrer')

        expect(changes().at(-1)?.body).toMatchObject({ indexes: [{ fields: ['id'] }] })
    })
})
