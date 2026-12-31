// The action asked of a table by its menu, taken by the page that makes it.
import { shallowRef } from 'vue'

export type TableAction = 'export' | 'rename' | 'duplicate' | 'remove'

interface Asked {
    action: TableAction
    table: string
}

const asked = shallowRef<Asked | null>(null)

const ask = (action: TableAction, table: string) => {
    asked.value = { action, table }
}

export const useTableActions = () => ({ asked, ask })
