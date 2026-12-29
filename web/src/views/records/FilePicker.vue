<script setup lang="ts">
import type { AmerFile } from '@/api/files'
import BaseModal from '@/components/BaseModal.vue'
import { t } from '@/i18n/text'
import FileLibrary from './FileLibrary.vue'

defineProps<{
    isOpen: boolean
    accept: string[] | undefined
    excluded: string[]
}>()
const emit = defineEmits<{ choose: [file: AmerFile]; close: [] }>()
</script>

<template>
    <BaseModal :is-open="isOpen" :title="t('files.pickerTitle')" @close="emit('close')">
        <FileLibrary :accept="accept" :excluded="excluded" @choose="emit('choose', $event)" />
    </BaseModal>
</template>
