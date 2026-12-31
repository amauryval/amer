<script setup lang="ts">
import type { FilesStatus, SchemaStatus } from '@/api/status'
import { formatNumber, formatSize } from '@/i18n/formats'
import { t } from '@/i18n/text'

defineProps<{ files?: FilesStatus; schema: SchemaStatus }>()
</script>

<template>
    <section aria-labelledby="diagnostics-title" class="flex flex-col gap-2">
        <h2 id="diagnostics-title" class="eyebrow">{{ t('diagnostics.title') }}</h2>
        <dl class="panel flex flex-col gap-1 rounded-box px-4 py-4 sm:px-5">
            <div class="grid grid-cols-[1fr_auto] items-baseline gap-x-4 py-2">
                <dt>{{ t('diagnostics.schemaVersion') }}</dt>
                <dd class="font-semibold tabular-nums">{{ formatNumber(schema.version) }}</dd>
            </div>
            <div
                v-if="files"
                class="grid grid-cols-[1fr_auto] items-baseline gap-x-4 border-t border-(--rule) py-2"
            >
                <dt>{{ t('diagnostics.maxFileSize') }}</dt>
                <dd class="font-semibold whitespace-nowrap tabular-nums">
                    {{ formatSize(files.max_bytes) }}
                </dd>
            </div>
        </dl>
    </section>
</template>
