<script setup lang="ts">
import { computed } from 'vue'
import { Copy } from '@lucide/vue'
import IconButton from '@/components/IconButton.vue'
import { t } from '@/i18n/text'
import type { Call } from './examples'
import { useCopy } from './useCopy'

const props = defineProps<{ call: Call }>()
const copy = useCopy()

const lines = computed(() => [
    { title: t('channels.address'), text: props.call.address, label: t('channels.copyAddress') },
    { title: t('channels.example'), text: props.call.example, label: t('channels.copyExample') }
])
</script>

<template>
    <dl class="space-y-2 text-sm">
        <div v-for="line in lines" :key="line.label">
            <dt class="eyebrow">{{ line.title }}</dt>
            <dd class="flex items-center gap-2">
                <code class="min-w-0 grow break-all rounded-md bg-base-200 p-2 text-xs">{{
                    line.text
                }}</code>
                <IconButton
                    :icon="Copy"
                    :label="line.label"
                    variant="ghost"
                    @click="copy(line.text)"
                />
            </dd>
        </div>
    </dl>
</template>
