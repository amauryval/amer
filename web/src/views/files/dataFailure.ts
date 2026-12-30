// Why a data file could not be read.
import { errorText, t } from '@/i18n/text'

export const dataFailureText = (code: string, params: Record<string, unknown> = {}): string => {
    if (code === 'unreadable_data') {
        return t(params.reason === 'format' ? 'data.failure.format' : 'data.failure.content')
    }
    if (code === 'too_long') return t('data.failure.tooLong')
    if (code === 'unavailable') return t('data.failure.unavailable')
    if (code === 'not_found') return t('files.gone')
    return errorText(code, params)
}
