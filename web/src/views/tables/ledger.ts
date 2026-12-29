// The columns of the lines of a structure: one line each when the pane is wide, two when not.
export const LEDGER_LINE =
    'grid grid-cols-[1rem_minmax(0,1fr)_auto] items-start gap-x-2 gap-y-1 py-1.5 ' +
    '@xl:grid-cols-[1rem_minmax(0,1fr)_15rem_6rem_5.75rem]'

export const LEDGER_HEAD =
    'hidden gap-x-2 border-b border-(--rule) pb-1 ' +
    '@xl:grid @xl:grid-cols-[1rem_minmax(0,1fr)_15rem_6rem_5.75rem]'

// What stands on a line, beside an input: as high as it.
export const LEDGER_CELL = 'flex min-h-9 items-center pointer-coarse:min-h-11'
