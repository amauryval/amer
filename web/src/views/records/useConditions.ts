import { onBeforeUnmount, ref, watch } from 'vue'
import { useRoute, useRouter, type LocationQuery, type LocationQueryRaw } from 'vue-router'
import type { FieldDefinition } from '@/api/schema'
import { mapParams } from './mapAddress'
import { addressOf, fingerprint, readConditions } from './recordAddress'
import {
    emptinessValue,
    encode,
    isValueless,
    newCondition,
    type Condition,
    type Operator
} from './recordConditions'

const DEBOUNCE_MS = 300

type Navigation = 'push' | 'replace'

// The conditions shown, those without a value included; the address says what they ask.
export function useConditions(
    fields: () => FieldDefinition[],
    kept: (query: LocationQuery) => LocationQueryRaw = mapParams
) {
    const route = useRoute()
    const router = useRouter()
    const read = () => readConditions(route.query, fields())
    const conditions = ref<Condition[]>(read())
    const timers = new Map<number, ReturnType<typeof setTimeout>>()

    const stop = (key: number) => clearTimeout(timers.get(key))
    const stopAll = () => timers.forEach(clearTimeout)

    watch(
        () => fingerprint(read()),
        (address) => {
            if (address === fingerprint(conditions.value)) return
            stopAll()
            conditions.value = read()
        }
    )

    const commit = (navigation: Navigation) => {
        const query = addressOf(conditions.value, route.query.sort, kept(route.query))
        void router[navigation]({ query })
    }

    const fieldOf = (name: string) => fields().find((field) => field.name === name)

    const apply = (condition: Condition, navigation: Navigation) => {
        const field = fieldOf(condition.field)
        if (!field) return
        const encoded = encode(field, condition.text)
        condition.wrong = !encoded.ok
        if (!encoded.ok || encoded.value === condition.applied) return
        condition.applied = encoded.value
        commit(navigation)
    }

    // What is chosen applies at once, what is typed once the typing stops.
    const type = (condition: Condition, text: string, chosen: boolean) => {
        stop(condition.key)
        condition.text = text
        condition.wrong = false
        if (chosen) return apply(condition, 'push')
        timers.set(
            condition.key,
            setTimeout(() => apply(condition, 'replace'), DEBOUNCE_MS)
        )
    }

    const setField = (condition: Condition, name: string) => {
        const field = fieldOf(name)
        if (!field) return
        stop(condition.key)
        Object.assign(condition, { ...newCondition(field), key: condition.key })
        commit('push')
    }

    const setOperator = (condition: Condition, operator: Operator) => {
        const field = fieldOf(condition.field)
        if (!field) return
        stop(condition.key)
        condition.operator = operator
        if (isValueless(operator)) condition.text = ''
        const encoded = encode(field, condition.text)
        condition.wrong = !encoded.ok
        condition.applied = emptinessValue(operator) ?? (encoded.ok ? encoded.value : null)
        commit('push')
    }

    const add = () => {
        const [first] = fields()
        if (!first) return
        conditions.value.push(newCondition(first))
        commit('push')
    }

    const remove = (key: number) => {
        stop(key)
        conditions.value = conditions.value.filter((condition) => condition.key !== key)
        commit('push')
    }

    const clear = () => {
        stopAll()
        conditions.value = []
        commit('push')
    }

    onBeforeUnmount(stopAll)

    return { conditions, type, setField, setOperator, add, remove, clear }
}
