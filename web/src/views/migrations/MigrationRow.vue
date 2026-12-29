<script setup lang="ts">
import { computed } from 'vue'
import { Combine, FileText, TriangleAlert } from '@lucide/vue'
import type { Migration } from '@/api/migrations'
import IconButton from '@/components/IconButton.vue'
import SeaMark from '@/components/SeaMark.vue'
import { formatDate } from '@/i18n/formats'
import { t } from '@/i18n/text'
import MigrationDownload from './MigrationDownload.vue'
import { isWaiting, migrationSlug } from './migrationTexts'

const props = defineProps<{ migration: Migration; gatherable: boolean; busy: boolean }>()
defineEmits<{ read: []; gather: [] }>()

const waiting = computed(() => isWaiting(props.migration))
</script>

<template>
    <article class="flex flex-col gap-1 px-4 py-3 md:flex-row md:items-center md:gap-4">
        <div class="flex min-w-0 flex-1 flex-col gap-1">
            <div class="flex flex-wrap items-baseline gap-x-4 gap-y-1">
                <h3 class="min-w-0 font-mono font-semibold wrap-anywhere" :title="migration.name">
                    {{ migrationSlug(migration.name) }}
                </h3>
                <span class="whitespace-nowrap text-base-content/65 tabular-nums">{{
                    formatDate(migration.applied_at)
                }}</span>
            </div>
            <div class="flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-base-content/65">
                <span>{{
                    t(migration.origin === 'admin' ? 'migrations.fromAdmin' : 'migrations.fromFile')
                }}</span>
                <span v-if="migration.missing" class="flex items-center gap-1.5">
                    <TriangleAlert class="h-3.5 w-3.5 shrink-0 text-warning" aria-hidden="true" />
                    {{ t('migrations.missing') }}
                </span>
                <span v-if="migration.opened.length > 0" class="flex min-w-0 items-center gap-1.5">
                    <SeaMark access="public" />
                    <span class="min-w-0 wrap-anywhere">
                        {{ t('migrations.opened') }}
                        <span class="font-mono">{{ migration.opened.join(', ') }}</span>
                    </span>
                </span>
            </div>
        </div>
        <div class="-mr-2 flex flex-wrap justify-end gap-1">
            <IconButton
                tone="plain"
                :icon="FileText"
                :label="t('migrations.read')"
                @click="$emit('read')"
            />
            <MigrationDownload :name="migration.name" :named="waiting" />
            <IconButton
                v-if="gatherable"
                tone="plain"
                :icon="Combine"
                :label="t('migrations.gather')"
                :disabled="busy"
                @click="$emit('gather')"
            />
        </div>
    </article>
</template>
