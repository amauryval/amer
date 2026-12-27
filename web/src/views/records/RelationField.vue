<script setup lang="ts">
import { computed } from 'vue'
import { ArrowDown, ArrowUp, X } from '@lucide/vue'
import { idOf, type Included, type RecordData } from '@/api/records'
import type { FieldDefinition, Schema } from '@/api/schema'
import FieldErrors from '@/components/form/FieldErrors.vue'
import FormLegend from '@/components/form/FormLegend.vue'
import IconButton from '@/components/IconButton.vue'
import { t } from '@/i18n/text'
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

const remove = (id: string) =>
    (value.value = many.value ? ids.value.filter((other) => other !== id) : '')

const move = (position: number, step: number) => {
    const moved = [...ids.value]
    const [id] = moved.splice(position, 1)
    if (id === undefined) return
    moved.splice(position + step, 0, id)
    value.value = moved
}
</script>

<template>
    <fieldset class="fieldset w-full min-w-0">
        <FormLegend :text="label" />
        <component :is="many ? 'ol' : 'ul'" v-if="items.length > 0" class="flex flex-col gap-1">
            <li v-for="(item, position) in items" :key="item.id" class="flex items-center gap-1">
                <span class="min-w-0 grow truncate text-sm">{{ item.label }}</span>
                <template v-if="many">
                    <IconButton
                        :icon="ArrowUp"
                        :label="t('records.moveUp', { name: item.label })"
                        variant="ghost"
                        :disabled="position === 0"
                        @click="move(position, -1)"
                    />
                    <IconButton
                        :icon="ArrowDown"
                        :label="t('records.moveDown', { name: item.label })"
                        variant="ghost"
                        :disabled="position === items.length - 1"
                        @click="move(position, 1)"
                    />
                </template>
                <IconButton
                    :icon="X"
                    :label="
                        many
                            ? t('records.removeItem', { name: item.label })
                            : t('records.unlink', { name: field.name })
                    "
                    variant="ghost"
                    @click="remove(item.id)"
                />
            </li>
        </component>
        <p v-else class="text-sm text-base-content/65">{{ t('value.none') }}</p>
        <RelationPicker
            :name="field.name"
            :table-name="target"
            :table="schema.tables[target]"
            :excluded="many ? ids : []"
            @choose="choose"
        />
        <FieldErrors :errors="errors" />
    </fieldset>
</template>
