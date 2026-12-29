// The address of each thing served, and an example of a call.
import { tableAddress } from '@/api/records'

export interface Call {
    address: string
    example: string
}

export const tableCall = (origin: string, table: string, sortedOn?: string): Call => {
    const address = `${origin}${tableAddress(table)}`
    const query = sortedOn ? `?${new URLSearchParams({ sort: `-${sortedOn}` }).toString()}` : ''
    return { address, example: `curl '${address}${query}'` }
}

export const functionCall = (origin: string, method: string, path: string): Call => {
    const address = `${origin}${path}`
    const verb = method === 'GET' ? '' : `-X ${method} `
    return { address, example: `curl ${verb}'${address}'` }
}
