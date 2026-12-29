<script setup lang="ts">
import { computed } from 'vue'
import { idOf, type Included, type RecordData } from '@/api/records'
import type { FieldDefinition, Schema } from '@/api/schema'
import FieldErrors from '@/components/form/FieldErrors.vue'
import FormLegend from '@/components/form/FormLegend.vue'
import { t } from '@/i18n/text'
import ChosenList from './ChosenList.vue'
import { relationLabel } from './recordText'
import type { DraftValue } from './recordValues'
import RelationPicker from './RelationPicker.vue'

const props = defineProps<{
    schema: Schema
    field: FieldDefinition
    label: string
    included: Included
    errors: string[]
}>()
const emit = defineEmits<{ learn: [included: Included] }>()
const value = defineModel<DraftValue>({ required: true })

const many = computed(() => props.field.type === 'relations')
const target = computed(() => props.field.table ?? '')
const ids = computed(() => [value.value].flat().filter((id) => id !== ''))
const items = computed(() =>
    ids.value.map((id) => ({
        id,
        label: relationLabel(props.schema, target.value, id, props.included)
    }))
)

const choose = (record: RecordData) => {
    const id = idOf(record)
    emit('learn', { [target.value]: { [id]: record } })
    value.value = many.value ? [...ids.value, id] : id
}

const keep = (kept: string[]) => (value.value = many.value ? kept : (kept[0] ?? ''))
</script>

<template>
    <fieldset class="fieldset w-full min-w-0">
        <FormLegend :text="label" />
        <div
            class="min-w-0 divide-y divide-(--rule) rounded-field border"
            :class="errors.length > 0 ? 'border-error' : 'border-(--edge)'"
        >
            <ChosenList
                :items="items"
                :many="many"
                :unlink-label="t('records.unlink', { name: field.name })"
                @change="keep"
            />
            <div
                class="flex items-start [&_.input]:h-[calc(var(--size)-2px)] [&_.input]:border-0 [&_.input]:bg-transparent"
            >
                <span
                    v-if="items.length === 0"
                    class="flex shrink-0 items-center self-stretch border-r border-(--rule) px-3 text-base-content/55"
                    >{{ t('records.nothing') }}</span
                >
                <RelationPicker
                    class="min-w-0 grow"
                    :name="field.name"
                    :table-name="target"
                    :table="schema.tables[target]"
                    :excluded="many ? ids : []"
                    @choose="choose"
                />
            </div>
        </div>
        <FieldErrors :errors="errors" />
    </fieldset>
</template>
