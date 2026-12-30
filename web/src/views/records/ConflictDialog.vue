<script setup lang="ts">
import { computed } from 'vue'
import { PenLine, RefreshCw } from '@lucide/vue'
import type { Schema } from '@/api/schema'
import BaseModal from '@/components/BaseModal.vue'
import FieldTypeIcon from '@/components/FieldTypeIcon.vue'
import { isChoiceList } from '@/components/fieldKinds'
import IconButton from '@/components/IconButton.vue'
import { t } from '@/i18n/text'
import { readableText } from './recordText'
import { differences, draftOf, sameValue, type DraftValue } from './recordValues'
import type { RecordChange } from './useRecordChange'
import type { RecordForm } from './useRecordForm'

const props = defineProps<{ schema: Schema; form: RecordForm; change: RecordChange }>()

const { draft, record, fields, included } = props.form
const { conflict, keepTyped, takeInPlace, dismiss } = props.change

const rows = computed(() => {
    if (!conflict.value || !draft.value) return []
    const typed = draft.value
    const inPlace = draftOf(fields.value, conflict.value)
    const original = draftOf(fields.value, record.value)
    const isTyped = (name: string) => !sameValue(typed[name], original[name])
    return differences(fields.value, original, typed, inPlace).map((field) => {
        const words = (value: DraftValue | undefined) =>
            readableText(props.schema, field, value ?? '', included.value) ||
            t('records.emptyValue')
        return {
            name: field.name,
            type: field.type,
            choices: isChoiceList(field),
            shape: field.shape,
            inPlace: words(inPlace[field.name]),
            // A field nobody typed in shows what it held before, which keeping does not bring back.
            isTyped: isTyped(field.name),
            before: words(typed[field.name])
        }
    })
})
</script>

<template>
    <BaseModal :is-open="conflict !== null" :title="t('records.conflictTitle')" @close="dismiss">
        <p v-if="rows.length === 0">{{ t('records.conflictNone') }}</p>
        <div
            v-for="row in rows"
            :key="row.name"
            class="border-b border-(--rule) py-2 last:border-b-0"
        >
            <h3 class="mb-1 flex items-center gap-2">
                <FieldTypeIcon :type="row.type" :choices="row.choices" :shape="row.shape" />
                <span class="ident font-medium">{{ row.name }}</span>
            </h3>
            <dl class="grid grid-cols-[auto_1fr] gap-x-3 text-sm">
                <dt class="text-base-content/65">{{ t('records.inPlace') }}</dt>
                <dd class="min-w-0 break-words whitespace-pre-wrap">{{ row.inPlace }}</dd>
                <dt class="text-base-content/65">
                    {{ t(row.isTyped ? 'records.typed' : 'records.before') }}
                </dt>
                <dd class="min-w-0 break-words whitespace-pre-wrap">{{ row.before }}</dd>
            </dl>
        </div>
        <template #footer>
            <IconButton
                tone="plain"
                named
                :icon="RefreshCw"
                :label="t('records.takeInPlace')"
                @click="takeInPlace"
            />
            <IconButton
                tone="main"
                named
                :icon="PenLine"
                :label="t('records.keepTyped')"
                @click="keepTyped"
            />
        </template>
    </BaseModal>
</template>
