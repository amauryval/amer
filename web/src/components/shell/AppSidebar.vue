<script setup lang="ts">
import { nextTick, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { t } from '@/i18n/text'
import BeaconMark from '@/components/BeaconMark.vue'
import { NAV_GROUPS } from '@/router'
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
        data-theme="ink"
        class="fixed inset-y-0 left-0 z-50 flex w-64 shrink-0 flex-col bg-night text-night-content duration-300 ease-in-out sm:visible sm:static sm:z-auto sm:translate-x-0 sm:transition-[width] motion-reduce:transition-none sm:motion-reduce:transition-none"
        :class="[
            isOpen
                ? 'visible translate-x-0 transition-transform'
                : 'invisible -translate-x-full transition-[translate,visibility]',
            isReduced ? 'sm:w-16' : 'sm:w-56'
        ]"
    >
        <div
            class="flex h-14 shrink-0 items-center gap-2.5 px-4"
            :class="{ 'sm:justify-center sm:px-0': isReduced }"
        >
            <BeaconMark class="h-7 w-7 shrink-0" />
            <span
                class="truncate text-lg font-semibold tracking-wide"
                :class="{ 'sm:sr-only': isReduced }"
                >{{ t('app.wordmark') }}</span
            >
        </div>

        <nav
            ref="navigation"
            class="flex-1 space-y-3 overflow-y-auto px-2 py-3"
            :aria-label="t('shell.navigation')"
        >
            <div v-for="group in NAV_GROUPS" :key="group.id" class="space-y-0.5">
                <template v-if="group.labelKey">
                    <p
                        class="px-3 pb-1 text-[0.6875rem] font-medium tracking-wider text-night-muted uppercase"
                        :class="{ 'sm:sr-only': isReduced }"
                    >
                        {{ t(group.labelKey) }}
                    </p>
                    <hr
                        v-if="isReduced"
                        class="mx-2 mb-2 hidden border-night-content/15 sm:block"
                        aria-hidden="true"
                    />
                </template>
                <SidebarEntry
                    v-for="entry in group.entries"
                    :key="entry.name"
                    :label="t(entry.labelKey)"
                    :icon="entry.icon"
                    :hue="entry.hue"
                    :to="{ name: entry.name }"
                    :active="(route.meta.section ?? route.name) === entry.section"
                    :reduced="isReduced"
                    @click="emit('close')"
                />
            </div>
        </nav>

        <SidebarVersion :reduced="isReduced" @click="emit('close')" />
    </aside>
</template>
