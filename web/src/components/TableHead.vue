<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { Network } from '@lucide/vue'
import type { Schema } from '@/api/schema'
import { countText, t } from '@/i18n/text'
import { actionHue } from '@/components/iconHues'
import { buttonClasses } from './buttonTone'
import { useScrolled } from './composables/useScrolled'
import { accessOfTable } from './access'
import BackButton from './BackButton.vue'
import SeaMark from './SeaMark.vue'
import TableActionsMenu from './TableActionsMenu.vue'

// The head of a table's three tabs, the menu of the table in it. With actions of the tab, its first line stays in sight while the
// pane scrolls; `bare` is for a host that is no `.pane`.
const props = defineProps<{ name: string; schema: Schema; bare?: boolean; busy?: boolean }>()

const route = useRoute()
const scrolled = useScrolled('line')

const table = computed(() => props.schema.tables[props.name])

const tabs = computed(() => {
    const current = route.name
    const data = current === 'records-table' || current === 'record' || current === 'record-new'
    return [
        { to: 'records-table', label: t('tables.tabData'), active: data },
        { to: 'table', label: t('tables.tabStructure'), active: current === 'table' },
        { to: 'channel-table', label: t('tables.tabChannel'), active: current === 'channel-table' }
    ]
})
</script>

<template>
    <div class="contents">
        <div
            ref="line"
            class="flex shrink-0 flex-wrap items-start gap-y-1"
            :class="{
                'pane-head pb-1': !bare,
                static: !bare && !$slots.actions,
                'border-b-transparent': !bare && !(scrolled && $slots.actions)
            }"
        >
            <div class="flex min-w-0 flex-[1_1_min(100%,20rem)] items-start">
                <div class="shrink-0 *:mr-2"><BackButton /></div>
                <div class="min-w-0">
                    <div class="flex min-w-0 flex-wrap items-center gap-x-1">
                        <h2
                            class="ident min-w-0 wrap-anywhere text-lg font-semibold sm:text-xl"
                            :title="name"
                        >
                            {{ name }}
                        </h2>
                        <RouterLink
                            :class="[buttonClasses('plain', true), 'shrink-0 max-lg:btn-square']"
                            :to="{ name: 'diagram', query: { table: name } }"
                            :title="t('tables.seeInDiagram')"
                            :aria-label="t('tables.seeInDiagram')"
                        >
                            <Network
                                class="h-4.5 w-4.5 shrink-0"
                                :class="actionHue(Network)"
                                aria-hidden="true"
                            />
                            <span class="max-lg:hidden">{{ t('diagram.title') }}</span>
                        </RouterLink>
                    </div>
                    <div
                        class="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-base-content/65"
                    >
                        <template v-if="table">
                            <span>{{ countText('tables.records', table.records) }}</span>
                            <SeaMark :access="accessOfTable(table)" named />
                            <span v-if="table.component">{{
                                t('tables.component', { name: table.component })
                            }}</span>
                        </template>
                        <slot name="badges" />
                    </div>
                </div>
            </div>
            <div
                v-if="$slots.actions || table"
                class="ml-auto flex flex-wrap items-center justify-end gap-1"
            >
                <slot name="actions" />
                <TableActionsMenu
                    v-if="table"
                    :table="name"
                    :component="table.component"
                    :disabled="busy"
                />
            </div>
        </div>
        <nav
            class="flex shrink-0 gap-1 border-b border-(--rule)"
            :aria-label="t('tables.tabs', { name })"
        >
            <RouterLink
                v-for="tab in tabs"
                :key="tab.to"
                :to="{ name: tab.to, params: { table: name } }"
                class="-mb-px flex min-h-11 items-center border-b-2 px-3 text-sm lg:min-h-10"
                :class="
                    tab.active
                        ? 'border-mark font-semibold'
                        : 'border-transparent text-base-content/65 hover:text-base-content'
                "
                :aria-current="tab.active ? 'page' : undefined"
            >
                <!-- The bold label holds its width in every tab: none moves when another is chosen. -->
                <span
                    class="grid justify-items-center after:invisible after:h-0 after:overflow-hidden after:font-semibold after:content-[attr(data-label)]"
                    :data-label="tab.label"
                    >{{ tab.label }}</span
                >
            </RouterLink>
        </nav>
    </div>
</template>
