<script setup lang="ts">
import { computed } from 'vue'
import { RotateCw } from '@lucide/vue'
import AlertMessage from '@/components/AlertMessage.vue'
import { useSchema } from '@/components/composables/useSchema'
import { useUnsavedGuard } from '@/components/composables/useUnsavedGuard'
import EmptyState from '@/components/EmptyState.vue'
import IconButton from '@/components/IconButton.vue'
import LoadingSpinner from '@/components/LoadingSpinner.vue'
import TablesTabs from '@/components/TablesTabs.vue'
import { errorText, t } from '@/i18n/text'
import LinkDialog from './LinkDialog.vue'
import SchemaDiagram from './SchemaDiagram.vue'
import { useNewLink } from './useNewLink'

const { schema, errorCode, read } = useSchema()
const link = useNewLink(() => schema.value, read)

useUnsavedGuard(link.dirty)

const tables = computed(() => Object.keys(schema.value?.tables ?? {}).sort())
</script>

<template>
    <div class="flex h-full min-h-0 flex-col">
        <TablesTabs class="shrink-0 px-3 pt-3 sm:px-6" />
        <div class="flex min-h-0 flex-1 flex-col gap-3 px-3 py-4 sm:px-6">
            <template v-if="schema">
                <AlertMessage v-if="errorCode" type="warning" :message="errorText(errorCode)">
                    <IconButton
                        tone="open"
                        :icon="RotateCw"
                        :label="t('common.retry')"
                        @click="read"
                    />
                </AlertMessage>
                <EmptyState
                    v-if="tables.length === 0"
                    :title="t('tables.emptyTitle')"
                    :message="t('diagram.emptyMessage')"
                />
                <SchemaDiagram v-else class="min-h-0 flex-1" :schema="schema" @link="link.open" />
            </template>
            <AlertMessage v-else-if="errorCode" type="error" :message="errorText(errorCode)">
                <IconButton tone="open" :icon="RotateCw" :label="t('common.retry')" @click="read" />
            </AlertMessage>
            <LoadingSpinner v-else :message="t('common.loading')" />
        </div>
        <LinkDialog :link="link" :tables="tables" />
    </div>
</template>
