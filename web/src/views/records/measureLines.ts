// The lines of the panel of a geometry: what it measures, then what it is made of.
import type { Measures } from '@/api/geometry'
import { formatArea, formatDegrees, formatDistance, formatNumber } from '@/i18n/formats'
import { t } from '@/i18n/text'
import type { Counts } from './geometryCounts'

export interface Line {
    label: string
    value: string
}

export const measureLines = ({ position, length, area, perimeter }: Measures): Line[] => {
    const lines: Line[] = []
    if (position) {
        const [longitude, latitude] = position
        lines.push(
            { label: t('map.measures.longitude'), value: formatDegrees(longitude) },
            { label: t('map.measures.latitude'), value: formatDegrees(latitude) }
        )
    }
    if (length !== null) {
        lines.push({ label: t('map.measures.length'), value: formatDistance(length) })
    }
    if (area !== null) lines.push({ label: t('map.measures.area'), value: formatArea(area) })
    if (perimeter !== null) {
        lines.push({ label: t('map.measures.perimeter'), value: formatDistance(perimeter) })
    }
    return lines
}

export const countLines = ({ vertices, parts, holes, objects }: Counts): Line[] => {
    const line = (label: string, count: number) => ({ label, value: formatNumber(count) })
    const lines = [line(t('map.measures.vertices'), vertices)]
    if (parts > 0) lines.push(line(t('map.measures.parts'), parts))
    if (holes > 0) lines.push(line(t('map.measures.holes'), holes))
    if (!objects) return lines
    const kinds = [
        [t('map.measures.points'), objects.point],
        [t('map.measures.lines'), objects.line],
        [t('map.measures.polygons'), objects.polygon]
    ] as const
    return [...lines, ...kinds.filter(([, count]) => count > 0).map((kind) => line(...kind))]
}
