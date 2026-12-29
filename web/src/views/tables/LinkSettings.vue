<script setup lang="ts">
import { computed, useId } from 'vue'
import { ON_DELETE_CHOICES } from '@/api/schema'
import FormCheckbox from '@/components/form/FormCheckbox.vue'
import FormLegend from '@/components/form/FormLegend.vue'
import FormSelect from '@/components/form/FormSelect.vue'
import { t } from '@/i18n/text'
import type { FieldDraft, TableDraft } from './draft'
import { canBeMany, countKey, isAdded, targetName } from './keyDraft'
import type { Place } from './placement'

const props = defineProps<{ draft: TableDraft; texts: (place: Place) => string[] }>()
const field = defineModel<FieldDraft>({ required: true })

const group = useId()
const reason = useId()
const blocked = useId()

const to = computed(() => targetName(props.draft, field.value))
const many = computed(() => canBeMany(props.draft, field.value))
const isMany = computed(() => field.value.type === 'relations')

const question = computed(() => {
    const table = props.draft.name
    return table ? t('links.count', { table }) : t('links.countUnnamed')
})

const counts = computed(() => [
    {
        many: false,
        disabled: false,
        label: to.value ? t('links.countOne', { to: to.value }) : t('links.countOneOther')
    },
    {
        many: true,
        disabled: !many.value,
        label: to.value ? t('links.countMany', { to: to.value }) : t('links.countManyOther')
    }
])

const MEANINGS = {
    refuse: { named: 'links.refuseMeaning', unnamed: 'links.refuseMeaningUnnamed' },
    empty: { named: 'links.emptyMeaning', unnamed: 'links.emptyMeaningUnnamed' },
    cascade: { named: 'links.cascadeMeaning', unnamed: 'links.cascadeMeaningUnnamed' }
} as const

// What the choice made does, in a whole sentence.
const consequence = computed(() => {
    const table = props.draft.name
    const { named, unnamed } = MEANINGS[field.value.onDelete]
    return table ? t(named, { table }) : t(unnamed)
})

// The engine refuses a required key on records that have none, and emptying a required one.
const added = computed(() => isAdded(props.draft, field.value))
const emptied = computed(() => field.value.onDelete === 'empty')
const required = computed(() => field.value.required && !isMany.value)

const onDelete = computed(() =>
    ON_DELETE_CHOICES.map((choice) => ({
        value: choice,
        label: t(`links.${choice}`),
        disabled: choice === 'empty' && required.value && !emptied.value
    }))
)

const whyNot = computed(() => {
    if (isMany.value) return ''
    if (added.value) return t('links.notRequiredYet')
    if (required.value) return t('links.notEmptied')
    return emptied.value ? t('links.notRequired') : ''
})
</script>

<template>
    <div class="flex flex-col gap-2">
        <fieldset class="fieldset min-w-0">
            <FormLegend :text="question" />
            <label
                v-for="count in counts"
                :key="String(count.many)"
                class="label min-h-8 cursor-pointer text-[0.8125rem] whitespace-normal text-base-content has-disabled:cursor-default has-disabled:text-base-content/50 pointer-coarse:min-h-11"
            >
                <input
                    type="radio"
                    class="radio shrink-0 radio-sm"
                    :name="group"
                    :checked="isMany === count.many"
                    :disabled="count.disabled"
                    :aria-describedby="count.disabled ? reason : undefined"
                    @change="countKey(draft, field, count.many)"
                />
                <span>{{ count.label }}</span>
            </label>
            <p v-if="!many" :id="reason" class="text-xs text-base-content/65">
                {{ t('links.notMany') }}
            </p>
        </fieldset>
        <FormSelect
            v-model="field.onDelete"
            :label="to ? t('links.onDelete', { to }) : t('links.onDeleteOther')"
            :options="onDelete"
            :errors="texts('on_delete')"
        />
        <p class="text-xs text-base-content/65">{{ consequence }}</p>
        <div v-if="!isMany" class="flex flex-wrap gap-x-6">
            <FormCheckbox
                v-model="field.required"
                :disabled="(added || emptied) && !field.required"
                :aria-describedby="whyNot ? blocked : undefined"
                :label="t('links.required')"
                :errors="texts('required')"
            />
            <FormCheckbox
                v-model="field.unique"
                :label="t('links.unique')"
                :errors="texts('unique')"
            />
        </div>
        <p v-if="whyNot" :id="blocked" class="text-xs text-base-content/65">{{ whyNot }}</p>
    </div>
</template>
