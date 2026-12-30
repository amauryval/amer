// The address of the copy of a file sent from the page of the tables: it carries where to go back.
import type { LocationQuery, RouteLocationRaw } from 'vue-router'

const TABLES = 'tables'

export const importedRoute = (id: string): RouteLocationRaw => ({
    name: 'file-table',
    params: { id },
    query: { back: TABLES }
})

export const isImported = (query: LocationQuery): boolean => query.back === TABLES
