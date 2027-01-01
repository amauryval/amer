<script setup lang="ts">
import { computed } from 'vue'
import { MAIN_API } from '@/api/apis'
import { countText, t } from '@/i18n/text'
import { apiLabel } from './apiTexts'
import type { TreeApi } from './apiTree'
import TreeLink from './TreeLink.vue'
import TreeNode from './TreeNode.vue'
import TreeVersionBranch from './TreeVersionBranch.vue'
import TreeWarning from './TreeWarning.vue'
import type { Folds } from './useFolds'

const props = defineProps<{ api: TreeApi; folds: Folds }>()
const initiallyOpen = computed(() => props.api.name === MAIN_API)
const expanded = computed(() => props.folds.isOpen(props.api.id, initiallyOpen.value))
const current = computed(() => props.api.versions.find((version) => version.current))
</script>

<template>
    <TreeNode
        :id="api.id"
        :name="apiLabel(api.name)"
        card
        foldable
        :open="expanded"
        @toggle="folds.toggle(api.id, initiallyOpen)"
    >
        <h2 class="min-w-0">
            <TreeLink
                :ident="api.name !== MAIN_API"
                :to="{ name: 'api', params: { api: api.name } }"
            >
                {{ apiLabel(api.name) }}
            </TreeLink>
        </h2>
        <span v-if="current && !expanded" class="text-xs text-base-content/65">
            {{ t('apis.tree.currentVersion', { version: current.name }) }}
            <span aria-hidden="true">·</span>
            {{ countText('apis.tableCount', current.tables.length) }}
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
