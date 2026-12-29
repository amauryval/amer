<script setup lang="ts">
import { onBeforeUnmount } from 'vue'
import { Check, Undo2 } from '@lucide/vue'
import { t } from '@/i18n/text'
import BaseModal from './BaseModal.vue'
import { useConfirm } from './composables/useConfirm'
import IconButton from './IconButton.vue'

const { question, answer } = useConfirm()

onBeforeUnmount(() => answer(false))
</script>

<template>
    <BaseModal :is-open="question !== null" :title="t('confirm.title')" @close="answer(false)">
        <p>{{ question?.message }}</p>
        <template #footer>
            <IconButton
                tone="plain"
                named
                :icon="Undo2"
                :label="t('action.cancel')"
                @click="answer(false)"
            />
            <IconButton
                tone="danger"
                named
                :icon="Check"
                :label="t('action.confirm')"
                @click="answer(true)"
            />
        </template>
    </BaseModal>
</template>
