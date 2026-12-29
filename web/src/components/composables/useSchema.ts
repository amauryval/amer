import { getSchema } from '@/api/schema'
import { useRead } from './useRead'

// The schema of the instance.
export function useSchema() {
    const { value: schema, errorCode, loading, read } = useRead(getSchema)
    return { schema, errorCode, loading, read }
}
