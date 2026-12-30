// The kinds of files a field takes, as accept names them (internal/schema/accept.go).
import { PARQUET_TYPE } from '@/api/dataFiles'

const OFFICE = 'application/vnd.openxmlformats-officedocument.'
const OPEN = 'application/vnd.oasis.opendocument.'

const LINK_FAMILY = 'link/'
const EVERY = '*'

// What a browser cannot tell from a type alone is offered by its extension too.
const EXTENSIONS: Record<string, string> = { [PARQUET_TYPE]: '.parquet' }

export const FILE_KINDS = [
    { key: 'images', link: false, types: ['image/*'] },
    { key: 'videos', link: false, types: ['video/*'] },
    { key: 'sounds', link: false, types: ['audio/*'] },
    { key: 'pdf', link: false, types: ['application/pdf'] },
    {
        key: 'word',
        link: false,
        types: [`${OFFICE}wordprocessingml.document`, 'application/msword']
    },
    {
        key: 'excel',
        link: false,
        types: [`${OFFICE}spreadsheetml.sheet`, 'application/vnd.ms-excel']
    },
    {
        key: 'powerpoint',
        link: false,
        types: [`${OFFICE}presentationml.presentation`, 'application/vnd.ms-powerpoint']
    },
    {
        key: 'libreoffice',
        link: false,
        types: [`${OPEN}text`, `${OPEN}spreadsheet`, `${OPEN}presentation`]
    },
    { key: 'csv', link: false, types: ['text/csv'] },
    { key: 'parquet', link: false, types: [PARQUET_TYPE] },
    { key: 'text', link: false, types: ['text/plain', 'text/markdown'] },
    { key: 'linkVideo', link: true, types: ['link/video'] },
    { key: 'linkImage', link: true, types: ['link/image'] },
    { key: 'linkPage', link: true, types: ['link/page'] }
] as const

export type FileKind = (typeof FILE_KINDS)[number]

// As Field.Takes does: without accept, any content and no link.
export const takesType = (accept: string[] | undefined, type: string): boolean => {
    if (!accept) return !type.startsWith(LINK_FAMILY)
    return accept.some((kind) =>
        kind.endsWith(EVERY) ? type.startsWith(kind.slice(0, -EVERY.length)) : type === kind
    )
}

export const takesLinks = (accept: string[] | undefined): boolean =>
    accept?.some((kind) => kind === EVERY || kind.startsWith(LINK_FAMILY)) ?? false

export const takesContents = (accept: string[] | undefined): boolean =>
    accept?.some((kind) => !kind.startsWith(LINK_FAMILY)) ?? true

// The accept attribute of a file input, when it can narrow the choice.
export const inputAccept = (accept: string[] | undefined): string | undefined => {
    if (!accept || accept.includes(EVERY)) return undefined
    return accept
        .filter((kind) => !kind.startsWith(LINK_FAMILY))
        .flatMap((kind) => [kind, ...(EXTENSIONS[kind] ? [EXTENSIONS[kind]] : [])])
        .join(',')
}

export const holdsKind = (accept: string[], kind: FileKind): boolean =>
    kind.types.every((type) => accept.includes(type))

export const coveringKinds = (accept: string[]): FileKind[] =>
    FILE_KINDS.filter((kind) => holdsKind(accept, kind))

// The types of accept that no whole kind names.
export const uncoveredTypes = (accept: string[]): string[] => {
    const covered: string[] = coveringKinds(accept).flatMap((kind) => [...kind.types])
    return accept.filter((type) => !covered.includes(type))
}
