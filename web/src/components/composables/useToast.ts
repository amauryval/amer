import { shallowRef } from 'vue'

export type ToastType = 'done' | 'failed'

export interface Toast {
    id: number
    message: string
    type: ToastType
}

const TOAST_DURATION_MS = 4000

let nextId = 0
const toasts = shallowRef<Toast[]>([])

const removeToast = (id: number) => {
    toasts.value = toasts.value.filter((toast) => toast.id !== id)
}

const pushToast = (message: string, type: ToastType = 'done') => {
    const id = nextId++
    toasts.value = [...toasts.value, { id, message, type }]
    setTimeout(() => removeToast(id), TOAST_DURATION_MS)
}

export const useToast = () => ({ toasts, pushToast, removeToast })
