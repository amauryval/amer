<script setup lang="ts">
import { Menu, PanelLeftClose, PanelLeftOpen } from '@lucide/vue'
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import IconButton from '@/components/IconButton.vue'
import { t } from '@/i18n/text'
import { openedName } from '@/router'
import AccountMenu from './AccountMenu.vue'
import SearchPalette from './SearchPalette.vue'

defineProps<{
    isReduced: boolean
    isDrawerOpen: boolean
    userName: string
    isSimulated: boolean
}>()
const emit = defineEmits<{ togglePanel: []; openMenu: [event: Event] }>()

const route = useRoute()
const opened = computed(() => openedName(route.params))
</script>

<template>
    <header class="relative z-30 flex h-14 shrink-0 flex-col bg-base-100">
        <div class="flex min-h-0 flex-1 items-center gap-2 px-3">
            <IconButton
                tone="plain"
                :icon="Menu"
                :label="t('shell.openMenu')"
                class="shrink-0 sm:hidden"
                aria-controls="sidebar"
                :aria-expanded="isDrawerOpen"
                @click="emit('openMenu', $event)"
            />
            <IconButton
                tone="plain"
                :icon="isReduced ? PanelLeftOpen : PanelLeftClose"
                :label="t(isReduced ? 'shell.widenPanel' : 'shell.reducePanel')"
                class="hidden shrink-0 sm:inline-flex"
                aria-controls="sidebar"
                :aria-expanded="!isReduced"
                @click="emit('togglePanel')"
            />
            <div class="flex min-w-0 flex-1 items-baseline gap-2">
                <h1
                    v-if="route.meta.titleKey"
                    class="truncate text-[0.9375rem] font-semibold tracking-tight"
                    :class="{ 'max-sm:sr-only': opened }"
                >
                    {{ t(route.meta.titleKey) }}
                </h1>
                <template v-if="opened">
                    <span class="text-base-content/40 max-sm:hidden" aria-hidden="true">/</span>
                    <span class="ident min-w-0 truncate">{{ opened }}</span>
                </template>
            </div>
            <SearchPalette />
            <AccountMenu :user-name="userName" :is-simulated="isSimulated" />
        </div>
        <div class="chart-edge" aria-hidden="true" />
    </header>
</template>
