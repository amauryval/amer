<script setup lang="ts">
import { computed } from 'vue'
import { ChevronRight } from '@lucide/vue'
import { RouterLink } from 'vue-router'
import type { Schema } from '@/api/schema'
import { accessOfTable, type Access } from '@/components/access'
import SeaMark from '@/components/SeaMark.vue'
import { formatNumber } from '@/i18n/formats'
import { t } from '@/i18n/text'

const props = defineProps<{ tables: Schema['tables'] }>()

const SHAPES: Access[] = ['public', 'roles', 'closed']

const all = computed(() => Object.values(props.tables))
const served = computed(() => all.value.filter(({ api }) => api).length)
const accesses = computed(() => all.value.map(accessOfTable))
const counted = (access: Access) => accesses.value.filter((one) => one === access).length

const servedText = computed(() =>
    t(
        'state.served',
        { count: formatNumber(served.value), total: formatNumber(all.value.length) },
        served.value
    )
)
const publicText = computed(() =>
    t('state.publicRead', { count: formatNumber(counted('public')) }, counted('public'))
)
</script>

<template>
    <section aria-labelledby="open-title" class="space-y-2">
        <h2 id="open-title" class="eyebrow">{{ t('state.open') }}</h2>
        <RouterLink
            :to="{ name: 'tables' }"
            :title="t('state.seeTables')"
            class="panel flex flex-wrap items-center gap-x-8 gap-y-3 rounded-box px-4 py-4 hover:border-base-content/35 sm:px-5"
        >
            <div class="min-w-0 flex-1 basis-64">
                <p v-if="all.length === 0" class="text-base">{{ t('state.noTables') }}</p>
                <template v-else>
                    <p class="text-lg font-semibold">{{ servedText }}</p>
                    <p class="text-sm text-base-content/65">{{ publicText }}</p>
                </template>
            </div>
            <ul v-if="all.length > 0" class="flex flex-wrap gap-x-6 gap-y-2">
                <li v-for="access in SHAPES" :key="access" class="flex items-center gap-2">
                    <span class="text-2xl font-semibold tabular-nums">{{
                        formatNumber(counted(access))
                    }}</span>
                    <SeaMark :access="access" named />
                </li>
            </ul>
            <ChevronRight
                class="h-4 w-4 shrink-0 text-base-content/50 max-sm:hidden"
                aria-hidden="true"
            />
        </RouterLink>
    </section>
</template>
