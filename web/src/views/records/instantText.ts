// An instant as a datetime-local input writes it, in the time of the device.
const LOCAL = /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}(:\d{2})?$/

const pad = (value: number, length = 2) => String(value).padStart(length, '0')

const written = (date: Date) =>
    `${pad(date.getFullYear(), 4)}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}` +
    `T${pad(date.getHours())}:${pad(date.getMinutes())}:${pad(date.getSeconds())}`

export const withSeconds = (text: string) => (text.length === 16 ? `${text}:00` : text)

export const localText = (instant: string): string => {
    const date = new Date(instant)
    return Number.isNaN(date.getTime()) ? instant : written(date)
}

// Null when the text is no time of this device, as one skipped by a change of hour.
export const utcText = (local: string): string | null => {
    if (!LOCAL.test(local)) return null
    const date = new Date(withSeconds(local))
    if (Number.isNaN(date.getTime()) || written(date) !== withSeconds(local)) return null
    return date.toISOString()
}
