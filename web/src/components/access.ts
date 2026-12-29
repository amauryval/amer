// Who may read a table or call a function, as one of the three shapes of the buoys.
import type { FunctionAccess, TableDefinition } from '@/api/schema'

export type Access = 'closed' | 'roles' | 'public'

export const accessOfTable = ({
    api,
    public: rules,
    roles
}: Pick<TableDefinition, 'api' | 'public' | 'roles'>): Access => {
    if (!api) return 'closed'
    if (rules !== null) return 'public'
    return Object.keys(roles).length > 0 ? 'roles' : 'closed'
}

export const accessOfFunction = ({ public: open, users, roles }: FunctionAccess): Access => {
    if (open) return 'public'
    return users || roles.length > 0 ? 'roles' : 'closed'
}
