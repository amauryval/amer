<script setup lang="ts">
import { computed } from 'vue'
import { Trash2 } from '@lucide/vue'
import type { Problem } from '@/api/problems'
import { useFreshProblems } from '@/components/composables/useFreshProblems'
import FieldErrors from '@/components/form/FieldErrors.vue'
import FormCheckbox from '@/components/form/FormCheckbox.vue'
import IconButton from '@/components/IconButton.vue'
import { problemTexts, t } from '@/i18n/text'
import type { IndexDraft } from './draft'

const props = defineProps<{
    columns: { value: number | string; label: string }[]
    problems: Problem[]
}>()
const emit = defineEmits<{ remove: [] }>()
const index = defineModel<IndexDraft>({ required: true })

const INSTANTS = ['created_at', 'updated_at']

// Of the columns every record has, the others are offered only to an index that already names them.
const offered = computed(() => {
    const named = index.value.columns.filter((column) => typeof column === 'string')
    const system = [...new Set([...INSTANTS, ...named])]
    return [...props.columns, ...system.map((name) => ({ value: name, label: name }))]
})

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
    <li class="rounded-md border border-base-content/10 p-3">
        <div class="flex items-start justify-between gap-2">
            <fieldset class="flex min-w-0 flex-wrap gap-x-4 gap-y-1">
                <legend class="sr-only">{{ t('tables.indexColumns') }}</legend>
                <label
                    v-for="column in offered"
                    :key="column.value"
                    class="label cursor-pointer text-sm text-base-content"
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
            <IconButton
                :icon="Trash2"
                :label="t('tables.removeIndex')"
                variant="ghost"
                @click="emit('remove')"
            />
        </div>
        <p v-if="index.columns.length > 1" class="text-xs">
            {{ t('tables.indexOrder', { names: order }) }}
        </p>
        <FormCheckbox v-model="index.unique" :label="t('tables.uniqueIndex')" />
        <FieldErrors :errors="fresh('index').flatMap(problemTexts)" />
    </li>
</template>
