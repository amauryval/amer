// The records changed here a moment ago: a tile may still give them as they were, 5 seconds at most.
export const LATE_MS = 6000

interface Change {
    table: string
    id: string
    at: number
}

let changes: Change[] = []

const isLate = ({ at }: Change) => Date.now() - at < LATE_MS

export const noteChange = (table: string, id: string) => {
    const others = changes.filter(
        (change) => isLate(change) && !(change.table === table && change.id === id)
    )
    changes = [...others, { table, id, at: Date.now() }]
}

// The records whose tiles may be late, and how long until none is.
export const recentChanges = (table: string) => {
    const late = changes.filter((change) => change.table === table && isLate(change))
    return {
        ids: late.map(({ id }) => id),
        wait: Math.max(0, ...late.map(({ at }) => at + LATE_MS - Date.now()))
    }
}
