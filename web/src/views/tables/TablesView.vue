<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Plus, RotateCw } from '@lucide/vue'
import AlertMessage from '@/components/AlertMessage.vue'
import { useSchema } from '@/components/composables/useSchema'
import { useUnsavedGuard } from '@/components/composables/useUnsavedGuard'
import IconButton from '@/components/IconButton.vue'
import ListDetailLayout from '@/components/ListDetailLayout.vue'
import LoadingSpinner from '@/components/LoadingSpinner.vue'
import ProjectNotice from '@/components/ProjectNotice.vue'
import { errorText, t } from '@/i18n/text'
import TableDetail from './TableDetail.vue'
import TableList from './TableList.vue'
import { useTableChange } from './useTableChange'
import { useTableDraft, type Target } from './useTableDraft'

const route = useRoute()
const router = useRouter()
const { schema, errorCode, read } = useSchema()
const state = useTableDraft(() => schema.value)

const query = ref('')
const creating = ref(false)
const selected = computed(() => {
    const { table } = route.params
    return typeof table === 'string' ? table : ''
})
const target = (): Target => {
    if (creating.value) return { isNew: true }
    return selected.value ? { isNew: false, name: selected.value } : null
}
const reopen = () => state.open(target())

const { confirmDiscard } = useUnsavedGuard(state.dirty)

watch(selected, () => (creating.value = false))
watch([selected, creating], reopen)
watch(schema, (now, before) => {
    if (now && !before) reopen()
})

const readAgain = async () => {
    await read()
    reopen()
}

const done = async (name: string | null, stillOpen: () => boolean) => {
    await read()
    if (!stillOpen()) {
        if (!state.dirty.value) reopen()
        return
    }
    // What was typed is saved: the draft left is not asked about.
    state.open(name === null ? null : { isNew: false, name })
    await router.replace(
        name === null ? { name: 'tables' } : { name: 'table', params: { table: name } }
    )
}

const change = useTableChange({ state, schema: () => schema.value, done })

const create = async () => {
    if (selected.value) await router.push({ name: 'tables' })
    else if (!(await confirmDiscard())) return
    if (selected.value) return
    // The watchers of the address run first: they would close what is being created.
    await nextTick()
    creating.value = true
    reopen()
}

const close = async () => {
    if (selected.value) await router.push({ name: 'tables' })
    else if (await confirmDiscard()) creating.value = false
}

const select = async (name: string) => {
    if (name !== selected.value) await router.push({ name: 'table', params: { table: name } })
}
</script>

<template>
    <div class="flex h-full min-h-0 flex-col gap-3 px-3 py-4 sm:px-6">
        <template v-if="schema">
            <AlertMessage
                v-if="schema.read_only"
                type="warning"
                :message="t(`tables.${schema.read_only}`)"
            />
            <ProjectNotice />
            <AlertMessage v-if="errorCode" type="warning" :message="errorText(errorCode)">
                <IconButton :icon="RotateCw" :label="t('common.retry')" @click="readAgain" />
            </AlertMessage>
            <ListDetailLayout
                v-model:query="query"
                class="flex-1"
                :has-selection="creating || selected !== ''"
                :search-placeholder="t('tables.search')"
                :empty-detail-message="t('tables.selectOne')"
                @close="close"
            >
                <template #create>
                    <IconButton
                        v-if="!schema.read_only"
                        :icon="Plus"
                        :label="t('tables.add')"
                        @click="create"
                    />
                </template>
                <template #list>
                    <TableList
                        :schema="schema"
                        :query="query"
                        :selected="selected"
                        @select="select"
                    />
                </template>
                <template #detail>
                    <TableDetail
                        :schema="schema"
                        :state="state"
                        :change="change"
                        :selected="selected"
                        @undo="reopen"
                        @read-again="readAgain"
                    />
                </template>
            </ListDetailLayout>
        </template>
        <AlertMessage v-else-if="errorCode" type="error" :message="errorText(errorCode)">
            <IconButton :icon="RotateCw" :label="t('common.retry')" @click="read" />
        </AlertMessage>
        <LoadingSpinner v-else :message="t('common.loading')" />
    </div>
</template>
