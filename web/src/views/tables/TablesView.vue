<script setup lang="ts">
import { computed, nextTick, ref, shallowRef, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Plus } from '@lucide/vue'
import { useSchema } from '@/components/composables/useSchema'
import { useUnsavedGuard } from '@/components/composables/useUnsavedGuard'
import IconButton from '@/components/IconButton.vue'
import SchemaFrame from '@/components/SchemaFrame.vue'
import TableList from '@/components/TableList.vue'
import TablesTabs from '@/components/TablesTabs.vue'
import { t } from '@/i18n/text'
import TableDetail from './TableDetail.vue'
import { useTableChange } from './useTableChange'
import { useTableDraft, type Target } from './useTableDraft'

const route = useRoute()
const router = useRouter()
const { schema, errorCode, read } = useSchema()
const state = useTableDraft(() => schema.value)

const query = ref('')
type Creation = Extract<Target, { isNew: true }>
const creating = shallowRef<Creation | null>(null)
const selected = computed(() => {
    const { table } = route.params
    return typeof table === 'string' ? table : ''
})
const target = (): Target => {
    if (creating.value) return creating.value
    return selected.value ? { isNew: false, name: selected.value } : null
}
const reopen = () => state.open(target())

const { confirmDiscard } = useUnsavedGuard(state.dirty)

watch(selected, () => (creating.value = null))
watch([selected, creating], reopen)
watch(schema, (now, before) => {
    if (now && !before) reopen()
})

const readAgain = async () => {
    await read()
    reopen()
}

const show = async (name: string | null) => {
    // What was typed is saved: the draft left is not asked about.
    state.open(name === null ? null : { isNew: false, name })
    await router.replace(
        name === null ? { name: 'tables' } : { name: 'table', params: { table: name } }
    )
}

const change = useTableChange({ state, schema: () => schema.value, read, reopen, show })

const create = async (creation: Creation = { isNew: true }) => {
    if (selected.value) await router.push({ name: 'tables' })
    else if (!(await confirmDiscard())) return
    if (selected.value) return
    // The watchers of the address run first: they would close what is being created.
    await nextTick()
    creating.value = creation
    reopen()
}

const close = async () => {
    if (selected.value) await router.push({ name: 'tables' })
    else if (await confirmDiscard()) creating.value = null
}

const select = async (name: string) => {
    if (name !== selected.value) await router.push({ name: 'table', params: { table: name } })
}
</script>

<template>
    <div class="flex h-full min-h-0 flex-col">
        <TablesTabs class="shrink-0 px-3 pt-3 sm:px-6" />
        <SchemaFrame
            class="min-h-0 flex-1"
            v-model:query="query"
            :data="schema"
            :error-code="errorCode"
            :has-selection="creating !== null || selected !== ''"
            :search-placeholder="t('tables.search')"
            :empty-detail-message="t('tables.selectOne')"
            @close="close"
            @retry="readAgain"
        >
            <template #create>
                <IconButton tone="create" :icon="Plus" :label="t('tables.add')" @click="create()" />
            </template>
            <template #list="{ data }">
                <TableList
                    :schema="data"
                    :query="query"
                    :selected="selected"
                    :empty-message="t('tables.emptyMessage')"
                    @select="select"
                />
            </template>
            <template #detail="{ data }">
                <TableDetail
                    :schema="data"
                    :state="state"
                    :change="change"
                    :selected="selected"
                    @undo="reopen"
                    @duplicate="create({ isNew: true, copy: selected })"
                    @read-again="readAgain"
                />
            </template>
        </SchemaFrame>
    </div>
</template>
