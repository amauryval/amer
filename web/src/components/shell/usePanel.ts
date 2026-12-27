import { ref } from 'vue'
import { readStored, writeStored } from './storage'

const PANEL_KEY = 'amer.panel'

// The panel from a tablet up: wide, or reduced to its icons.
export function usePanel() {
    const isReduced = ref(readStored(PANEL_KEY) === 'reduced')

    const toggle = () => {
        isReduced.value = !isReduced.value
        writeStored(PANEL_KEY, isReduced.value ? 'reduced' : 'wide')
    }

    return { isReduced, toggle }
}
