<script setup lang="ts">
import AppHeader from './components/shell/AppHeader.vue'
import AppSidebar from './components/shell/AppSidebar.vue'
import { useDrawer } from './components/shell/useDrawer'
import { usePanel } from './components/shell/usePanel'

const { isOpen, open, close } = useDrawer()
const { isReduced, toggle } = usePanel()
</script>

<template>
    <div class="relative flex h-dvh overflow-hidden bg-base-100">
        <div class="app-canvas" aria-hidden="true" />
        <AppSidebar :is-open="isOpen" :is-reduced="isReduced" @close="close" />
        <div class="flex min-w-0 flex-1 flex-col overflow-hidden" :inert="isOpen">
            <AppHeader
                :is-reduced="isReduced"
                :is-drawer-open="isOpen"
                @toggle-panel="toggle"
                @open-menu="open"
            />
            <main class="flex-1 overflow-y-auto">
                <RouterView />
            </main>
        </div>
    </div>
</template>
