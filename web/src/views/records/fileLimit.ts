// The largest content the instance keeps, read once.
import { getStatus } from '@/api/status'

let reading: Promise<number | null> | null = null

const read = async (): Promise<number | null> => {
    try {
        const { files } = await getStatus()
        return files?.max_bytes ?? null
    } catch {
        // Unknown, the server still refuses what is too large; asked again next time.
        reading = null
        return null
    }
}

export const maxFileBytes = (): Promise<number | null> => (reading ??= read())
