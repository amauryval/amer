// What the address says of the view of the APIs: the list or the tree.
import type { LocationQuery, LocationQueryRaw } from 'vue-router'

export type View = 'list' | 'tree'

export const viewOf = (query: LocationQuery): View => (query.view === 'tree' ? 'tree' : 'list')

export const withView = (query: LocationQuery, view: View): LocationQueryRaw => {
    const { view: _former, ...others } = query
    return view === 'tree' ? { ...others, view } : others
}
