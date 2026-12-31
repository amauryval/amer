<script setup lang="ts">
import { computed } from 'vue'
import { useHelpPanel } from '@/help/useHelpPanel'
import ConfirmModal from '../ConfirmModal.vue'
import ToastContainer from '../ToastContainer.vue'
import AppHeader from './AppHeader.vue'
import AppSidebar from './AppSidebar.vue'
import HelpPanel from './HelpPanel.vue'
import { useDrawer } from './useDrawer'
import { useMediaQuery } from './useMediaQuery'
import { usePanel } from './usePanel'

defineProps<{ userName: string; isSimulated: boolean }>()

const { isOpen, open, close } = useDrawer()
const { isReduced, toggle } = usePanel()

// From here, the screen holds the documentation beside the page: Tailwind's `xl`.
const holdsHelp = useMediaQuery('(min-width: 80rem)')
const { isOpen: helpOpen } = useHelpPanel()
const helpOver = computed(() => !holdsHelp.value)
</script>

<template>
    <AppSidebar :is-open="isOpen" :is-reduced="isReduced" @close="close" />
    <div
        class="flex min-w-0 flex-1 flex-col overflow-hidden"
        :inert="isOpen || (helpOpen && helpOver)"
    >
        <AppHeader
            :is-reduced="isReduced"
            :is-drawer-open="isOpen"
            :user-name="userName"
            :is-simulated="isSimulated"
            @toggle-panel="toggle"
            @open-menu="open"
        />
        <main
            :tabindex="$route.name === 'changelog' ? 0 : undefined"
            class="relative flex-1 overflow-y-auto"
        >
            <RouterView />
        </main>
    </div>
    <HelpPanel :over="helpOver" />
    <ConfirmModal />
    <ToastContainer />
</template>
