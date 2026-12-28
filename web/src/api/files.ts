// The files the engine keeps: contents, and links to what is elsewhere.
import { getJson, sendContent, sendJson } from './http'
import { listQuery, versionOf, idOf, type ListParams, type RecordData } from './records'

export const FILES_TABLE = '_files'

const REDUCED_TYPES = ['image/jpeg', 'image/png', 'image/webp']
const SMALL_WIDTH = 256
// Above every character: a name starting with a text is under it followed by this one.
const LAST_CHARACTER = '\u{10FFFF}'

export interface AmerFile {
    id: string
    version: number
    name: string
    type: string
    // Null for a link, as its digest.
    size: number | null
    digest: string | null
    private: boolean
    url: string | null
    // As received, kept beside the records that hold it.
    record: RecordData
}

export interface FilePage {
    items: AmerFile[]
    next: string | null
}

export interface FileChanges {
    name?: string
    private?: boolean
    url?: string
}

export const readFile = (record: RecordData): AmerFile => {
    const { name, type, size, digest, url } = record
    return {
        id: idOf(record),
        version: versionOf(record),
        name: typeof name === 'string' ? name : idOf(record),
        type: typeof type === 'string' ? type : '',
        size: typeof size === 'number' ? size : null,
        digest: typeof digest === 'string' ? digest : null,
        private: record.private === true,
        url: typeof url === 'string' ? url : null,
        record
    }
}

const fileUrlOf = (id: string) => `/api/files/${encodeURIComponent(id)}`

interface Answer {
    item: RecordData
}

export const listFiles = async (params: ListParams, signal?: AbortSignal): Promise<FilePage> => {
    const { items, next } = await getJson<{ items: RecordData[]; next: string | null }>(
        `/api/files?${listQuery(params)}`,
        signal
    )
    return { items: items.map(readFile), next }
}

// The latest first, those whose name starts with what is searched.
export const searchFiles = (
    typed: string,
    limit: number,
    cursor?: string,
    signal?: AbortSignal
): Promise<FilePage> => {
    const filters: ListParams['filters'] = typed
        ? [
              { field: 'name', operator: 'gte', value: typed },
              { field: 'name', operator: 'lt', value: typed + LAST_CHARACTER }
          ]
        : []
    return listFiles({ limit, cursor, filters }, signal)
}

// Null when there is no such file any more.
export const findFile = async (id: string): Promise<AmerFile | null> => {
    const { items } = await listFiles({ limit: 1, filters: [{ field: 'id', value: id }] })
    return items[0] ?? null
}

export const uploadFile = async (
    file: File,
    sending: { onProgress: (part: number) => void; signal: AbortSignal }
): Promise<AmerFile> => {
    const query = new URLSearchParams({ name: file.name })
    const { item } = await sendContent<Answer>(`/api/files?${query}`, file, sending)
    return readFile(item)
}

export const sendLink = async (url: string, name: string): Promise<AmerFile> => {
    const { item } = await sendJson<Answer>('POST', '/api/files/links', { url, name })
    return readFile(item)
}

export const changeFile = async (
    id: string,
    version: number,
    changes: FileChanges
): Promise<AmerFile> => {
    const body = { ...changes, _version: version }
    const { item } = await sendJson<Answer>('PATCH', fileUrlOf(id), body)
    return readFile(item)
}

// The address of a content; its digest lets the browser keep it.
export const contentUrl = ({ id, digest }: AmerFile, width?: number): string => {
    const query = new URLSearchParams({ as: 'admin' })
    if (digest) query.set('v', digest)
    if (width) query.set('width', String(width))
    return `${fileUrlOf(id)}?${query}`
}

// The small view of an image the engine can reduce, null for any other file.
export const thumbnailUrl = (file: AmerFile): string | null =>
    file.digest && REDUCED_TYPES.includes(file.type) ? contentUrl(file, SMALL_WIDTH) : null
