// What a file reads as beside its name.
import type { AmerFile } from '@/api/files'
import { formatSize } from '@/i18n/formats'

export const hostOf = (address: string): string => {
    try {
        return new URL(address).host
    } catch {
        return ''
    }
}

// The site of a link, the size of a content.
export const detailText = ({ url, size }: AmerFile): string => {
    if (url) return hostOf(url)
    return size === null ? '' : formatSize(size)
}
