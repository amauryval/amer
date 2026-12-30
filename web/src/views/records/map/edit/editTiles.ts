// The other records of the field, by its tiles, without those the editor draws itself.
import type { Map as MapLibreMap } from 'maplibre-gl'
import { tileTemplate } from '@/api/tiles'
import { recentChanges } from '../../recentChanges'
import { drawLayers, filterLayers, loadTiles, type MapContent } from '../geometryLayers'
import { mapColors } from '../mapColors'

export const editTiles = (table: string, field: string) => {
    const recent = recentChanges(table)

    // `drawn` are the ids the editor draws: the record edited and those it changes.
    const contentOf = (drawn: string[]): MapContent => {
        const among = recent.ids.map((value) => ({ field: 'id', operator: 'in' as const, value }))
        return {
            field,
            records: tileTemplate(table, field, []),
            changed: among.length > 0 ? tileTemplate(table, field, among) : null,
            changedIds: recent.ids,
            hidden: drawn,
            selected: []
        }
    }

    return {
        wait: recent.wait,
        load: (map: MapLibreMap) => loadTiles(map, contentOf([])),
        hide: (map: MapLibreMap, drawn: string[]) =>
            filterLayers(map, contentOf(drawn), mapColors()),
        draw: (map: MapLibreMap, drawn: string[]) => drawLayers(map, contentOf(drawn), mapColors())
    }
}
