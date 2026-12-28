<script setup lang="ts">
import { computed } from 'vue'
import { Plus } from '@lucide/vue'
import type { Problem } from '@/api/problems'
import type { Schema } from '@/api/schema'
import IconButton from '@/components/IconButton.vue'
import { t } from '@/i18n/text'
import FilterCondition from './FilterCondition.vue'
import { conditionFields } from './recordConditions'
import { useConditions } from './useConditions'

const props = defineProps<{ schema: Schema; table: string; problems: Problem[] }>()

const fields = computed(() => conditionFields(props.schema.tables[props.table]))
const { conditions, type, setField, setOperator, add, remove } = useConditions(() => fields.value)
</script>

<template>
    <div class="flex flex-col items-start gap-2">
        <ul
            v-if="conditions.length > 0"
            class="flex w-full flex-col gap-3 sm:gap-1"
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
        <IconButton tone="create" :icon="Plus" :label="t('filters.add')" @click="add" />
    </div>
</template>
