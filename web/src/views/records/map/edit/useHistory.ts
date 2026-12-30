// The steps of a drawing, undone and redone. A text typed, not drawn, is a new start.
import { computed, shallowRef, watch } from 'vue'
import type { Held } from '../../useHeldChanges'

export interface Step {
    text: string
    held: Held[]
}

export interface Value {
    text: () => string
    held: () => Held[]
    write: (step: Step) => void
}

export function useHistory({ text, held, write }: Value, restarted: () => void) {
    const past = shallowRef<Step[]>([])
    const future = shallowRef<Step[]>([])
    let expected = text()

    const put = (step: Step) => {
        expected = step.text
        write(step)
    }

    const current = (): Step => ({ text: text(), held: held() })

    const record = (step: Step) => {
        past.value = [...past.value, current()]
        future.value = []
        put(step)
    }

    const undo = () => {
        const step = past.value.at(-1)
        if (!step) return
        past.value = past.value.slice(0, -1)
        future.value = [...future.value, current()]
        restarted()
        put(step)
    }

    const redo = () => {
        const step = future.value.at(-1)
        if (!step) return
        future.value = future.value.slice(0, -1)
        past.value = [...past.value, current()]
        restarted()
        put(step)
    }

    watch(text, (now) => {
        if (now === expected) return
        expected = now
        past.value = []
        future.value = []
        restarted()
    })

    return {
        record,
        undo,
        redo,
        canUndo: computed(() => past.value.length > 0),
        canRedo: computed(() => future.value.length > 0)
    }
}
