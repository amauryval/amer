import { shallowRef } from 'vue'

export interface Toast {
    id: number
    message: string
}

const TOAST_DURATION_MS = 4000

let nextId = 0
const toasts = shallowRef<Toast[]>([])

const removeToast = (id: number) => {
    toasts.value = toasts.value.filter((toast) => toast.id !== id)
}

const pushToast = (message: string) => {
    const id = nextId++
    toasts.value = [...toasts.value, { id, message }]
    setTimeout(() => removeToast(id), TOAST_DURATION_MS)
}

export const useToast = () => ({ toasts, pushToast, removeToast })
