<script setup lang="ts">
import { LogOut } from '@lucide/vue'
import { LOGOUT_URL } from '@/api/session'
import { t } from '@/i18n/text'
import IconButton from './IconButton.vue'

defineProps<{ named?: boolean }>()
</script>

<template>
    <form method="post" :action="LOGOUT_URL" class="shrink-0">
        <IconButton
            tone="plain"
            :named="named"
            type="submit"
            :icon="LogOut"
            :label="t('auth.signOut')"
        />
    </form>
</template>
