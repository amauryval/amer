<script setup lang="ts">
import { computed, ref, useId, watch } from 'vue'
import { idOf, type RecordData } from '@/api/records'
import type { TableDefinition } from '@/api/schema'
import { errorText, t } from '@/i18n/text'
import { labelField, labelOf } from './recordText'
import { useRelationSearch } from './useRelationSearch'

const props = defineProps<{
    name: string
    tableName: string
    table: TableDefinition | undefined
    excluded: string[]
}>()
const emit = defineEmits<{ choose: [record: RecordData] }>()

const { query, isOpen, results, errorCode, type, show, close } = useRelationSearch(
    () => props.tableName,
    () => labelField(props.table)
)

const listId = useId()
const active = ref(-1)
const choices = computed(
    () => results.value?.filter((record) => !props.excluded.includes(idOf(record))) ?? []
)
watch(results, () => (active.value = -1))

const activeId = computed(() =>
    isOpen.value && active.value >= 0 ? `${listId}-${active.value}` : undefined
)

const choose = (record: RecordData) => {
    emit('choose', record)
    close()
}

const move = (step: number) => {
    if (!isOpen.value) return show()
    const count = choices.value.length
    if (count === 0) return
    const from = active.value < 0 && step < 0 ? 0 : active.value
    active.value = (from + step + count) % count
    document.getElementById(`${listId}-${active.value}`)?.scrollIntoView?.({ block: 'nearest' })
}

const onKey = (event: KeyboardEvent) => {
    if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
        event.preventDefault()
        move(event.key === 'ArrowDown' ? 1 : -1)
    } else if (event.key === 'Enter' && isOpen.value) {
        event.preventDefault()
        const chosen = choices.value[active.value]
        if (chosen) choose(chosen)
    } else if (event.key === 'Escape' && isOpen.value) {
        event.preventDefault()
        event.stopPropagation()
        close()
    }
}

const onInput = (event: Event) => {
    if (event.target instanceof HTMLInputElement) type(event.target.value)
}
</script>

<template>
    <div class="flex flex-col gap-1">
        <input
            :value="query"
            class="input input-sm w-full"
            type="text"
            role="combobox"
            autocomplete="off"
            aria-autocomplete="list"
            :aria-label="t('records.search', { name })"
            :placeholder="t('records.search', { name })"
            :aria-expanded="isOpen"
            :aria-controls="listId"
            :aria-activedescendant="activeId"
            @input="onInput"
            @click="show"
            @keydown="onKey"
            @blur="close"
        />
        <ul
            v-show="isOpen && choices.length > 0"
            :id="listId"
            role="listbox"
            :aria-label="t('records.results', { name })"
            class="max-h-60 overflow-y-auto rounded-field border border-(--rule) bg-base-100 p-1 shadow-sm"
            @mousedown.prevent
        >
            <li
                v-for="(record, position) in choices"
                :id="`${listId}-${position}`"
                :key="idOf(record)"
                role="option"
                :aria-selected="position === active"
                class="cursor-pointer truncate rounded-selector px-2 py-1.5 text-sm hover:bg-base-content/8 pointer-coarse:min-h-11 pointer-coarse:py-3"
                :class="{ 'bg-mark/15': position === active }"
                @click="choose(record)"
            >
                {{ labelOf(table, record) }}
            </li>
        </ul>
        <p v-if="isOpen && errorCode" class="text-xs text-error" role="alert">
            {{ errorText(errorCode) }}
        </p>
        <p v-else-if="isOpen && results && choices.length === 0" class="text-xs" role="status">
            {{ t('records.noResult') }}
        </p>
    </div>
</template>
