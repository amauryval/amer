<script setup lang="ts">
import { computed, onBeforeUnmount, ref, shallowRef, watch } from 'vue'
import { Paperclip } from '@lucide/vue'
import { findFile, type AmerFile } from '@/api/files'
import { ApiError } from '@/api/http'
import FieldErrors from '@/components/form/FieldErrors.vue'
import FormLegend from '@/components/form/FormLegend.vue'
import IconButton from '@/components/IconButton.vue'
import { t } from '@/i18n/text'
import FilePicker from '@/views/records/FilePicker.vue'

defineProps<{
    label: string
    caption: string
    accept: string[] | undefined
    errors: string[]
}>()
// The id of the file, '' while none is chosen.
const value = defineModel<string>({ required: true })

const picking = ref(false)
const file = shallowRef<AmerFile | null>(null)
let gone = false

// The id stands for the file until it is read, and stays when it cannot be.
watch(
    value,
    async (id) => {
        if (!id || file.value?.id === id) return
        try {
            const found = await findFile(id)
            if (!gone && value.value === id) file.value = found
        } catch (error) {
            if (!(error instanceof ApiError)) throw error
        }
    },
    { immediate: true }
)
onBeforeUnmount(() => (gone = true))

const name = computed(() => (file.value?.id === value.value ? file.value.name : value.value))

const choose = (chosen: AmerFile) => {
    file.value = chosen
    value.value = chosen.id
    picking.value = false
}
</script>

<template>
    <fieldset class="fieldset w-full min-w-0" :aria-label="label">
        <FormLegend :text="caption" />
        <IconButton
            tone="plain"
            named
            class="justify-self-start"
            :icon="Paperclip"
            :label="value ? name : t('channels.chooseFile')"
            @click="picking = true"
        />
        <FieldErrors :errors="errors" />
        <FilePicker
            :is-open="picking"
            :accept="accept"
            :excluded="[]"
            @choose="choose"
            @close="picking = false"
        />
    </fieldset>
</template>
