import { shallowRef } from 'vue'
import { getStatus } from '@/api/status'

// A change made here, not yet in the project's files; null migration when its number is unknown.
// Kept until the admin is loaded again.
const change = shallowRef<{ migration: number | null } | null>(null)

const latestMigration = async (): Promise<number | null> => {
    try {
        const { schema } = await getStatus(new AbortController().signal)
        return schema.migrations.find((migration) => !migration.component)?.number ?? null
    } catch {
        return null
    }
}

const recordChange = async () => {
    change.value = { migration: null }
    change.value = { migration: await latestMigration() }
}

export const useProjectNotice = () => ({ change, recordChange })
