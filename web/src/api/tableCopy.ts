// A table made of a data file (spec/engine-files.md §8.8).
import { fileUrlOf } from './files'
import { sendJson } from './http'
import type { FieldType, Shape } from './schema'

// The job of Amer that copies.
export const TABLE_JOB = '_table'

export interface CopyField {
    column: string
    name: string
    type: FieldType
    required: boolean
    unique: boolean
    shape?: Shape
    // Only when the file tells none.
    srid?: number
}

export interface CopyRequest {
    version: number
    name: string
    fields: CopyField[]
    // Of a file read by layers (spec/engine-files.md §8.9).
    layer?: string
}

export interface CopyExample {
    // The rank in the file, from 1.
    row: number
    value: string | null
}

export interface CopyReason {
    // The name of the field.
    path: string
    code: string
    params?: Record<string, unknown>
    rows: number
    examples: CopyExample[]
}

export interface CopyReport {
    rows: number
    refused: number
    reasons: CopyReason[]
    // By geometry column of the file, how many values are of each shape.
    shapes: Record<string, Partial<Record<Shape, number>>>
}

const tableUrlOf = (id: string) => `${fileUrlOf(id)}/table`

export const checkTableCopy = (
    id: string,
    request: CopyRequest,
    signal?: AbortSignal
): Promise<CopyReport> => sendJson('POST', `${tableUrlOf(id)}/check`, request, signal)

export const makeTable = (id: string, request: CopyRequest, leaveOut: boolean) =>
    sendJson<{ version: number; table: string }>('POST', tableUrlOf(id), {
        ...request,
        ...(leaveOut && { leave_out: true })
    })
