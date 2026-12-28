import { ref } from 'vue'
import { changeFile, findFile, type AmerFile, type FileChanges } from '@/api/files'
import { ApiError } from '@/api/http'
import { readProblems } from '@/api/problems'
import { errorText, problemTexts, t } from '@/i18n/text'

const failureText = ({ code, params }: ApiError): string => {
    const problems = code === 'invalid' ? readProblems(params) : []
    return problems.length > 0 ? problems.flatMap(problemTexts).join(' ') : errorText(code, params)
}

// A change of a file, saved at once, apart from the record holding it.
export function useFileChange(file: () => AmerFile, changed: (file: AmerFile) => void) {
    const busy = ref(false)
    const message = ref('')

    // The file has changed or gone meanwhile: it is read again.
    const readAgain = async (id: string) => {
        const current = await findFile(id)
        if (current) changed(current)
        message.value = t(current ? 'files.changed' : 'files.gone')
    }

    const fail = async (error: unknown, id: string) => {
        if (!(error instanceof ApiError)) throw error
        if (error.status !== 404 && error.code !== 'conflict') {
            message.value = failureText(error)
            return
        }
        try {
            await readAgain(id)
        } catch (failure) {
            if (!(failure instanceof ApiError)) throw failure
            message.value = failureText(failure)
        }
    }

    // False when the change was not made.
    const change = async (changes: FileChanges): Promise<boolean> => {
        if (busy.value) return false
        busy.value = true
        message.value = ''
        const { id, version } = file()
        try {
            changed(await changeFile(id, version, changes))
            return true
        } catch (error) {
            await fail(error, id)
            return false
        } finally {
            busy.value = false
        }
    }

    return { busy, message, change }
}
