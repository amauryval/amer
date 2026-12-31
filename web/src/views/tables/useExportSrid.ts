// The projection of an export: the one proposed is what the server does without being asked.
import { computed, ref } from 'vue'
import type { ExportFormat } from '@/api/export'
import type { TableDefinition } from '@/api/schema'
import { geometryFields } from '@/views/records/mapAddress'

const WGS84 = '4326'

export function useExportSrid(table: () => TableDefinition, format: () => ExportFormat) {
    const codes = computed(() => [
        ...new Set(geometryFields(table()).map(({ srid }) => String(srid ?? WGS84)))
    ])
    const mixed = computed(() => codes.value.length > 1)
    const proposed = computed(() => (format() === 'geojson' ? WGS84 : (codes.value[0] ?? '')))

    const chosen = ref<string | null>(null)
    const srid = computed({
        get: () => chosen.value ?? proposed.value,
        set: (code: string) => (chosen.value = code.trim())
    })

    // What is sent. Projections that differ are brought to the one shown.
    const sent = computed(() => {
        if (codes.value.length === 0) return undefined
        const asDone = format() === 'geojson' || !mixed.value
        return asDone && srid.value === proposed.value ? undefined : srid.value
    })

    return { srid, sent, mixed }
}
