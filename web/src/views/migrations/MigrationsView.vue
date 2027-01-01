<script setup lang="ts">
import { computed, ref } from 'vue'
import type { Migration } from '@/api/migrations'
import AlertMessage from '@/components/AlertMessage.vue'
import EmptyState from '@/components/EmptyState.vue'
import HelpLink from '@/components/HelpLink.vue'
import PolledPage from '@/components/PolledPage.vue'
import { countText, t } from '@/i18n/text'
import MigrationRow from './MigrationRow.vue'
import MigrationWindow from './MigrationWindow.vue'
import { isWaiting, waitingMigrations } from './migrationTexts'
import { useMigrations } from './useMigrations'

const { list, errorCode, readAt, read, busy, gather } = useMigrations()

const opened = ref<string | null>(null)

const groups = computed(() => {
    const read = list.value
    if (!read) return []
    const waiting = waitingMigrations(read)
    const rest = read.applied.filter((migration) => !isWaiting(migration))
    return [
        { id: 'waiting', title: t('migrations.waiting'), rows: waiting },
        { id: 'applied', title: t('migrations.applied'), rows: rest }
    ].filter(({ rows }) => rows.length > 0)
})

// The latest has nothing to be gathered with.
const gatherCount = (migration: Migration): number =>
    list.value?.written ? list.value.applied.indexOf(migration) + 1 : 0
</script>

<template>
    <PolledPage :read-at="readAt" :error-code="errorCode" @retry="read">
        <template v-if="list">
            <EmptyState
                heading="h2"
                v-if="!list.given"
                :title="t('migrations.notGiven')"
                :message="t('migrations.notGivenHint')"
            />
            <EmptyState
                heading="h2"
                v-else-if="list.applied.length === 0"
                :title="t('migrations.empty')"
                :message="t('migrations.emptyHint')"
            />
            <template v-else>
                <section
                    v-for="group in groups"
                    :key="group.id"
                    :aria-labelledby="`migrations-${group.id}`"
                    class="space-y-2"
                >
                    <div class="flex items-center gap-1">
                        <h2 :id="`migrations-${group.id}`" class="eyebrow">{{ group.title }}</h2>
                        <!-- Once, beside the first title. -->
                        <HelpLink
                            v-if="group.id === groups[0]?.id"
                            topic="migrations/overview"
                            :label="group.title"
                        />
                    </div>
                    <AlertMessage
                        v-if="group.id === 'waiting'"
                        type="warning"
                        :message="countText('migrations.waitingHint', group.rows.length)"
                    />
                    <div class="panel divide-y divide-(--rule) rounded-box">
                        <MigrationRow
                            v-for="migration in group.rows"
                            :key="migration.name"
                            :migration="migration"
                            :busy="busy"
                            :gatherable="gatherCount(migration) > 1"
                            @read="opened = migration.name"
                            @gather="gather(migration.name, gatherCount(migration))"
                        />
                    </div>
                </section>
            </template>
        </template>
        <MigrationWindow :name="opened" @close="opened = null" />
    </PolledPage>
</template>
