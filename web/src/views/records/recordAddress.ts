// The sort and the conditions of a list, as the address holds them: the parameters of the API.
import type { LocationQuery, LocationQueryRaw } from 'vue-router'
import { filterParam, type Filter } from '@/api/records'
import type { FieldDefinition, TableDefinition } from '@/api/schema'
import { COMPARABLE } from '@/components/fieldValues'
import {
    conditionFields,
    emptinessValue,
    isReadable,
    isValueless,
    newCondition,
    operatorsOf,
    textOf,
    type Condition,
    type Operator
} from './recordConditions'
import { servedFields } from './recordText'
import type { ListAsked } from './useRecordPages'

const PARAM = /^filter\[([^[\]]*)\](?:\[([^[\]]*)\])?$/

const apiOperator = (operator: Operator): Filter['operator'] => {
    if (isValueless(operator)) return 'null'
    return operator === 'eq' ? undefined : operator
}

const filterOf = ({ field, operator }: Condition, value: string): Filter => ({
    field,
    operator: apiOperator(operator),
    value
})

export const paramOf = (condition: Condition) => filterParam(filterOf(condition, ''))

const operatorRead = (field: FieldDefinition, name: string, value: string) =>
    operatorsOf(field).find((operator) =>
        name === 'null'
            ? emptinessValue(operator) === value
            : !isValueless(operator) && (apiOperator(operator) ?? 'eq') === name
    )

const conditionRead = (field: FieldDefinition, operator: Operator, value: string): Condition => {
    const condition = newCondition(field, operator)
    if (isValueless(operator) || value === '') return condition
    const wrong = !isReadable(field, value)
    return { ...condition, text: textOf(field, value), applied: value, wrong }
}

// What names no field or operator of the table is left out.
export const readConditions = (query: LocationQuery, fields: FieldDefinition[]): Condition[] =>
    Object.entries(query).flatMap(([param, values]) => {
        const [, name, asked = 'eq'] = PARAM.exec(param) ?? []
        const field = fields.find((other) => other.name === name)
        if (!field) return []
        return [values].flat().flatMap((value) => {
            if (typeof value !== 'string') return []
            const operator = operatorRead(field, asked, value)
            return operator ? [conditionRead(field, operator, value)] : []
        })
    })

const appliedOf = (conditions: Condition[]) =>
    conditions.flatMap((condition) =>
        condition.applied === null ? [] : [[paramOf(condition), condition.applied] as const]
    )

// Two lists of conditions of the same fingerprint make the same address, in any order.
export const fingerprint = (conditions: Condition[]): string =>
    JSON.stringify(
        appliedOf(conditions)
            .map((pair) => JSON.stringify(pair))
            .sort()
    )

// `kept` is what the address says besides the list: the view of the records.
export const addressOf = (
    conditions: Condition[],
    sort: LocationQuery[string],
    kept: LocationQueryRaw = {}
) => {
    const filters: Record<string, string[]> = {}
    for (const [param, value] of appliedOf(conditions)) {
        filters[param] = [...(filters[param] ?? []), value]
    }
    const query: LocationQueryRaw = { ...kept, ...(sort && { sort }), ...filters }
    return query
}

const SORTED_SYSTEM = ['created_at', 'updated_at', 'id']

// A key, a file, a list and a structured value have no order one can read.
export const isSortable = ({ type }: FieldDefinition): boolean =>
    type !== 'relation' && COMPARABLE.includes(type)

export const sortKeys = (query: LocationQuery, table: TableDefinition | undefined): string[] => {
    if (typeof query.sort !== 'string') return []
    const names = servedFields(table)
        .filter(isSortable)
        .map((field) => field.name)
    const known = [...names, ...SORTED_SYSTEM]
    return query.sort.split(',').filter((key) => known.includes(key.replace(/^-/, '')))
}

// Ascending, then descending, then none.
export const toggledSort = (
    query: LocationQuery,
    table: TableDefinition | undefined,
    name: string
): LocationQueryRaw => {
    const [current] = sortKeys(query, table)
    const { sort: _former, ...others } = query
    if (current === `-${name}`) return others
    return { ...others, sort: current === name ? `-${name}` : name }
}

export const askedBy = (query: LocationQuery, table: TableDefinition | undefined): ListAsked => {
    const sort = sortKeys(query, table).join(',')
    const filters = readConditions(query, conditionFields(table)).flatMap((condition) =>
        condition.applied === null || condition.wrong
            ? []
            : [filterOf(condition, condition.applied)]
    )
    return { ...(sort && { sort }), filters }
}
