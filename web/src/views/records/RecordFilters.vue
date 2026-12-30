<script setup lang="ts">
import { FilterX, ListFilter } from '@lucide/vue'
import type { LocationQuery, LocationQueryRaw } from 'vue-router'
import type { Problem } from '@/api/problems'
import type { FieldDefinition, Schema } from '@/api/schema'
import IconButton from '@/components/IconButton.vue'
import { t } from '@/i18n/text'
import FilterCondition from './FilterCondition.vue'
import { useConditions } from './useConditions'

const props = defineProps<{
    fields: FieldDefinition[]
    problems: Problem[]
    schema?: Schema
    // What the address says besides the list.
    kept?: (query: LocationQuery) => LocationQueryRaw
}>()

const { conditions, type, setField, setOperator, add, remove, clear } = useConditions(
    () => props.fields,
    props.kept
)
</script>

<template>
    <div class="flex shrink-0 flex-col gap-2">
        <div class="flex flex-wrap items-center gap-1">
            <IconButton
                tone="plain"
                named
                class="border border-(--edge)"
                :icon="ListFilter"
                :label="t('filters.add')"
                @click="add"
            />
            <IconButton
                v-if="conditions.length > 0"
                tone="plain"
                :icon="FilterX"
                :label="t('filters.clear')"
                @click="clear"
            />
            <div class="ml-auto flex gap-1">
                <slot />
            </div>
        </div>
        <ul
            v-if="conditions.length > 0"
            class="flex max-h-[40dvh] w-full flex-col divide-y divide-(--rule) overflow-y-auto border-l-2 border-mark pl-2 sm:divide-y-0"
            :aria-label="t('filters.title')"
        >
            <FilterCondition
                v-for="(condition, position) in conditions"
                :key="condition.key"
                :schema="schema"
                :fields="fields"
                :condition="condition"
                :position="position + 1"
                :problems="problems"
                @field="setField(condition, $event)"
                @operator="setOperator(condition, $event)"
                @type="(text, chosen) => type(condition, text, chosen)"
                @remove="remove(condition.key)"
            />
        </ul>
    </div>
</template>
