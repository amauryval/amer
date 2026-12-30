<script setup lang="ts">
import { computed, useId } from 'vue'
import FieldErrors from '@/components/form/FieldErrors.vue'
import FormLegend from '@/components/form/FormLegend.vue'
import { t } from '@/i18n/text'
import { BACKGROUNDS, type Background } from './settingsDraft'

const props = defineProps<{ background: Background; address: string; errors: string[] }>()
const emit = defineEmits<{
    'update:background': [value: Background]
    'update:address': [value: string]
}>()

const hintId = useId()
const addressHintId = useId()
const errorsId = useId()

const describedBy = computed(() =>
    [addressHintId, hintId, ...(props.errors.length > 0 ? [errorsId] : [])].join(' ')
)

const choose = (event: Event) => {
    if (!(event.target instanceof HTMLSelectElement)) return
    const { value } = event.target
    const chosen = BACKGROUNDS.find((one) => one === value)
    if (chosen) emit('update:background', chosen)
}

const type = (event: Event) => {
    if (event.target instanceof HTMLInputElement) emit('update:address', event.target.value)
}
</script>

<template>
    <fieldset class="fieldset w-full min-w-0">
        <FormLegend :text="t('settings.background')" />
        <select
            class="select w-56 max-w-full select-sm"
            :aria-label="t('settings.background')"
            :aria-describedby="hintId"
            :value="background"
            @change="choose"
        >
            <option v-for="one in BACKGROUNDS" :key="one" :value="one">
                {{ t(`settings.backgrounds.${one}`) }}
            </option>
        </select>
        <template v-if="background === 'other'">
            <input
                class="input w-full ident input-sm"
                :class="{ 'input-error': errors.length > 0 }"
                type="url"
                autocomplete="off"
                :value="address"
                :aria-label="t('settings.backgroundAddress')"
                :aria-invalid="errors.length > 0"
                :aria-describedby="describedBy"
                @input="type"
            />
            <p :id="addressHintId" class="text-xs text-base-content/65">
                {{ t('settings.backgroundAddressHint') }}
            </p>
        </template>
        <p :id="hintId" class="text-xs text-base-content/65">{{ t('settings.backgroundHint') }}</p>
        <FieldErrors :id="errorsId" :errors="errors" />
    </fieldset>
</template>
