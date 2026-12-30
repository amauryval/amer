<script setup lang="ts">
import { computed, nextTick, ref, shallowRef, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useSchema } from '@/components/composables/useSchema'
import { useUnsavedGuard } from '@/components/composables/useUnsavedGuard'
import CreateTableLink from '@/components/CreateTableLink.vue'
import SchemaFrame from '@/components/SchemaFrame.vue'
import TableList from '@/components/TableList.vue'
import { t } from '@/i18n/text'
import ImportTable from './ImportTable.vue'
import TableActions from './TableActions.vue'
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

// A table asked for from another page, by the address.
watch(
    () => route.query.create,
    async (asked) => {
        if (asked !== '1') return
        const { copy } = route.query
        await router.replace({ name: 'tables' })
        await create(typeof copy === 'string' ? { isNew: true, copy } : undefined)
    },
    { immediate: true }
)

// The table whose draft is not saved, '' for none.
const unsaved = computed(() => (state.dirty.value ? (state.draft.value?.was ?? '') : ''))

// A change made from a menu: the table opened follows it, another one stays.
const follow = async (from: string, to: string | null) => {
    if (from === selected.value) return show(to)
    if (state.dirty.value) return
    if (to !== null && creating.value?.copy === from) creating.value = { isNew: true, copy: to }
    reopen()
}

const select = async (name: string) => {
    if (name !== selected.value) await router.push({ name: 'table', params: { table: name } })
}
</script>

<template>
    <SchemaFrame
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
            <CreateTableLink />
            <ImportTable />
        </template>
        <template #list="{ data }">
            <TableList
                :schema="data"
                :query="query"
                :selected="selected"
                :drafting="creating !== null"
                :empty-message="t('tables.emptyMessage')"
                actions
                @select="select"
            >
                <template #empty-actions><ImportTable named /></template>
            </TableList>
        </template>
        <template #detail="{ data }">
            <TableDetail
                :schema="data"
                :state="state"
                :change="change"
                :selected="selected"
                @undo="reopen"
                @read-again="readAgain"
            />
        </template>
    </SchemaFrame>
    <TableActions
        :schema="schema"
        :read="read"
        :unsaved="unsaved"
        @renamed="follow"
        @dropped="follow($event, null)"
    />
</template>
