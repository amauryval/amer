<script setup lang="ts">
import { ref, watch } from 'vue'
import { Check, Undo2 } from '@lucide/vue'
import type { Archive } from '@/api/archives'
import BaseModal from '@/components/BaseModal.vue'
import FormInput from '@/components/form/FormInput.vue'
import IconButton from '@/components/IconButton.vue'
import { t } from '@/i18n/text'

const LABEL_MAX_LENGTH = 100

const props = defineProps<{ archive: Archive | null; busy: boolean }>()
const emit = defineEmits<{ close: []; save: [name: string, label: string] }>()

const label = ref('')

// By name: each read gives the same archive anew, and what is typed stays.
watch(
    () => props.archive?.name,
    () => (label.value = props.archive?.label ?? '')
)

const save = () => {
    if (props.archive && !props.busy) emit('save', props.archive.name, label.value)
}
</script>

<template>
    <BaseModal :is-open="archive !== null" :title="t('archives.keep')" @close="emit('close')">
        <FormInput
            v-model="label"
            :label="t('archives.label')"
            :maxlength="LABEL_MAX_LENGTH"
            @keydown.enter.prevent="save"
        />
        <template #footer>
            <IconButton
                tone="plain"
                named
                :icon="Undo2"
                :label="t('action.cancel')"
                @click="emit('close')"
            />
            <IconButton
                tone="main"
                named
                :icon="Check"
                :label="t('archives.savePin')"
                :disabled="busy"
                @click="save"
            />
        </template>
    </BaseModal>
</template>
