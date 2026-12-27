<script setup lang="ts">
import { Menu, PanelLeftClose, PanelLeftOpen } from '@lucide/vue'
import { useRoute } from 'vue-router'
import IconButton from '@/components/IconButton.vue'
import { t } from '@/i18n/text'
import AccountMenu from './AccountMenu.vue'

defineProps<{
    isReduced: boolean
    isDrawerOpen: boolean
    userName: string
    isSimulated: boolean
}>()
const emit = defineEmits<{ togglePanel: []; openMenu: [event: Event] }>()

const route = useRoute()
</script>

<template>
    <header class="glass-panel relative z-30 flex h-14 shrink-0 items-center gap-3 border-b px-3">
        <IconButton
            :icon="Menu"
            :label="t('shell.openMenu')"
            variant="ghost"
            class="shrink-0 sm:hidden"
            aria-controls="sidebar"
            :aria-expanded="isDrawerOpen"
            @click="emit('openMenu', $event)"
        />
        <IconButton
            :icon="isReduced ? PanelLeftOpen : PanelLeftClose"
            :label="t(isReduced ? 'shell.widenPanel' : 'shell.reducePanel')"
            variant="ghost"
            class="hidden shrink-0 sm:inline-flex"
            aria-controls="sidebar"
            :aria-expanded="!isReduced"
            @click="emit('togglePanel')"
        />
        <h1 v-if="route.meta.titleKey" class="min-w-0 truncate text-sm font-medium tracking-tight">
            {{ t(route.meta.titleKey) }}
        </h1>
        <div class="flex-1" />
        <AccountMenu :user-name="userName" :is-simulated="isSimulated" />
    </header>
</template>
