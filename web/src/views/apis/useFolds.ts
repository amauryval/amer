import { ref } from 'vue'

// What was folded or unfolded by hand: the rest is as it comes.
export function useFolds() {
    const chosen = ref(new Map<string, boolean>())

    const isOpen = (id: string, initially: boolean) => chosen.value.get(id) ?? initially
    const toggle = (id: string, initially: boolean) => {
        chosen.value.set(id, !isOpen(id, initially))
    }
    const open = (ids: string[]) => {
        for (const id of ids) chosen.value.set(id, true)
    }

    return { isOpen, toggle, open }
}

export type Folds = ReturnType<typeof useFolds>
