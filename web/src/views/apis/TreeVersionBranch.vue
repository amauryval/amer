<script setup lang="ts">
import { computed } from 'vue'
import { countText, t } from '@/i18n/text'
import { lastUseText, versionLabel } from './apiTexts'
import type { TreeVersion } from './apiTree'
import TreeLink from './TreeLink.vue'
import TreeNode from './TreeNode.vue'
import TreeTableLeaf from './TreeTableLeaf.vue'
import TreeWarning from './TreeWarning.vue'
import type { Folds } from './useFolds'

const props = defineProps<{ api: string; version: TreeVersion; folds: Folds }>()

// The current version has the page of its API.
const page = computed(() =>
    props.version.current
        ? { name: 'api', params: { api: props.api } }
        : { name: 'api-version', params: { api: props.api, version: props.version.name } }
)
</script>

<template>
    <TreeNode
        :id="version.id"
        :name="versionLabel(api, version.name)"
        :foldable="version.tables.length > 0"
        :open="folds.isOpen(version.id, version.current)"
        @toggle="folds.toggle(version.id, version.current)"
    >
        <TreeLink ident :to="page">{{ version.name }}</TreeLink>
        <span v-if="version.current" class="badge badge-sm badge-info">
            {{ t('apis.current') }}
        </span>
        <span v-if="!version.on" class="badge badge-sm badge-ghost">{{ t('apis.off') }}</span>
        <span v-if="version.deprecated" class="badge badge-sm badge-warning">
            {{ t('apis.deprecated') }}
        </span>
        <span class="text-xs text-base-content/65">
            {{ countText('apis.tableCount', version.tables.length) }}
        </span>
        <!-- Its warning says that it was never used. -->
        <span v-if="!version.warnings.includes('neverUsed')" class="text-xs text-base-content/65">
            {{ lastUseText({ last_used_at: version.lastUsedAt }) }}
        </span>
        <TreeWarning v-for="warning in version.warnings" :key="warning" :warning="warning" />
        <template v-if="version.tables.length > 0" #children>
            <TreeTableLeaf v-for="table in version.tables" :key="table.id" :table="table" />
        </template>
    </TreeNode>
</template>
