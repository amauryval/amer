// Every address a version of an API answers to, those it allows alone.
import type { Operation } from '@/api/apis'

export interface Addressed {
    name: string
    allows: readonly Operation[]
}

export const METHODS = { read: 'GET', create: 'POST', update: 'PATCH', delete: 'DELETE' } as const

const CALLS = [
    { operation: 'read', action: 'apis.doList', record: false },
    { operation: 'read', action: 'apis.doRead', record: true },
    { operation: 'create', action: 'apis.operation.create', record: false },
    { operation: 'update', action: 'apis.operation.update', record: true },
    { operation: 'delete', action: 'apis.operation.delete', record: true }
] as const

export interface Line {
    method: (typeof METHODS)[Operation]
    action: (typeof CALLS)[number]['action']
    address: string
}

// `root` is the address of the version, the prefix included.
export const tableLines = (root: string, { name, allows }: Addressed): Line[] => {
    const table = `${root}/table/${encodeURIComponent(name)}`
    return CALLS.filter(({ operation }) => allows.includes(operation)).map(
        ({ operation, action, record }) => ({
            method: METHODS[operation],
            action,
            address: record ? `${table}/{id}` : table
        })
    )
}

export const writes = (tables: Addressed[]): boolean =>
    tables.some(({ allows }) => allows.some((one) => one !== 'read'))

export const followable = (tables: Addressed[]): boolean =>
    tables.some(({ allows }) => allows.includes('read'))

export const batchAddress = (root: string) => `${root}/batch`

export const openapiAddress = (root: string) => `${root}/openapi.json`
