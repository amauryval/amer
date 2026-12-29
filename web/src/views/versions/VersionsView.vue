<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getVersions } from '@/api/versions'
import { useRead } from '@/components/composables/useRead'
import { useSchema } from '@/components/composables/useSchema'
import { useUnsavedGuard } from '@/components/composables/useUnsavedGuard'
import SchemaFrame from '@/components/SchemaFrame.vue'
import { t } from '@/i18n/text'
import RetireDialog from './RetireDialog.vue'
import SaveReviewDialog from './SaveReviewDialog.vue'
import { useVersionChange } from './useVersionChange'
import { useVersionDraft } from './useVersionDraft'
import { useVersionFreeze } from './useVersionFreeze'
import { useVersionRetirement } from './useVersionRetirement'
import VersionDetail from './VersionDetail.vue'
import VersionList from './VersionList.vue'

const route = useRoute()
const router = useRouter()
const { schema, errorCode: schemaError, read: readSchema } = useSchema()
const { value: list, errorCode: listError, read: readList } = useRead(getVersions)
const state = useVersionDraft({ schema: () => schema.value, list: () => list.value })

const data = computed(() =>
    schema.value && list.value ? { schema: schema.value, list: list.value } : null
)
const errorCode = computed(() => listError.value ?? schemaError.value)
const served = computed(
    () => Object.values(schema.value?.tables ?? {}).filter((table) => table.api).length
)

const query = ref('')
const selected = computed(() => {
    const { version } = route.params
    return typeof version === 'string' ? version : ''
})
const saved = () => list.value?.versions.find((one) => one.name === selected.value)

const reopen = () => state.open(selected.value)
const read = async () => {
    await Promise.all([readSchema(), readList()])
}
const readAgain = async () => {
    await read()
    reopen()
}

const { confirmDiscard } = useUnsavedGuard(state.dirty)

watch(selected, reopen)
watch(data, (now, before) => {
    if (now && !before) reopen()
})

const select = (name: string) => router.push({ name: 'version', params: { version: name } })
const close = () => router.push({ name: 'versions' })

const change = useVersionChange({ state, saved, read, reopen, leave: close })
const { review, busy, confirm, cancel } = change
const { busy: freezing, freeze } = useVersionFreeze({ list: () => list.value, read: readAgain })

const {
    asking,
    busy: retiring,
    retire
} = useVersionRetirement({
    list: () => list.value,
    read: readAgain,
    selected: () => selected.value,
    leave: close
})

// Freezing and retiring change the schema version: what is typed could not be saved after it.
const goToNext = async () => {
    if (!(await confirmDiscard())) return
    reopen()
    await freeze()
}
const askRetirement = async () => {
    if (!(await confirmDiscard())) return
    reopen()
    asking.value = true
}
</script>

<template>
    <SchemaFrame
        v-model:query="query"
        :data="data"
        :error-code="errorCode"
        :has-selection="selected !== ''"
        :search-placeholder="t('versions.search')"
        :empty-detail-message="t('versions.selectOne')"
        @close="close"
        @retry="readAgain"
    >
        <template #list="{ data: found }">
            <VersionList
                :list="found.list"
                :served="served"
                :freezing="freezing"
                :query="query"
                :selected="selected"
                @select="select"
                @freeze="goToNext"
                @retire="askRetirement"
            />
        </template>
        <template #detail="{ data: found }">
            <VersionDetail
                :schema="found.schema"
                :version="found.list.versions.find((one) => one.name === selected)"
                :state="state"
                :change="change"
                :current="selected === found.list.current"
                :name="selected"
                @undo="reopen"
                @read-again="readAgain"
            />
        </template>
    </SchemaFrame>
    <RetireDialog
        v-if="list"
        :is-open="asking"
        :list="list"
        :busy="retiring"
        @close="asking = false"
        @retire="retire"
    />
    <SaveReviewDialog :review="review" :busy="busy" @confirm="confirm" @cancel="cancel" />
</template>
