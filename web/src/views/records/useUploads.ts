import { computed, onBeforeUnmount, shallowRef } from 'vue'
import { uploadFile, type AmerFile } from '@/api/files'
import { ApiError } from '@/api/http'
import { readProblems } from '@/api/problems'
import { formatSize } from '@/i18n/formats'
import { errorText, problemTexts, t } from '@/i18n/text'
import { maxFileBytes } from './fileLimit'

export interface Upload {
    key: number
    name: string
    // The part sent, from 0 to 1.
    progress: number
    controller: AbortController
}

const tooLargeText = (max: number | null): string =>
    max === null ? t('files.tooLarge') : t('files.tooLargeThan', { size: formatSize(max) })

const reasonOf = (error: unknown, max: number | null): string => {
    if (!(error instanceof ApiError)) return errorText('unknown')
    if (error.code === 'too_large') return tooLargeText(max)
    const problems = error.code === 'invalid' ? readProblems(error.params) : []
    return problems.length > 0
        ? problems.flatMap(problemTexts).join(' ')
        : errorText(error.code, error.params)
}

let lastKey = 0

// The contents being sent, one after the other so that they arrive in the order chosen; those
// left are stopped when their field goes.
export function useUploads(sent: (file: AmerFile) => void) {
    const uploads = shallowRef<Upload[]>([])
    const failures = shallowRef<string[]>([])
    let queue = Promise.resolve()

    const progressed = (key: number, progress: number) =>
        (uploads.value = uploads.value.map((upload) =>
            upload.key === key ? { ...upload, progress } : upload
        ))

    const remove = (key: number) =>
        (uploads.value = uploads.value.filter((upload) => upload.key !== key))

    const fail = (name: string, message: string) =>
        (failures.value = [...failures.value, t('files.failed', { name, message })])

    // Never rejects: a failure does not stop the files that follow.
    const upload = async (file: File, key: number, { signal }: AbortController) => {
        if (signal.aborted) return
        let max: number | null = null
        try {
            max = await maxFileBytes()
            if (signal.aborted) return
            if (max !== null && file.size > max) {
                fail(file.name, tooLargeText(max))
                return
            }
            const kept = await uploadFile(file, {
                onProgress: (part) => progressed(key, part),
                signal
            })
            if (!signal.aborted) sent(kept)
        } catch (error) {
            if (!signal.aborted) fail(file.name, reasonOf(error, max))
        } finally {
            remove(key)
        }
    }

    const send = (files: File[]) => {
        failures.value = []
        for (const file of files) {
            const key = ++lastKey
            const controller = new AbortController()
            uploads.value = [...uploads.value, { key, name: file.name, progress: 0, controller }]
            queue = queue.then(() => upload(file, key, controller))
        }
    }

    const stop = (key: number) => {
        uploads.value.find((upload) => upload.key === key)?.controller.abort()
        remove(key)
    }

    onBeforeUnmount(() => uploads.value.forEach(({ controller }) => controller.abort()))

    const sending = computed(() => uploads.value.length > 0)

    return { uploads, failures, sending, send, stop }
}
