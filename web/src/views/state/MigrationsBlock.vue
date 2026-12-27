<script setup lang="ts">
import type { SchemaStatus } from '@/api/status'
import EmptyState from '@/components/EmptyState.vue'
import { formatDate } from '@/i18n/formats'
import { t } from '@/i18n/text'

defineProps<{ schema: SchemaStatus }>()

const fourDigits = (number: number) => String(number).padStart(4, '0')
</script>

<template>
    <section aria-labelledby="migrations-title" class="space-y-3">
        <div class="flex flex-wrap items-baseline justify-between gap-2">
            <h2 id="migrations-title" class="eyebrow">{{ t('migrations.title') }}</h2>
            <p class="text-sm tabular-nums">
                {{ t('migrations.schemaVersion', { version: schema.version }) }}
            </p>
        </div>

        <EmptyState
            v-if="schema.migrations.length === 0"
            :title="t('migrations.emptyTitle')"
            :message="t('migrations.emptyMessage')"
        />
        <div
            v-else
            class="overflow-x-auto rounded-lg border border-base-300"
            role="region"
            aria-labelledby="migrations-title"
            tabindex="0"
        >
            <table class="table table-sm">
                <thead>
                    <tr>
                        <th scope="col">{{ t('migrations.component') }}</th>
                        <th scope="col">{{ t('migrations.number') }}</th>
                        <th scope="col">{{ t('migrations.name') }}</th>
                        <th scope="col">{{ t('migrations.appliedAt') }}</th>
                    </tr>
                </thead>
                <tbody>
                    <tr
                        v-for="migration in schema.migrations"
                        :key="`${migration.component}/${migration.number}`"
                    >
                        <td>{{ migration.component || t('migrations.project') }}</td>
                        <td class="tabular-nums">{{ fourDigits(migration.number) }}</td>
                        <td>{{ migration.title }}</td>
                        <td class="whitespace-nowrap tabular-nums">
                            <time :datetime="migration.applied_at">{{
                                formatDate(migration.applied_at)
                            }}</time>
                        </td>
                    </tr>
                </tbody>
            </table>
        </div>
    </section>
</template>
