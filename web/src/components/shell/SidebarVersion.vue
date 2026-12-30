<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import { useVersion } from '@/components/composables/useVersion'
import { formatDate } from '@/i18n/formats'
import { t } from '@/i18n/text'

const props = defineProps<{ reduced: boolean }>()

const version = useVersion()

// Reduced, the version may be cut: the tooltip then gives it whole, before its details.
const tooltip = computed(() => {
    if (!version.value) return undefined
    const details = t('shell.versionDetails', {
        commit: version.value.commit,
        date: formatDate(version.value.build_date, 'dayUtc')
    })
    return props.reduced
        ? t('shell.versionWithDetails', { version: version.value.version, details })
        : details
})
</script>

<template>
    <RouterLink
        :to="{ name: 'changelog' }"
        class="relative flex shrink-0 items-center justify-between gap-2 border-t border-night-content/10 px-4 py-3 transition-colors duration-150 hover:bg-night-raised focus-visible:-outline-offset-2 pointer-coarse:min-h-11"
        :class="{ 'sm:justify-center sm:px-1': reduced }"
        :title="tooltip"
    >
        <span class="text-xs text-night-muted" :class="{ 'sm:sr-only': reduced }">{{
            t('shell.version')
        }}</span>
        <span
            class="min-w-0 truncate font-mono text-xs text-night-muted"
            :class="{ 'sm:text-[10px]': reduced }"
            >{{ version?.version ?? '—' }}</span
        >
        <span class="sr-only">{{ t('changelog.open') }}</span>
    </RouterLink>
</template>
