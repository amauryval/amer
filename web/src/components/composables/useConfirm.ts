import { shallowRef } from 'vue'

interface Question {
    message: string
    resolve: (answer: boolean) => void
}

const question = shallowRef<Question | null>(null)

const answer = (value: boolean) => {
    const asked = question.value
    question.value = null
    asked?.resolve(value)
}

// A question asked over another one answers the first no.
const confirmDialog = (message: string): Promise<boolean> => {
    answer(false)
    return new Promise((resolve) => {
        question.value = { message, resolve }
    })
}

export const useConfirm = () => ({ question, confirmDialog, answer })
