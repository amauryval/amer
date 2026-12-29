import { ref } from 'vue'

export function useFileDrop(accepting: () => boolean, drop: (files: File[]) => void) {
    const over = ref(false)

    const dragged = (event: DragEvent) => {
        if (!event.dataTransfer?.types.includes('Files')) return
        // Even when refused: the browser would leave the page to open the file.
        event.preventDefault()
        if (accepting()) over.value = true
        else event.dataTransfer.dropEffect = 'none'
    }

    // Passing over a child leaves the field too: only what goes outside it counts.
    const left = ({ currentTarget, relatedTarget }: DragEvent) => {
        const inside =
            currentTarget instanceof Node &&
            relatedTarget instanceof Node &&
            currentTarget.contains(relatedTarget)
        if (!inside) over.value = false
    }

    const dropped = (event: DragEvent) => {
        over.value = false
        const files = [...(event.dataTransfer?.files ?? [])]
        if (files.length === 0) return
        event.preventDefault()
        if (accepting()) drop(files)
    }

    return { over, dragged, left, dropped }
}
