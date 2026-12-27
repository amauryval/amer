<script setup lang="ts">
import { X } from '@lucide/vue'
import { t } from '@/i18n/text'
import AlertMessage from './AlertMessage.vue'
import { useToast } from './composables/useToast'
import IconButton from './IconButton.vue'

const { toasts, removeToast } = useToast()
</script>

<template>
    <div class="toast toast-end toast-bottom z-100" aria-live="polite">
        <AlertMessage v-for="toast in toasts" :key="toast.id" type="info" :message="toast.message">
            <IconButton
                :icon="X"
                :label="t('action.close')"
                variant="ghost"
                @click="removeToast(toast.id)"
            />
        </AlertMessage>
    </div>
</template>
