<script setup lang="ts">
import { computed } from 'vue'
import { KeyRound } from '@lucide/vue'
import FormSelect from '@/components/form/FormSelect.vue'
import { t } from '@/i18n/text'
import { FIELD_HUES } from '@/components/iconHues'
import type { FieldDraft, TableDraft } from './draft'
import { linkTo, OWN_TABLE } from './keyDraft'
import type { Place } from './placement'

const props = defineProps<{
    draft: TableDraft
    texts: (place: Place) => string[]
    tables: string[]
}>()
const field = defineModel<FieldDraft>({ required: true })

const COLUMN = 'id'

const targets = computed(() => {
    const names = [...new Set([...props.tables, field.value.table].filter(Boolean))]
    const name = props.draft.name
    return [
        { value: '', label: t('links.choose') },
        { value: OWN_TABLE, label: name ? t('links.itself', { name }) : t('links.itselfUnnamed') },
        ...names.map((other) => ({ value: other, label: other }))
    ]
})
</script>

<template>
    <div class="min-w-0 rounded-box border border-(--rule) px-3 py-2">
        <p class="eyebrow">{{ t('links.pointsTo') }}</p>
        <FormSelect
            :model-value="field.own ? OWN_TABLE : field.table"
            :label="t('links.target')"
            :caption="t('links.targetShort')"
            :options="targets"
            :errors="texts('table')"
            @update:model-value="linkTo(draft, field, $event)"
        />
        <p class="mt-1 flex min-h-8 items-center gap-2 text-base-content/65">
            <KeyRound
                class="h-3.5 w-3.5 shrink-0"
                :class="FIELD_HUES.relation"
                aria-hidden="true"
            />
            <span class="ident">{{ COLUMN }}</span>
            <span class="text-xs">{{ t('links.primaryKey') }}</span>
        </p>
    </div>
</template>
