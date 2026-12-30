<script setup lang="ts">
import { computed, ref } from 'vue'
import { RotateCcw, Save } from '@lucide/vue'
import { CORRECTED_TYPES, type CorrectedType, type FileColumn } from '@/api/dataFiles'
import AlertMessage from '@/components/AlertMessage.vue'
import BaseModal from '@/components/BaseModal.vue'
import FormSelect from '@/components/form/FormSelect.vue'
import IconButton from '@/components/IconButton.vue'
import { countText, t } from '@/i18n/text'
import { titleOf } from './dataColumns'
import { dataFailureText } from './dataFailure'
import { useLostValues } from './useLostValues'

// The type of one column of a CSV: what is lost is said before it is saved.
const props = defineProps<{ id: string; column: FileColumn; saving: boolean; message: string }>()
const emit = defineEmits<{ save: [type: CorrectedType | null]; close: [] }>()

const correctable = (type: string) => CORRECTED_TYPES.find((one) => one === type) ?? null

const chosen = ref(correctable(props.column.type))
const { lost, failure, counting } = useLostValues(props.id, () => props.column, chosen)

const corrected = computed(() => props.column.type !== props.column.found)
const options = CORRECTED_TYPES.map((type) => ({ value: type, label: t(`fieldType.${type}`) }))
const typeText = (type: FileColumn['type']) => t(`fieldType.${type || 'other'}`)

// The type found is kept as no correction.
const save = () => {
    if (chosen.value === null) return
    emit('save', chosen.value === props.column.found ? null : chosen.value)
}
</script>

<template>
    <BaseModal
        is-open
        :title="t('data.typeTitle', { name: titleOf(column.name) })"
        @close="emit('close')"
    >
        <div class="flex flex-col gap-2 text-sm">
            <p>{{ t('data.found', { type: typeText(column.found) }) }}</p>
            <p>{{ t('data.current', { type: typeText(column.type) }) }}</p>
            <FormSelect
                :model-value="chosen ?? ''"
                :label="t('data.newType')"
                :options="options"
                @update:model-value="chosen = correctable($event)"
            />
            <p v-if="counting" role="status">{{ t('data.checking') }}</p>
            <p v-else-if="lost !== null" role="status">{{ countText('data.lost', lost) }}</p>
            <AlertMessage
                v-if="failure"
                type="error"
                :message="dataFailureText(failure.code, failure.params)"
            />
            <AlertMessage v-if="message" type="error" :message="message" />
        </div>
        <template #footer>
            <IconButton
                v-if="corrected"
                tone="plain"
                named
                :icon="RotateCcw"
                :label="t('data.reset')"
                :disabled="saving"
                @click="emit('save', null)"
            />
            <IconButton
                tone="main"
                named
                :icon="Save"
                :label="t('action.save')"
                :disabled="saving || lost === null"
                @click="save"
            />
        </template>
    </BaseModal>
</template>
