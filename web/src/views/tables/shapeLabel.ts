import { GEOJSON_TYPES, type Shape } from '@/api/schema'
import { t } from '@/i18n/text'

// A shape with the GeoJSON types it takes.
export const shapeLabel = (shape: Shape): string =>
    t('geometry.shapeTaking', {
        shape: t(`geometry.shape.${shape}`),
        types: GEOJSON_TYPES[shape].join(', ')
    })
