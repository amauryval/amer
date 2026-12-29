<script setup lang="ts">
import { computed, watch } from 'vue'
import { Check, Undo2 } from '@lucide/vue'
import type { AmerFile } from '@/api/files'
import AlertMessage from '@/components/AlertMessage.vue'
import BaseModal from '@/components/BaseModal.vue'
import FormInput from '@/components/form/FormInput.vue'
import IconButton from '@/components/IconButton.vue'
import { t } from '@/i18n/text'
import { useNewLink } from './useNewLink'

const props = defineProps<{ isOpen: boolean; accept: string[] | undefined }>()
const emit = defineEmits<{ added: [file: AmerFile]; close: [] }>()

const { url, name, busy, urlErrors, nameErrors, failure, open, add } = useNewLink(
    () => props.accept,
    (file) => emit('added', file)
)

watch(
    () => props.isOpen,
    (opened) => opened && open()
)

const incomplete = computed(() => busy.value || url.value === '' || name.value === '')
const submit = () => {
    if (!incomplete.value) void add()
}
</script>

<template>
    <BaseModal :is-open="isOpen" :title="t('files.addLink')" @close="emit('close')">
        <div class="flex flex-col gap-2" @keydown.enter.prevent="submit">
            <AlertMessage v-if="failure" type="error" :message="failure" />
            <FormInput
                v-model="url"
                type="url"
                :label="t('files.linkAddress')"
                :errors="urlErrors"
            />
            <FormInput v-model="name" :label="t('files.linkName')" :errors="nameErrors" />
        </div>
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
                :label="t('files.confirmLink')"
                :disabled="incomplete"
                @click="submit"
            />
        </template>
    </BaseModal>
</template>
