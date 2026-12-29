<script setup lang="ts">
import { computed, onBeforeUnmount, shallowRef, watch } from 'vue'
import { ApiError } from '@/api/http'
import { idOf, readRecord, type RecordData } from '@/api/records'
import type { FieldDefinition, Schema } from '@/api/schema'
import FieldErrors from '@/components/form/FieldErrors.vue'
import FormLegend from '@/components/form/FormLegend.vue'
import { t } from '@/i18n/text'
import ChosenList from './ChosenList.vue'
import { labelOf } from './recordText'
import RelationPicker from './RelationPicker.vue'

const props = defineProps<{
    schema: Schema
    field: FieldDefinition
    label: string
    // The id of the record pointed at, '' while none is chosen.
    value: string
    errors: string[]
}>()
const emit = defineEmits<{ choose: [id: string] }>()

const tableName = computed(() => props.field.table ?? '')
const table = computed(() => props.schema.tables[tableName.value])
const record = shallowRef<RecordData | null>(null)
let underWay: AbortController | null = null

// The id stands for the record until it is read, and stays when it cannot be.
const readChosen = async (id: string) => {
    underWay?.abort()
    underWay = null
    if (!id || (record.value && idOf(record.value) === id)) return
    const controller = new AbortController()
    underWay = controller
    try {
        const { item } = await readRecord(tableName.value, id, [], controller.signal)
        if (underWay === controller) record.value = item
    } catch (error) {
        if (underWay === controller && !(error instanceof ApiError)) throw error
    }
}

watch(() => props.value, readChosen, { immediate: true })
onBeforeUnmount(() => underWay?.abort())

const items = computed(() => {
    if (!props.value) return []
    const known = record.value && idOf(record.value) === props.value ? record.value : null
    return [{ id: props.value, label: known ? labelOf(table.value, known) : props.value }]
})

const choose = (chosen: RecordData) => {
    record.value = chosen
    emit('choose', idOf(chosen))
}
</script>

<template>
    <fieldset class="fieldset w-full min-w-0">
        <FormLegend :text="label" />
        <ChosenList
            v-if="value"
            class="rounded-field border border-(--edge)"
            :items="items"
            :many="false"
            :unlink-label="t('records.unlink', { name: field.name })"
            @change="emit('choose', '')"
        />
        <RelationPicker
            v-else
            :name="field.name"
            :table-name="tableName"
            :table="table"
            :excluded="[]"
            @choose="choose"
        />
        <FieldErrors :errors="errors" />
    </fieldset>
</template>
