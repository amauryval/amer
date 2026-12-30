<script setup lang="ts">
import { computed } from 'vue'
import { ArchiveX, Copy } from '@lucide/vue'
import { apiAddress, MAIN_API, nextVersion, wholeUrl, type Api } from '@/api/apis'
import { useCopy } from '@/components/composables/useCopy'
import HelpLink from '@/components/HelpLink.vue'
import IconButton from '@/components/IconButton.vue'
import ListRow from '@/components/ListRow.vue'
import { countText, t } from '@/i18n/text'
import { lastUseText } from './apiTexts'

const props = defineProps<{ api: Api }>()
defineEmits<{ select: [version: string]; retire: [] }>()
const copy = useCopy()

const rows = computed(() => [...props.api.versions].reverse())

const none = computed(() => {
    const { name, current } = props.api
    const key = name === MAIN_API ? 'apis.noneFrozen' : 'apis.noneFrozenNamed'
    return t(key, { address: apiAddress(name, current), current, next: nextVersion(current) })
})
</script>

<template>
    <p v-if="rows.length === 0" class="text-sm break-words">{{ none }}</p>
    <section v-else class="flex min-w-0 flex-col gap-2 border-t border-(--rule) pt-4">
        <div class="flex flex-wrap items-center justify-between gap-2">
            <div class="flex items-center gap-1">
                <h3 class="text-base font-semibold">{{ t('apis.frozen') }}</h3>
                <HelpLink topic="apis/versions" :label="t('apis.frozen')" />
            </div>
            <IconButton
                v-if="rows.length > 1"
                tone="plain"
                named
                :icon="ArchiveX"
                :label="t('apis.retire')"
                @click="$emit('retire')"
            />
        </div>
        <div v-for="version in rows" :key="version.name" class="flex items-center gap-1">
            <ListRow
                class="min-w-0 flex-1"
                ident
                :label="version.name"
                :selected="false"
                @select="$emit('select', version.name)"
            >
                <template #badges>
                    <span v-if="!version.on" class="badge badge-sm badge-ghost">{{
                        t('apis.off')
                    }}</span>
                    <span v-if="version.deprecated_at" class="badge badge-sm badge-warning">{{
                        t('apis.deprecated')
                    }}</span>
                    <span v-else-if="version.on" class="badge badge-sm badge-success">{{
                        t('apis.on')
                    }}</span>
                </template>
                <span class="ident truncate text-xs">{{ apiAddress(api.name, version.name) }}</span>
                <span class="flex flex-wrap gap-x-3 text-xs text-base-content/65">
                    <span>{{ countText('apis.tableCount', version.tables.length) }}</span>
                    <span>{{ lastUseText(version) }}</span>
                </span>
            </ListRow>
            <IconButton
                tone="plain"
                :icon="Copy"
                :label="t('apis.copyAddress', { name: version.name })"
                @click="copy(wholeUrl(apiAddress(api.name, version.name)))"
            />
        </div>
    </section>
</template>
