<script setup lang="ts">
import type { Status } from '@/api/status'
import StatTile from '@/components/StatTile.vue'
import { formatDate } from '@/i18n/formats'
import { t } from '@/i18n/text'

defineProps<{ version: Status['version'] }>()
</script>

<template>
    <section aria-labelledby="version-title" class="space-y-3">
        <h2 id="version-title" class="eyebrow">{{ t('version.title') }}</h2>
        <dl class="grid grid-cols-2 gap-2 lg:grid-cols-4">
            <StatTile :label="t('version.amer')" :value="version.version" />
            <StatTile :label="t('version.commit')" :value="version.commit" />
            <StatTile
                :label="t('version.date')"
                :value="formatDate(version.build_date, 'dayUtc')"
            />
            <StatTile :label="t('version.sqlite')" :value="version.sqlite" />
        </dl>
    </section>
</template>
