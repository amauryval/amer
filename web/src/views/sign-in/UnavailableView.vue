<script setup lang="ts">
import { RotateCw } from '@lucide/vue'
import { computed } from 'vue'
import AlertMessage from '@/components/AlertMessage.vue'
import IconButton from '@/components/IconButton.vue'
import { errorText, t } from '@/i18n/text'

const props = defineProps<{ code: string }>()
const emit = defineEmits<{ retry: [] }>()

const message = computed(() =>
    props.code === 'unavailable' ? t('auth.unavailable') : errorText(props.code)
)
</script>

<template>
    <AlertMessage type="error" :message="message">
        <IconButton
            tone="plain"
            named
            :icon="RotateCw"
            :label="t('common.retry')"
            @click="emit('retry')"
        />
    </AlertMessage>
</template>
