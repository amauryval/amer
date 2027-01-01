<script setup lang="ts">
import SignOutForm from '@/components/SignOutForm.vue'
import { t } from '@/i18n/text'

defineProps<{ userName: string }>()
</script>

<template>
    <p class="max-w-full break-words text-sm text-base-content/70">
        {{ t('auth.signedInAs', { name: userName }) }}
    </p>
    <p class="text-sm">{{ t('auth.notAdministrator') }}</p>
    <SignOutForm named />
</template>
