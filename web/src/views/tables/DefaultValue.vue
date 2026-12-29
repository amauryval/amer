<script setup lang="ts">
import { computed, ref } from 'vue'
import FormInput from '@/components/form/FormInput.vue'
import FormSelect from '@/components/form/FormSelect.vue'
import ValueInput from '@/components/ValueInput.vue'
import { t } from '@/i18n/text'
import { isChoiceDraft, type FieldDraft } from './draft'

const props = defineProps<{ errors: string[]; allowed: string[] }>()
const field = defineModel<FieldDraft>({ required: true })

// An empty text is a value: a plain text says which of the three it wants.
const plainText = computed(() => field.value.type === 'text' && !isChoiceDraft(field.value))

const typing = ref(false)
const kind = computed(() => {
    if (field.value.defaultText !== '' || typing.value) return 'value'
    return field.value.defaultEmpty ? 'empty' : 'none'
})

const kinds = [
    { value: 'none', label: t('fieldProp.noDefault') },
    { value: 'empty', label: t('fieldProp.emptyText') },
    { value: 'value', label: t('fieldProp.someValue') }
]

const choose = (chosen: string) => {
    typing.value = chosen === 'value'
    field.value.defaultEmpty = chosen === 'empty'
    if (chosen !== 'value') field.value.defaultText = ''
}
</script>

<template>
    <div v-if="plainText" class="min-w-0">
        <FormSelect
            :model-value="kind"
            :label="t('fieldProp.default')"
            :options="kinds"
            :errors="kind === 'value' ? [] : errors"
            @update:model-value="choose"
        />
        <FormInput
            v-if="kind === 'value'"
            v-model="field.defaultText"
            :label="t('fieldProp.defaultTyped')"
            hide-label
            :errors="errors"
            @update:model-value="field.defaultEmpty = false"
        />
    </div>
    <ValueInput
        v-else
        v-model="field.defaultText"
        :type="field.type"
        :allowed="props.allowed"
        :label="t('fieldProp.default')"
        :errors="errors"
    />
</template>
