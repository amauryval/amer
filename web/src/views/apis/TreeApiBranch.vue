<script setup lang="ts">
import { MAIN_API } from '@/api/apis'
import { apiLabel, lastUseText } from './apiTexts'
import type { TreeApi } from './apiTree'
import TreeLink from './TreeLink.vue'
import TreeNode from './TreeNode.vue'
import TreeVersionBranch from './TreeVersionBranch.vue'
import TreeWarning from './TreeWarning.vue'
import type { Folds } from './useFolds'

defineProps<{ api: TreeApi; folds: Folds }>()
</script>

<template>
    <TreeNode
        :id="api.id"
        :name="apiLabel(api.name)"
        foldable
        :open="folds.isOpen(api.id, true)"
        @toggle="folds.toggle(api.id, true)"
    >
        <TreeLink :ident="api.name !== MAIN_API" :to="{ name: 'api', params: { api: api.name } }">
            {{ apiLabel(api.name) }}
        </TreeLink>
        <span v-if="!api.warnings.includes('neverUsed')" class="text-xs text-base-content/65">
            {{ lastUseText({ last_used_at: api.lastUsedAt }) }}
        </span>
        <TreeWarning v-for="warning in api.warnings" :key="warning" :warning="warning" />
        <template #children>
            <TreeVersionBranch
                v-for="version in api.versions"
                :key="version.id"
                :api="api.name"
                :version="version"
                :folds="folds"
            />
        </template>
    </TreeNode>
</template>
