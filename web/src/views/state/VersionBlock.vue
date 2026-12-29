<script setup lang="ts">
import { computed } from 'vue'
import type { Status } from '@/api/status'
import { formatDate } from '@/i18n/formats'
import { t } from '@/i18n/text'

const props = defineProps<{ version: Status['version'] }>()

const entries = computed(() => [
    { label: t('version.amer'), value: props.version.version },
    { label: t('version.commit'), value: props.version.commit },
    { label: t('version.date'), value: formatDate(props.version.build_date, 'dayUtc') },
    { label: t('version.sqlite'), value: props.version.sqlite }
])
</script>

<template>
    <section aria-labelledby="version-title" class="border-t border-(--rule) pt-4">
        <h2 id="version-title" class="sr-only">{{ t('version.title') }}</h2>
        <dl class="flex flex-wrap gap-x-6 gap-y-1 text-xs">
            <div
                v-for="entry in entries"
                :key="entry.label"
                class="flex items-baseline gap-1.5 whitespace-nowrap"
            >
                <dt class="text-base-content/65">{{ entry.label }}</dt>
                <dd class="ident">{{ entry.value }}</dd>
            </div>
        </dl>
    </section>
</template>
