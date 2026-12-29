import type { RecordData } from '@/api/records'
import type { FieldDefinition, Schema } from '@/api/schema'
import { jsonResponse } from './fixtures'
import { makeSchema, makeTable, openPage, serveSchema, type Asked } from './server'

export type FileAnswer = (asked: Asked) => Response | Promise<Response> | undefined

export const aFile = (given: RecordData = {}): RecordData => {
    const file = {
        id: 'f1',
        _version: 1,
        name: 'photo.jpg',
        type: 'image/jpeg',
        size: 1024,
        digest: 'd1',
        private: false,
        ...given
    }
    return { url: `/api/files/${file.id}?v=${file.digest}`, ...file }
}

export const aLink = (given: RecordData = {}): RecordData =>
    aFile({
        id: 'l1',
        name: 'Doc',
        type: 'link/page',
        size: null,
        digest: null,
        url: 'https://example.com/doc',
        ...given
    })

export const fileSchema = (field: Partial<FieldDefinition> = {}): Schema =>
    makeSchema({
        items: makeTable({
            fields: [
                { name: 'title', type: 'text' },
                { name: 'pics', type: 'files', ...field }
            ]
        })
    })

export const openFileRecord = async (
    field: Partial<FieldDefinition>,
    files: RecordData[],
    value: string | string[],
    answer: FileAnswer = () => undefined
) => {
    const included = { _files: Object.fromEntries(files.map((file) => [file.id, file])) }
    const read = ({ method, url }: Asked) =>
        method === 'GET' && url.startsWith('/api/table/items/')
            ? jsonResponse({ item: { id: 'a', _version: 1, title: 'one', pics: value }, included })
            : undefined
    const server = serveSchema(fileSchema(field), (asked) => answer(asked) ?? read(asked))
    const { router, wrapper } = await openPage('/records/items/a')
    return { ...server, router, wrapper }
}
