// What is chosen of each column of a file, and the request it gives.
import type { FileColumn } from '@/api/dataFiles'
import { SHAPES, type FieldType, type Shape } from '@/api/schema'
import type { CopyField, CopyReport, CopyRequest } from '@/api/tableCopy'
import { freeName } from '@/views/tables/freeName'
import { takes } from '@/views/tables/properties'

export interface ColumnDraft {
    column: FileColumn
    taken: boolean
    name: string
    type: FieldType
    required: boolean
    unique: boolean
    shape: Shape
    // Until then, the most frequent shape of the column is proposed.
    shapeChosen: boolean
    srid: string
}

export interface CopyDraft {
    name: string
    columns: ColumnDraft[]
}

// The columns every record has (spec/engine.md).
const RESERVED = ['id', 'created_at', 'updated_at']
// Room is left for the number that tells two names apart.
const MAX_LETTERS = 56

const LIGATURES: Record<string, string> = { œ: 'oe', æ: 'ae', ß: 'ss' }

// In the letters a name takes: unaccented lowercase, digits and _, a letter first.
export const nameFrom = (text: string, fallback: string): string => {
    const letters = text
        .toLowerCase()
        .replace(/[œæß]/g, (letter) => LIGATURES[letter] ?? letter)
        .normalize('NFD')
        .replace(/\p{M}/gu, '')
        .replace(/[^a-z0-9]+/g, '_')
        .replace(/^_+/, '')
    const started = /^[0-9]/.test(letters) ? `${fallback}_${letters}` : letters
    return started.slice(0, MAX_LETTERS).replace(/_+$/, '') || fallback
}

const tellsProjection = (column: FileColumn) => typeof column.srid === 'number'

export const proposedDraft = (
    fileName: string,
    columns: FileColumn[],
    tables: string[]
): CopyDraft => {
    const taken = [...RESERVED]
    const lines = columns.map((column): ColumnDraft => {
        const name = freeName(nameFrom(column.name, 'champ'), taken)
        taken.push(name)
        return {
            column,
            taken: true,
            name,
            type: column.type,
            required: false,
            unique: false,
            shape: 'point',
            shapeChosen: false,
            srid: tellsProjection(column) ? String(column.srid) : ''
        }
    })
    const stem = fileName.replace(/\.[^.]*$/, '')
    return { name: freeName(nameFrom(stem, 'table'), tables), columns: lines }
}

export const takenColumns = ({ columns }: CopyDraft): ColumnDraft[] =>
    columns.filter((line) => line.taken)

const fieldOf = (line: ColumnDraft): CopyField => {
    const { column, name, type, required, unique, shape, srid } = line
    const code = Number(srid)
    return {
        column: column.name,
        name,
        type,
        required: required && takes(type, 'required'),
        unique: unique && takes(type, 'unique'),
        ...(takes(type, 'shape') && { shape }),
        ...(takes(type, 'srid') &&
            !tellsProjection(column) &&
            Number.isInteger(code) &&
            code > 0 && { srid: code })
    }
}

export const copyRequest = (draft: CopyDraft, version: number, layer?: string): CopyRequest => ({
    version,
    ...(layer !== undefined && { layer }),
    name: draft.name,
    fields: takenColumns(draft).map(fieldOf)
})

// The most frequent shape of each geometry column, unless one was chosen.
export const proposeShapes = (draft: CopyDraft, shapes: CopyReport['shapes']) => {
    for (const line of draft.columns) {
        const counts = shapes[line.column.name]
        if (line.shapeChosen || !counts) continue
        const count = (shape: Shape) => counts[shape] ?? 0
        const most = SHAPES.reduce((best, shape) => (count(shape) > count(best) ? shape : best))
        if (count(most) > 0) line.shape = most
    }
}
