<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getApis } from '@/api/apis'
import BackButton from '@/components/BackButton.vue'
import { useRead } from '@/components/composables/useRead'
import { useSchema } from '@/components/composables/useSchema'
import { useUnsavedGuard } from '@/components/composables/useUnsavedGuard'
import EmptyState from '@/components/EmptyState.vue'
import SchemaFrame from '@/components/SchemaFrame.vue'
import { t } from '@/i18n/text'
import ApiDetail from './ApiDetail.vue'
import ApiList from './ApiList.vue'
import ApiTreeView from './ApiTreeView.vue'
import ApiViewSwitch from './ApiViewSwitch.vue'
import NewApi from './NewApi.vue'
import RenameDialog from './RenameDialog.vue'
import RetireDialog from './RetireDialog.vue'
import SaveReviewDialog from './SaveReviewDialog.vue'
import { useContentChange } from './useContentChange'
import { useContentDraft } from './useContentDraft'
import { useFreeze } from './useFreeze'
import { useRename } from './useRename'
import { useRetirement } from './useRetirement'
import { viewOf } from './viewAddress'
import VersionDetail from './VersionDetail.vue'

const route = useRoute()
const router = useRouter()
const { schema, errorCode: schemaError, read: readSchema } = useSchema()
const { value: list, errorCode: listError, read: readList } = useRead(getApis)
const state = useContentDraft({ schema: () => schema.value, list: () => list.value })
const { draft } = state

const data = computed(() =>
    schema.value && list.value ? { schema: schema.value, list: list.value } : null
)
const errorCode = computed(() => listError.value ?? schemaError.value)

const query = ref('')
const param = (name: 'api' | 'version') => {
    const value = route.params[name]
    return typeof value === 'string' ? value : ''
}
const selected = computed(() => param('api'))
const version = computed(() => param('version'))
const api = () => list.value?.apis.find((one) => one.name === selected.value)
const creating = ref(false)

const reopen = () => {
    if (creating.value) state.openNew()
    else state.open(selected.value, version.value)
}
const read = async () => {
    await Promise.all([readSchema(), readList()])
}
const readAgain = async () => {
    await read()
    // What is typed of a new API stays: only the version of the schema it is made from moves on.
    if (creating.value) state.version.value = list.value?.version ?? 0
    else reopen()
}

const { confirmDiscard } = useUnsavedGuard(state.dirty)

watch([selected, version], () => {
    creating.value = false
    reopen()
})
watch(data, (now, before) => {
    if (now && !before) reopen()
})
// The current version has the page of its API, however it was reached.
watch(
    () => version.value !== '' && version.value === api()?.current,
    (current) =>
        current &&
        router.replace({ name: 'api', params: { api: selected.value }, query: route.query }),
    { immediate: true }
)

const select = (name: string) => router.push({ name: 'api', params: { api: name } })
const selectVersion = (name: string, chosen: string) =>
    router.push({ name: 'api-version', params: { api: name, version: chosen } })
const go = (name?: string) => (name ? select(name) : router.push({ name: 'apis' }))

const change = useContentChange({ state, api, read, reopen, go })
const { review, busy, confirm, cancel } = change
const schemaVersion = () => list.value?.version ?? 0
const { busy: freezing, freeze } = useFreeze({ version: schemaVersion, read: readAgain })
const {
    asking,
    busy: retiring,
    retire
} = useRetirement({
    api,
    version: schemaVersion,
    read: readAgain
})

const renaming = useRename({
    api,
    version: schemaVersion,
    read,
    // The former address no longer exists: the new one takes its place in the history.
    moved: async (from, to) => {
        if (selected.value === from) await router.replace({ name: 'api', params: { api: to } })
    }
})
const {
    asking: askingName,
    typed: newName,
    placed: nameProblems,
    failure: nameFailure,
    busy: renamingBusy
} = renaming

// Renaming, freezing and retiring change the schema version: what is typed could not be saved after it.
const goToNext = async () => {
    const found = api()
    if (!found || !(await confirmDiscard())) return
    reopen()
    await freeze(found)
}
const askName = async () => {
    const found = api()
    if (!found || !(await confirmDiscard())) return
    reopen()
    renaming.open(found.name)
}
const askRetirement = async () => {
    if (!(await confirmDiscard())) return
    reopen()
    asking.value = true
}

const create = async () => {
    if (selected.value) await router.push({ name: 'apis' })
    else if (!(await confirmDiscard())) return
    if (selected.value) return
    // The watchers of the address run first: they would close what is being created.
    await nextTick()
    creating.value = true
    reopen()
}
// The way back from a version leads to its API.
const close = async () => {
    if (version.value) await select(selected.value)
    else if (selected.value) await router.push({ name: 'apis' })
    else if (await confirmDiscard()) {
        creating.value = false
        state.close()
    }
}
</script>

<template>
    <SchemaFrame
        v-model:query="query"
        :data="data"
        :error-code="errorCode"
        :has-selection="creating || selected !== ''"
        :search-placeholder="t('apis.search')"
        :empty-detail-message="t('apis.selectOne')"
        :wide="viewOf(route.query) === 'tree'"
        @close="close"
        @retry="readAgain"
    >
        <template #create><ApiViewSwitch /></template>
        <template #wide="{ data: found }">
            <ApiTreeView :schema="found.schema" :apis="found.list.apis" />
        </template>
        <template #list="{ data: found }">
            <ApiList
                :apis="found.list.apis"
                :query="query"
                :api="selected"
                :creating="creating"
                @select="select"
                @create="create"
            />
        </template>
        <template #detail="{ data: found }">
            <NewApi
                v-if="creating && draft"
                :schema="found.schema"
                :draft="draft"
                :state="state"
                :change="change"
                @undo="reopen"
                @read-again="readAgain"
            />
            <VersionDetail
                v-else-if="api() && version"
                :schema="found.schema"
                :api="selected"
                :version="api()?.versions.find((one) => one.name === version)"
                :state="state"
                :change="change"
                @undo="reopen"
                @read-again="readAgain"
            />
            <ApiDetail
                v-for="one in found.list.apis.filter(({ name }) => name === selected && !version)"
                :key="one.name"
                :schema="found.schema"
                :api="one"
                :state="state"
                :change="change"
                :freezing="freezing"
                @undo="reopen"
                @read-again="readAgain"
                @freeze="goToNext"
                @retire="askRetirement"
                @rename="askName"
                @select="selectVersion(one.name, $event)"
            />
            <EmptyState
                v-if="!creating && !api()"
                :title="t('apis.missingApiTitle')"
                :message="t('apis.missingApiMessage')"
            >
                <BackButton />
            </EmptyState>
        </template>
    </SchemaFrame>
    <RetireDialog
        v-for="one in list?.apis.filter(({ name }) => name === selected)"
        :key="one.name"
        :is-open="asking"
        :api="one"
        :busy="retiring"
        @close="asking = false"
        @retire="retire"
    />
    <RenameDialog
        v-for="one in list?.apis.filter(({ name }) => name === selected)"
        :key="one.name"
        v-model="newName"
        :is-open="askingName"
        :api="one"
        :problems="nameProblems"
        :failure="nameFailure"
        :busy="renamingBusy"
        @close="askingName = false"
        @rename="renaming.rename"
        @read-again="readAgain"
    />
    <SaveReviewDialog :review="review" :busy="busy" @confirm="confirm" @cancel="cancel" />
</template>
