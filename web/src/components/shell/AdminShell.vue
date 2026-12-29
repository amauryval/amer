<script setup lang="ts">
import ConfirmModal from '../ConfirmModal.vue'
import ToastContainer from '../ToastContainer.vue'
import AppHeader from './AppHeader.vue'
import AppSidebar from './AppSidebar.vue'
import { useDrawer } from './useDrawer'
import { usePanel } from './usePanel'

defineProps<{ userName: string; isSimulated: boolean }>()

const { isOpen, open, close } = useDrawer()
const { isReduced, toggle } = usePanel()
</script>

<template>
    <AppSidebar :is-open="isOpen" :is-reduced="isReduced" @close="close" />
    <div class="flex min-w-0 flex-1 flex-col overflow-hidden" :inert="isOpen">
        <AppHeader
            :is-reduced="isReduced"
            :is-drawer-open="isOpen"
            :user-name="userName"
            :is-simulated="isSimulated"
            @toggle-panel="toggle"
            @open-menu="open"
        />
        <main class="relative flex-1 overflow-y-auto">
            <RouterView />
        </main>
    </div>
    <ConfirmModal />
    <ToastContainer />
</template>
