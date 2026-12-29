export interface DataColumn {
    id: string
    label: string
    // Its width in pixels until the user chooses one.
    size: number
    sortable?: boolean
    // Aligned at the right, its title too.
    numeric?: boolean
}

export interface Sorted {
    id: string
    direction: 'ascending' | 'descending'
}

export interface PickedColumn {
    id: string
    label: string
}

export interface ColumnPickerState {
    columns: PickedColumn[]
    shown: string[]
    toggle: (id: string) => void
    reset: () => void
}

export interface DataTableHandle {
    picker: ColumnPickerState
}
