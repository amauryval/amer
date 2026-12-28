// The addresses of the records of a table: they carry the sort and the conditions of its list.
import type { LocationQuery } from 'vue-router'

export const listRoute = (table: string, query: LocationQuery) => ({
    name: 'records-table',
    params: { table },
    query
})

export const recordRoute = (table: string, id: string, query: LocationQuery) => ({
    name: 'record',
    params: { table, id },
    query
})

export const newRecordRoute = (table: string, query: LocationQuery) => ({
    name: 'record-new',
    params: { table },
    query
})
