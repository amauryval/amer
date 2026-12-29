<script setup lang="ts">
import { computed } from 'vue'
import FieldErrors from '@/components/form/FieldErrors.vue'
import FormInput from '@/components/form/FormInput.vue'
import FormSelect from '@/components/form/FormSelect.vue'
import { t } from '@/i18n/text'
import type { FieldDraft, TableDraft } from './draft'
import { holders, isConverted, isSavedKey } from './keyDraft'
import type { Place } from './placement'

const props = defineProps<{ draft: TableDraft; texts: (place: Place) => string[] }>()
const emit = defineEmits<{ hold: [holder: number | null] }>()
const field = defineModel<FieldDraft>({ required: true })

const NEW = 'new'

const saved = computed(() => isSavedKey(props.draft, field.value))
const converted = computed(() => isConverted(props.draft, field.value))

const options = computed(() => [
    { value: NEW, label: t('links.newField') },
    ...holders(props.draft, field.value).map((one) => ({
        value: String(one.key),
        label: one.name || t('links.unnamed')
    }))
])

const hold = (choice: string) => emit('hold', choice === NEW ? null : Number(choice))
</script>

<template>
    <div class="min-w-0 rounded-box border border-(--rule) px-3 py-2">
        <p class="eyebrow break-all">
            {{ draft.name ? t('links.holder', { table: draft.name }) : t('links.holderUnnamed') }}
        </p>
        <FormSelect
            v-if="!saved"
            :class="{ '[&_select]:ident': converted }"
            :model-value="converted ? String(field.key) : NEW"
            :label="t('links.field')"
            :options="options"
            @update:model-value="hold"
        />
        <FormInput
            v-if="!converted"
            v-model="field.name"
            class="[&_input]:ident"
            :label="t('fieldProp.name')"
            :errors="texts('row')"
        />
        <FieldErrors v-else :errors="texts('row')" />
    </div>
</template>
