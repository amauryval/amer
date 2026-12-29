<script setup lang="ts">
import { computed } from 'vue'
import { ArchiveX, Copy } from '@lucide/vue'
import { nextVersion, versionAddress, versionUrl, type VersionList } from '@/api/versions'
import { useCopy } from '@/components/composables/useCopy'
import IconButton from '@/components/IconButton.vue'
import ListRow from '@/components/ListRow.vue'
import { countText, t } from '@/i18n/text'
import CurrentVersion from './CurrentVersion.vue'
import { lastUseText } from './versionTexts'

// `served` counts the tables of the current version.
const props = defineProps<{
    list: VersionList
    served: number
    query: string
    selected: string
    freezing: boolean
}>()
defineEmits<{ select: [name: string]; freeze: []; retire: [] }>()
const copy = useCopy()

const rows = computed(() => {
    const wanted = props.query.trim().toLowerCase()
    return props.list.versions.filter(({ name }) => name.toLowerCase().includes(wanted)).reverse()
})
</script>

<template>
    <!-- One main action on a screen: an opened version has its own. -->
    <CurrentVersion
        :name="list.current"
        :used-at="list.current_used_at"
        :tables="served"
        :main="!list.versions.some((one) => one.name === selected)"
        :freezing="freezing"
        @freeze="$emit('freeze')"
    />
    <p v-if="list.versions.length === 0" class="text-sm">
        {{
            t('versions.noneFrozen', {
                address: versionAddress(list.current),
                current: list.current,
                next: nextVersion(list.current)
            })
        }}
    </p>
    <template v-else>
        <div class="mt-2 flex shrink-0 flex-wrap items-center justify-between gap-2">
            <h3 class="eyebrow">{{ t('versions.frozen') }}</h3>
            <IconButton
                v-if="list.versions.length > 1"
                tone="plain"
                named
                :icon="ArchiveX"
                :label="t('versions.retire')"
                @click="$emit('retire')"
            />
        </div>
        <p v-if="rows.length === 0" class="text-sm">{{ t('versions.noMatch') }}</p>
    </template>
    <div v-for="version in rows" :key="version.name" class="flex shrink-0 items-center gap-1">
        <ListRow
            class="min-w-0 flex-1"
            ident
            :label="version.name"
            :selected="version.name === selected"
            @select="$emit('select', version.name)"
        >
            <template #badges>
                <span v-if="!version.on" class="badge badge-sm badge-ghost">{{
                    t('versions.off')
                }}</span>
                <span v-if="version.deprecated_at" class="badge badge-sm badge-warning">{{
                    t('versions.deprecated')
                }}</span>
                <span v-else-if="version.on" class="badge badge-sm badge-success">{{
                    t('versions.on')
                }}</span>
            </template>
            <span class="ident truncate text-xs">{{ versionAddress(version.name) }}</span>
            <span class="flex flex-wrap gap-x-3 text-xs text-base-content/65">
                <span>{{ countText('versions.tableCount', version.tables.length) }}</span>
                <span>{{ lastUseText(version) }}</span>
            </span>
        </ListRow>
        <IconButton
            tone="plain"
            :icon="Copy"
            :label="t('versions.copyAddress', { name: version.name })"
            @click="copy(versionUrl(version.name))"
        />
    </div>
</template>
