<script setup lang="ts">
import { computed } from 'vue'
import { Trash2 } from '@lucide/vue'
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

const sentence = computed(() => {
    const { table, type } = field.value
    if (!table) return ''
    const key = type === 'relations' ? 'links.manySentence' : 'links.oneSentence'
    return t(key, { from: props.tableName || t('links.thisTable'), to: table })
})
</script>

<template>
    <li class="rounded-md border border-base-content/10 p-3">
        <div class="flex items-start gap-2">
            <div class="grid min-w-0 flex-1 gap-x-3 sm:grid-cols-3">
                <FormSelect
                    :model-value="field.table"
                    :label="t('links.target')"
                    :options="targets"
                    :errors="texts('table')"
                    @update:model-value="linkTo(field, $event)"
                />
                <FormSelect
                    :model-value="field.type"
                    :label="t('links.count')"
                    :options="counts"
                    @update:model-value="setCount"
                />
                <FormInput
                    v-model="field.name"
                    :label="t('fieldProp.name')"
                    :errors="texts('row')"
                />
            </div>
            <IconButton
                class="mt-7"
                :icon="Trash2"
                :label="t('links.remove')"
                variant="ghost"
                @click="emit('remove')"
            />
        </div>
        <p v-if="sentence" class="py-1 text-sm text-base-content/65">{{ sentence }}</p>
        <FormSelect
            v-model="field.onDelete"
            :label="t('links.onDelete', { name: field.table || t('links.linked') })"
            :options="onDelete"
            :errors="texts('on_delete')"
        />
        <div v-if="field.type === 'relation'" class="flex flex-wrap gap-x-6">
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
        </div>
    </li>
</template>
