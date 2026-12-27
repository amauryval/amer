<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ChevronDown, ChevronUp, Trash2 } from '@lucide/vue'
import { ON_DELETE_CHOICES } from '@/api/schema'
import FormCheckbox from '@/components/form/FormCheckbox.vue'
import FormInput from '@/components/form/FormInput.vue'
import FormSelect from '@/components/form/FormSelect.vue'
import IconButton from '@/components/IconButton.vue'
import { t } from '@/i18n/text'
import { linkTo, type FieldDraft } from './draft'
import type { FieldProblems } from './placement'
import { useFieldTexts } from './useFieldTexts'

const props = defineProps<{ problems: FieldProblems; tables: string[]; tableName: string }>()
const emit = defineEmits<{ remove: [] }>()
const field = defineModel<FieldDraft>({ required: true })

const texts = useFieldTexts(field, () => props.problems)

const targets = computed(() => {
    const names = [...new Set([...props.tables, field.value.table].filter(Boolean))]
    return [
        { value: '', label: t('links.choose') },
        ...names.map((name) => ({
            value: name,
            label: name === props.tableName ? t('links.itself', { name }) : name
        }))
    ]
})

const counts = [
    { value: 'relation', label: t('links.one') },
    { value: 'relations', label: t('links.many') }
]

const setCount = (count: string) =>
    (field.value.type = count === 'relations' ? 'relations' : 'relation')

const onDelete = ON_DELETE_CHOICES.map((choice) => ({ value: choice, label: t(`links.${choice}`) }))

const isMany = computed(() => field.value.type === 'relations')

const expanded = ref(false)
watch(
    () => props.problems,
    (problems) => {
        if (['on_delete', 'required', 'unique'].some((place) => place in problems)) {
            expanded.value = true
        }
    },
    { immediate: true }
)
</script>

<template>
    <li class="rounded-md border border-base-content/10 p-3">
        <div class="flex flex-wrap items-start gap-2">
            <FormSelect
                class="flex-1 basis-40"
                :model-value="field.table"
                :label="t('links.target')"
                :options="targets"
                :errors="texts('table')"
                @update:model-value="linkTo(field, $event)"
            />
            <FormInput
                v-model="field.name"
                class="flex-1 basis-40"
                :label="t('fieldProp.name')"
                :errors="texts('row')"
            />
            <div class="ml-auto flex items-center gap-1 sm:pt-7">
                <span v-if="isMany" class="badge badge-sm">{{ t('links.manyShort') }}</span>
                <IconButton
                    :icon="expanded ? ChevronUp : ChevronDown"
                    :label="t('links.details')"
                    variant="ghost"
                    :aria-expanded="expanded"
                    @click="expanded = !expanded"
                />
                <IconButton
                    :icon="Trash2"
                    :label="t('links.remove')"
                    variant="ghost"
                    @click="emit('remove')"
                />
            </div>
        </div>
        <div v-if="expanded" class="mt-2 grid gap-x-3 sm:grid-cols-2">
            <FormSelect
                :model-value="field.type"
                :label="t('links.count')"
                :options="counts"
                @update:model-value="setCount"
            />
            <FormSelect
                v-model="field.onDelete"
                :label="t('links.onDelete')"
                :options="onDelete"
                :errors="texts('on_delete')"
            />
            <template v-if="!isMany">
                <FormCheckbox
                    v-model="field.required"
                    :label="t('links.required')"
                    :errors="texts('required')"
                />
                <FormCheckbox
                    v-model="field.unique"
                    :label="t('links.unique')"
                    :errors="texts('unique')"
                />
            </template>
        </div>
    </li>
</template>
