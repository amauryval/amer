<script setup lang="ts">
import { computed } from 'vue'
import { ListOrdered, Trash2 } from '@lucide/vue'
import type { Problem } from '@/api/problems'
import { useFreshProblems } from '@/components/composables/useFreshProblems'
import FieldErrors from '@/components/form/FieldErrors.vue'
import FormCheckbox from '@/components/form/FormCheckbox.vue'
import IconButton from '@/components/IconButton.vue'
import { problemTexts, t } from '@/i18n/text'
import type { IndexDraft } from './draft'
import { LEDGER_CELL } from './ledger'

const props = defineProps<{
    columns: { value: number | string; label: string }[]
    problems: Problem[]
}>()
const emit = defineEmits<{ remove: [] }>()
const index = defineModel<IndexDraft>({ required: true })

// The columns every record has, after the fields of the table.
const SYSTEM = ['id', 'created_at', 'updated_at', '_version']

const offered = computed(() => [
    ...props.columns.map((column) => ({ ...column, system: false })),
    ...SYSTEM.map((name) => ({ value: name, label: name, system: true }))
])

const order = computed(() =>
    index.value.columns
        .map((column) => offered.value.find((c) => c.value === column)?.label ?? column)
        .join(', ')
)

const fresh = useFreshProblems(
    () => ({ index: props.problems }),
    () => [index.value.columns, index.value.unique]
)
</script>

<template>
    <li class="grid grid-cols-[1rem_minmax(0,1fr)_auto] items-start gap-x-2 py-1.5">
        <span :class="LEDGER_CELL">
            <ListOrdered class="h-3.5 w-3.5 text-base-content/60" aria-hidden="true" />
        </span>
        <div class="min-w-0">
            <fieldset class="flex min-w-0 flex-wrap gap-x-4">
                <legend class="sr-only">{{ t('tables.indexColumns') }}</legend>
                <label
                    v-for="column in offered"
                    :key="column.value"
                    class="label ident min-h-9 cursor-pointer text-sm pointer-coarse:min-h-11"
                    :class="column.system ? 'text-base-content/60' : 'text-base-content'"
                >
                    <input
                        v-model="index.columns"
                        type="checkbox"
                        class="checkbox checkbox-sm"
                        :value="column.value"
                    />
                    {{ column.label }}
                </label>
            </fieldset>
            <p v-if="index.columns.length > 1" class="text-xs text-base-content/65">
                {{ t('tables.indexOrder', { names: order }) }}
            </p>
            <FormCheckbox v-model="index.unique" :label="t('tables.uniqueIndex')" />
            <FieldErrors :errors="fresh('index').flatMap(problemTexts)" />
        </div>
        <IconButton
            tone="remove"
            :icon="Trash2"
            :label="t('tables.removeIndex')"
            @click="emit('remove')"
        />
    </li>
</template>
