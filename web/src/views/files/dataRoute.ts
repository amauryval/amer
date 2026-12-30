// The address of the rows of a file: it carries where one came from.
import type { LocationQuery, LocationQueryRaw, RouteLocationRaw, Router } from 'vue-router'
import { mapParams } from '@/views/records/mapAddress'

export const dataRoute = (id: string, from: string): RouteLocationRaw => ({
    name: 'file-data',
    params: { id },
    query: { from }
})

// Only a page of the administration is gone back to; the records otherwise.
export const wayBack = (router: Router, from: LocationQuery[string]): RouteLocationRaw => {
    const records = { name: 'records' }
    if (typeof from !== 'string' || !from.startsWith('/') || from.startsWith('//')) return records
    const { name } = router.resolve(from)
    return name === 'not-found' || name === 'file-data' || !name ? records : from
}

// What the address says besides the list of the rows.
export const dataParams = (query: LocationQuery): LocationQueryRaw => ({
    ...mapParams(query),
    ...(query.from !== undefined && { from: query.from })
})
