<script setup lang="ts">
import { nextTick, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { t } from '@/i18n/text'
import { NAV_ENTRIES } from '@/router'
import SidebarEntry from './SidebarEntry.vue'
import SidebarVersion from './SidebarVersion.vue'

const props = defineProps<{ isOpen: boolean; isReduced: boolean }>()
const emit = defineEmits<{ close: [] }>()

const route = useRoute()
const navigation = ref<HTMLElement | null>(null)

watch(
    () => props.isOpen,
    async (isOpen) => {
        if (!isOpen) return
        await nextTick()
        navigation.value?.querySelector('a')?.focus()
    }
)
</script>

<template>
    <Transition
        enter-active-class="transition-opacity duration-250"
        leave-active-class="transition-opacity duration-250"
        enter-from-class="opacity-0"
        leave-to-class="opacity-0"
    >
        <div
            v-if="isOpen"
            data-testid="backdrop"
            class="fixed inset-0 z-40 bg-black/40 sm:hidden"
            @click="emit('close')"
        />
    </Transition>

    <aside
        id="sidebar"
        class="fixed inset-y-0 left-0 z-50 flex w-64 shrink-0 flex-col border-r border-base-content/10 bg-base-100 duration-300 ease-in-out sm:glass-panel sm:visible sm:static sm:z-auto sm:translate-x-0 sm:transition-[width] motion-reduce:transition-none sm:motion-reduce:transition-none"
        :class="[
            isOpen
                ? 'visible translate-x-0 transition-transform'
                : 'invisible -translate-x-full transition-[translate,visibility]',
            isReduced ? 'sm:w-16' : 'sm:w-56'
        ]"
    >
        <div
            class="flex h-14 shrink-0 items-center gap-3 border-b border-base-content/10 px-4"
            :class="{ 'sm:justify-center sm:px-0': isReduced }"
        >
            <span
                class="grid h-7 w-7 shrink-0 place-items-center rounded-md border border-base-content/14 text-xs font-semibold"
                aria-hidden="true"
            >
                {{ t('app.mark') }}
            </span>
            <span class="eyebrow truncate" :class="{ 'sm:sr-only': isReduced }">{{
                t('app.name')
            }}</span>
        </div>

        <nav
            ref="navigation"
            class="flex-1 space-y-0.5 overflow-y-auto px-2 py-4"
            :aria-label="t('shell.navigation')"
        >
            <SidebarEntry
                v-for="entry in NAV_ENTRIES"
                :key="entry.name"
                :label="t(entry.labelKey)"
                :icon="entry.icon"
                :to="{ name: entry.name }"
                :active="(route.meta.section ?? route.name) === entry.name"
                :reduced="isReduced"
                @click="emit('close')"
            />
        </nav>

        <SidebarVersion :reduced="isReduced" />
    </aside>
</template>
