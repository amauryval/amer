// Which files the import takes, told before anything is sent.
import { hasDataName, isDataFile } from '@/api/dataFiles'
import type { AmerFile } from '@/api/files'
import { GEOJSON_EXTENSIONS, GEOJSON_MAX_BYTES, LAYER_EXTENSIONS } from '@/api/layers'
import { formatSize } from '@/i18n/formats'
import { t } from '@/i18n/text'

const endsWith = (name: string, extensions: string[]) =>
    extensions.some((extension) => name.toLowerCase().endsWith(extension))

// Why a file is not sent; empty when it is.
export const refusalOfChoice = ({ name, size }: File): string => {
    if (endsWith(name, ['.shp'])) return t('tableCopy.import.bareShapefile')
    if (endsWith(name, GEOJSON_EXTENSIONS) && size > GEOJSON_MAX_BYTES) {
        return t('tableCopy.layers.geoJsonTooLarge', { size: formatSize(GEOJSON_MAX_BYTES) })
    }
    if (hasDataName(name) || endsWith(name, LAYER_EXTENSIONS)) return ''
    return t('tableCopy.import.wrongKind')
}

// The server tells the type from the content, which the name of a CSV or a Parquet may not match;
// what a file of another format holds is told when its layers are read.
export const isImportable = (file: AmerFile): boolean =>
    isDataFile(file) || (file.digest !== null && endsWith(file.name, LAYER_EXTENSIONS))
