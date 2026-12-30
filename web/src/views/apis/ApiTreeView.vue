<script setup lang="ts">
import { computed, nextTick, useTemplateRef } from 'vue'
import { TriangleAlert } from '@lucide/vue'
import type { Api } from '@/api/apis'
import type { Schema } from '@/api/schema'
import SeaMark from '@/components/SeaMark.vue'
import { countText, t } from '@/i18n/text'
import { buildApiTree, type Attention } from './apiTree'
import ApiViewSwitch from './ApiViewSwitch.vue'
import TreeApiBranch from './TreeApiBranch.vue'
import TreeLink from './TreeLink.vue'
import TreeNode from './TreeNode.vue'
import { useFolds } from './useFolds'

// Everything at once, read only.
const props = defineProps<{ schema: Schema; apis: Api[] }>()

const tree = computed(() => buildApiTree(props.schema, props.apis))
const folds = useFolds()
const root = useTemplateRef<HTMLElement>('root')

const UNSERVED = 'unserved'

const reveal = async ({ first, open }: Attention) => {
    folds.open(open)
    await nextTick()
    const nodes = root.value?.querySelectorAll<HTMLElement>('[data-node]') ?? []
    const found = [...nodes].find((node) => node.dataset.node === first)
    found?.scrollIntoView?.({ block: 'center' })
    found?.focus()
}
</script>

<template>
    <div ref="root" class="panel pane min-h-0 flex-1 overflow-y-auto rounded-box">
        <div class="flex flex-wrap items-center gap-2 border-b border-(--rule) pb-3">
            <ApiViewSwitch />
            <ul
                v-if="tree.attention.length > 0"
                class="flex min-w-0 flex-wrap gap-2"
                :aria-label="t('apis.tree.warnings')"
            >
                <li v-for="one in tree.attention" :key="one.warning" class="max-w-full">
                    <button
                        type="button"
                        class="btn btn-sm btn-ghost h-auto max-w-full justify-start border border-(--edge) py-1 text-left pointer-coarse:min-h-11"
                        @click="reveal(one)"
                    >
                        <TriangleAlert class="h-4 w-4 shrink-0 text-warning" aria-hidden="true" />
                        {{ countText(`apis.tree.count.${one.warning}`, one.count) }}
                    </button>
                </li>
            </ul>
            <p v-else class="text-sm text-base-content/65">{{ t('apis.tree.nothing') }}</p>
        </div>
        <ul class="pt-3" :aria-label="t('apis.tree.label')">
            <TreeNode id="instance" :name="t('apis.tree.instance')">
                <TreeLink :to="{ name: 'state' }">{{ t('apis.tree.instance') }}</TreeLink>
                <template #children>
                    <TreeApiBranch
                        v-for="api in tree.apis"
                        :key="api.id"
                        :api="api"
                        :folds="folds"
                    />
                    <TreeNode
                        v-if="tree.unserved.length > 0"
                        :id="UNSERVED"
                        :name="t('apis.tree.unserved')"
                        foldable
                        :open="folds.isOpen(UNSERVED, true)"
                        @toggle="folds.toggle(UNSERVED, true)"
                    >
                        <span class="text-sm font-semibold">{{ t('apis.tree.unserved') }}</span>
                        <template #children>
                            <TreeNode
                                v-for="one in tree.unserved"
                                :id="one.id"
                                :key="one.id"
                                :name="one.table"
                            >
                                <TreeLink
                                    ident
                                    :to="{ name: 'table', params: { table: one.table } }"
                                >
                                    {{ one.table }}
                                </TreeLink>
                                <SeaMark :access="one.access" named />
                                <span v-if="one.apiOff" class="badge badge-sm badge-ghost">
                                    {{ t('apis.tree.apiOff') }}
                                </span>
                            </TreeNode>
                        </template>
                    </TreeNode>
                </template>
            </TreeNode>
        </ul>
    </div>
</template>
