import { i18n } from './i18n'
import type { MessageKey } from './keys'

export const t = (key: MessageKey, params: Record<string, string | number> = {}): string =>
    i18n.global.t(key, params)

// The message of a code the server sends, or a general one when the catalog does not hold it.
export const errorText = (code: string): string => {
    const key = `error.${code}`
    return i18n.global.te(key) ? i18n.global.t(key) : t('error.unknown')
}
