// The columns of a layer as those of a data file, which the copy is set on.
import type { FileColumn } from '@/api/dataFiles'
import type { FileLayer } from '@/api/layers'

export const hasGeometry = ({ columns }: FileLayer): boolean =>
    columns.some(({ type }) => type === 'geometry')

export const columnsOf = ({ columns, srid = null }: FileLayer): FileColumn[] =>
    columns.map(({ name, type }) => ({
        name,
        type,
        found: type,
        ...(type === 'geometry' && { srid })
    }))
