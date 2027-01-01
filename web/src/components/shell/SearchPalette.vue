<script setup lang="ts">
import { nextTick, useId, useTemplateRef, watch } from 'vue'
import { Search, SquareFunction, Table2 } from '@lucide/vue'
import { useDialogFocus } from '@/components/composables/useDialogFocus'
import SeaMark from '@/components/SeaMark.vue'
import { t } from '@/i18n/text'
import { HUE } from '@/components/iconHues'
import { useSearchPalette } from './useSearchPalette'

const { isOpen, query, active, groups, open, close, move, choose } = useSearchPalette()

const panel = useTemplateRef<HTMLElement>('panel')
useDialogFocus(panel, () => isOpen.value)

const listId = useId()
const optionId = (position: number) => `${listId}-${position}`

watch(active, async (position) => {
    await nextTick()
    document.getElementById(optionId(position))?.scrollIntoView?.({ block: 'nearest' })
})

const isMac = /Mac|iP(hone|ad)/.test(navigator.userAgent)
</script>

<template>
    <div class="relative shrink-0">
        <button
            type="button"
            class="btn btn-sm font-normal text-base-content/70 max-xl:btn-square max-xl:btn-ghost xl:w-56 xl:justify-start xl:border-(--rule) xl:bg-base-200"
            :title="t('search.open')"
            :aria-label="t('search.open')"
            aria-keyshortcuts="Control+K Meta+K"
            @click="open"
        >
            <Search class="h-4 w-4 shrink-0" aria-hidden="true" />
            <span class="hidden text-left xl:inline">{{ t('search.open') }}</span>
        </button>
        <kbd
            aria-hidden="true"
            class="kbd kbd-sm pointer-events-none absolute top-1/2 right-3 hidden -translate-y-1/2 font-mono xl:inline-flex"
            >{{ t(isMac ? 'search.shortcutMac' : 'search.shortcut') }}</kbd
        >
    </div>

    <Teleport to="body">
        <div
            v-if="isOpen"
            class="fixed inset-0 z-70 flex items-start justify-center bg-black/45 px-3 pt-[12vh]"
            @click.self="close"
        >
            <div
                ref="panel"
                role="dialog"
                aria-modal="true"
                :aria-label="t('search.open')"
                tabindex="-1"
                class="panel pop-in flex max-h-[70vh] w-full max-w-xl flex-col overflow-hidden rounded-box shadow-2xl"
                @keydown.esc.stop.prevent="close"
            >
                <div data-dialog-body class="flex min-h-0 flex-col">
                    <div class="flex shrink-0 items-center gap-2 border-b border-(--rule) px-4">
                        <Search class="h-4 w-4 shrink-0 text-base-content/60" aria-hidden="true" />
                        <input
                            v-model="query"
                            type="text"
                            role="combobox"
                            autocomplete="off"
                            class="h-12 w-full min-w-0 bg-transparent text-base focus-visible:outline-none"
                            :placeholder="t('search.placeholder')"
                            :aria-label="t('search.label')"
                            aria-expanded="true"
                            aria-autocomplete="list"
                            :aria-controls="listId"
                            :aria-activedescendant="
                                groups.length > 0 ? optionId(active) : undefined
                            "
                            @keydown.down.prevent="move(1)"
                            @keydown.up.prevent="move(-1)"
                            @keydown.enter.prevent="choose()"
                        />
                    </div>
                    <div
                        :id="listId"
                        role="listbox"
                        :aria-label="t('search.results')"
                        class="min-h-0 overflow-y-auto p-2"
                    >
                        <div
                            v-for="group in groups"
                            :key="group.id"
                            role="group"
                            :aria-label="group.title"
                        >
                            <p class="eyebrow px-2 pt-2 pb-1" aria-hidden="true">
                                {{ group.title }}
                            </p>
                            <div
                                v-for="result in group.results"
                                :id="optionId(result.position)"
                                :key="result.position"
                                role="option"
                                :aria-selected="result.position === active"
                                class="flex min-h-9 cursor-pointer items-center gap-3 rounded-field px-2 pointer-coarse:min-h-11"
                                :class="{ 'bg-base-content/8': result.position === active }"
                                @mousemove="active = result.position"
                                @mousedown.prevent
                                @click="choose(result)"
                            >
                                <component
                                    :is="
                                        result.icon ??
                                        (group.id === 'tables' ? Table2 : SquareFunction)
                                    "
                                    class="h-4.5 w-4.5 shrink-0"
                                    :class="
                                        result.hue ?? (group.id === 'tables' ? HUE.sky : HUE.orange)
                                    "
                                    aria-hidden="true"
                                />
                                <span
                                    class="min-w-0 flex-1 truncate"
                                    :class="{ ident: group.id !== 'pages' }"
                                    >{{ result.label }}</span
                                >
                                <span
                                    v-if="result.destination"
                                    class="shrink-0 text-sm text-base-content/75"
                                >
                                    {{ result.destination }}
                                </span>
                                <SeaMark v-if="result.access" :access="result.access" />
                            </div>
                        </div>
                    </div>
                    <p
                        v-if="groups.length === 0"
                        class="px-4 pb-4 text-sm text-base-content/65"
                        role="status"
                    >
                        {{ t('search.none') }}
                    </p>
                </div>
            </div>
        </div>
    </Teleport>
</template>
