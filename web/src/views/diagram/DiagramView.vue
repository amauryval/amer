<script setup lang="ts">
import { computed, shallowRef } from 'vue'
import { useRoute } from 'vue-router'
import { Plus, RotateCw } from '@lucide/vue'
import AlertMessage from '@/components/AlertMessage.vue'
import { useSchema } from '@/components/composables/useSchema'
import { useUnsavedGuard } from '@/components/composables/useUnsavedGuard'
import EmptyState from '@/components/EmptyState.vue'
import IconButton from '@/components/IconButton.vue'
import LoadingSpinner from '@/components/LoadingSpinner.vue'
import { errorText, t } from '@/i18n/text'
import LinkDialog from './LinkDialog.vue'
import SchemaDiagram from './SchemaDiagram.vue'
import TablePanel from './TablePanel.vue'
import { useDiagramPlaces } from './useDiagramPlaces'
import { useNewLink } from './useNewLink'
import { useTablePanel } from './useTablePanel'

const { schema, errorCode, read } = useSchema()
const places = useDiagramPlaces(() => schema.value)
const { readable, loaded } = places

const readBoth = async () => {
    await Promise.all([read(), places.read()])
}

const revealed = shallowRef<{ name: string } | null>(null)
const panel = useTablePanel({
    schema: () => schema.value,
    read: readBoth,
    confirmDiscard: () => confirmDiscard(),
    reveal: (name) => (revealed.value = { name })
})
const { opened, selected } = panel

// What is not typed in the panel follows the schema read again.
const refresh = async () => {
    await readBoth()
    if (!panel.state.dirty.value) panel.reopen()
}

const link = useNewLink(() => schema.value, refresh)

const dirty = computed(() => link.dirty.value || panel.state.dirty.value)
const { confirmDiscard } = useUnsavedGuard(dirty)

const pull = async (source: string, target: string) => {
    if (panel.state.dirty.value) {
        if (!(await confirmDiscard())) return
        panel.reopen()
    }
    link.open(source, target)
}

const readAgain = async () => {
    await readBoth()
    panel.reopen()
}

// The table come back from, its card brought into view.
const route = useRoute()
const focused = computed(() => {
    const { table } = route.query
    return typeof table === 'string' ? table : ''
})

const tables = computed(() => Object.keys(schema.value?.tables ?? {}).sort())
</script>

<template>
    <div class="relative flex h-full min-h-0">
        <div
            class="flex min-h-0 min-w-0 flex-1 flex-col gap-3 px-3 py-4 sm:px-6"
            :class="{ 'max-lg:invisible': opened }"
        >
            <template v-if="schema && loaded">
                <AlertMessage v-if="errorCode" type="warning" :message="errorText(errorCode)">
                    <IconButton
                        tone="plain"
                        named
                        :icon="RotateCw"
                        :label="t('common.retry')"
                        @click="refresh"
                    />
                </AlertMessage>
                <AlertMessage v-if="!readable" type="warning" :message="t('diagram.unread')">
                    <IconButton
                        tone="plain"
                        named
                        :icon="RotateCw"
                        :label="t('common.retry')"
                        @click="places.read"
                    />
                </AlertMessage>
                <EmptyState
                    v-if="tables.length === 0"
                    :title="t('tables.emptyTitle')"
                    :message="t('diagram.emptyMessage')"
                >
                    <IconButton
                        :tone="opened ? 'plain' : 'main'"
                        named
                        :icon="Plus"
                        :label="t('tables.add')"
                        @click="panel.create"
                    />
                </EmptyState>
                <SchemaDiagram
                    v-else
                    class="min-h-0 flex-1"
                    :places="places"
                    :focused="focused"
                    :edited="selected"
                    :panelled="opened"
                    :revealed="revealed"
                    @link="pull"
                    @edit="panel.open"
                    @create="panel.create"
                />
            </template>
            <AlertMessage v-else-if="errorCode" type="error" :message="errorText(errorCode)">
                <IconButton
                    tone="plain"
                    named
                    :icon="RotateCw"
                    :label="t('common.retry')"
                    @click="refresh"
                />
            </AlertMessage>
            <LoadingSpinner v-else :message="t('common.loading')" />
        </div>
        <TablePanel
            v-if="schema && opened"
            :schema="schema"
            :panel="panel"
            @read-again="readAgain"
        />
        <LinkDialog :link="link" :tables="tables" />
    </div>
</template>
