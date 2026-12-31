// Why a file read by layers could not be read (spec/engine-files.md §8.9).
import { GEOJSON_MAX_BYTES } from '@/api/layers'
import { problemsOf } from '@/api/problems'
import { formatNumber, formatSize } from '@/i18n/formats'
import { problemTexts, t } from '@/i18n/text'
import { dataFailureText } from '@/views/files/dataFailure'

const geoJsonTooLarge = () =>
    t('tableCopy.layers.geoJsonTooLarge', { size: formatSize(GEOJSON_MAX_BYTES) })

export const layerFailureText = (code: string, params: Record<string, unknown> = {}): string => {
    if (code === 'unreadable_data') {
        const reason = params.reason === 'format' ? 'format' : 'content'
        return t(`tableCopy.layers.failure.${reason}`)
    }
    if (code === 'too_long') return t('error.too_long')
    if (code === 'max') return geoJsonTooLarge()
    const problems = problemsOf({ code, params })
    if (problems.length === 0) return dataFailureText(code, params)
    return problems
        .flatMap((problem) => {
            if (problem.code !== 'max') return problemTexts(problem)
            if (problem.path !== 'rows') return [geoJsonTooLarge()]
            const max = formatNumber(Number(problem.params.max))
            return [t('tableCopy.tooManyRows', { max })]
        })
        .join(' ')
}
