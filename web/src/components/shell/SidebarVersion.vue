<script setup lang="ts">
import { computed, onMounted, shallowRef } from 'vue'
import { getVersion, type Version } from '@/api/version'
import { formatDate } from '@/i18n/formats'
import { t } from '@/i18n/text'

const props = defineProps<{ reduced: boolean }>()

const version = shallowRef<Version | null>(null)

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

onMounted(async () => {
    try {
        version.value = await getVersion()
    } catch {
        version.value = null
    }
})
</script>

<template>
    <div
        class="flex shrink-0 items-baseline justify-between gap-2 border-t border-night-content/10 px-4 py-3"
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
    </div>
</template>
