import { computed, ref, watch } from 'vue'
import { sendLink, type AmerFile } from '@/api/files'
import { ApiError } from '@/api/http'
import { readProblems, type Problem } from '@/api/problems'
import { takesType } from '@/components/fileKinds'
import { errorText, problemTexts } from '@/i18n/text'
import { hostOf } from './fileTexts'

// The link typed; its name follows the site of the address until it is typed.
export function useNewLink(accept: () => string[] | undefined, added: (file: AmerFile) => void) {
    const url = ref('')
    const name = ref('')
    const busy = ref(false)
    const problems = ref<Problem[]>([])
    const failure = ref('')
    // Tells an answer arriving after the dialog was opened again.
    let opening = 0

    watch(url, (typed, before) => {
        if (name.value === hostOf(before)) name.value = hostOf(typed)
        problems.value = problems.value.filter(({ path }) => path !== 'url')
    })
    watch(name, () => (problems.value = problems.value.filter(({ path }) => path !== 'name')))

    const open = () => {
        opening += 1
        url.value = ''
        name.value = ''
        busy.value = false
        problems.value = []
        failure.value = ''
    }

    const refuse = (error: unknown) => {
        if (!(error instanceof ApiError)) throw error
        const read = error.code === 'invalid' ? readProblems(error.params) : []
        const told = read.map((problem) =>
            problem.path === 'type' ? { ...problem, path: 'url' } : problem
        )
        if (told.length > 0) problems.value = told
        else failure.value = errorText(error.code, error.params)
    }

    const add = async () => {
        const opened = opening
        busy.value = true
        failure.value = ''
        try {
            const file = await sendLink(url.value, name.value)
            if (opened !== opening) return
            if (takesType(accept(), file.type)) added(file)
            else {
                const params = { accept: accept() }
                problems.value = [{ path: 'url', code: 'accept', params }]
            }
        } catch (error) {
            if (opened === opening) refuse(error)
        }
        busy.value = false
    }

    const textsOf = (path: string) =>
        problems.value.filter((problem) => problem.path === path).flatMap(problemTexts)

    return {
        url,
        name,
        busy,
        urlErrors: computed(() => textsOf('url')),
        nameErrors: computed(() => textsOf('name')),
        failure,
        open,
        add
    }
}
