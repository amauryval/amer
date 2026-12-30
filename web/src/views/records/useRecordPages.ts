import { listRecords } from '@/api/records'
import { PAGE_SIZE, usePages } from '@/components/composables/usePages'

export { PAGE_SIZE, type ListAsked, type ShownPage } from '@/components/composables/usePages'

// The pages of the records of a table.
export function useRecordPages(includeOf: (table: string) => string[]) {
    return usePages((table, asked, cursor, signal) =>
        listRecords(
            table,
            { ...asked, limit: PAGE_SIZE, include: includeOf(table), cursor },
            signal
        )
    )
}

export type RecordPages = ReturnType<typeof useRecordPages>
