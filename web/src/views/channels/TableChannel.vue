<script setup lang="ts">
import { computed } from 'vue'
import type { Schema } from '@/api/schema'
import { accessOfTable } from '@/components/access'
import BackButton from '@/components/BackButton.vue'
import ChangeAlert from '@/components/ChangeAlert.vue'
import DetailSection from '@/components/DetailSection.vue'
import EmptyState from '@/components/EmptyState.vue'
import FormSwitch from '@/components/form/FormSwitch.vue'
import HelpLink from '@/components/HelpLink.vue'
import ReviewDialog from '@/components/ReviewDialog.vue'
import SaveActions from '@/components/SaveActions.vue'
import TableHead from '@/components/TableHead.vue'
import { t } from '@/i18n/text'
import ChannelAddress from './ChannelAddress.vue'
import { publicChoices, sortableField } from './channelDraft'
import { tableCall } from './examples'
import PublicFields from './PublicFields.vue'
import PublicFilter from './PublicFilter.vue'
import RoleRights from './RoleRights.vue'
import StatusPanel from './StatusPanel.vue'
import type { useTableChannelChange } from './useChannelChanges'
import type { TableChannelState } from './useChannelDrafts'
import VisitorPreview from './VisitorPreview.vue'

const props = defineProps<{
    schema: Schema
    state: TableChannelState
    change: ReturnType<typeof useTableChannelChange>
}>()
const emit = defineEmits<{ undo: []; readAgain: [] }>()

const { draft, dirty, placed, failure } = props.state
const { review, busy, save, confirm, cancel } = props.change

const call = computed(() => {
    if (!draft.value?.table.api) return null
    const { name, table } = draft.value
    return tableCall(window.location.origin, name, sortableField(table))
})

const access = computed(() => {
    if (!draft.value) return 'closed'
    const { api, publicRead, roles } = draft.value
    return accessOfTable({ api, roles, public: publicRead ? { fields: [], where: {} } : null })
})

// What the rules typed open, in words.
const sentences = computed(() => {
    if (!draft.value) return []
    const { api, publicRead, where, fields, roles } = draft.value
    if (!api) return [t('channels.apiOff')]
    if (!publicRead) {
        const served = Object.keys(roles).length > 0 ? 'channels.rolesOnly' : 'channels.adminOnly'
        return [t(served)]
    }
    return [
        t(where.length === 0 ? 'channels.everyRecord' : 'channels.filtered'),
        ...(fields.length === 0 ? [t('channels.onlyId')] : [])
    ]
})
</script>

<template>
    <div v-if="draft">
        <TableHead :name="draft.name" :schema="schema" :busy="busy">
            <template #badges>
                <span v-if="dirty" class="badge badge-sm badge-warning max-sm:hidden">{{
                    t('schema.dirty')
                }}</span>
            </template>
            <template #actions>
                <SaveActions
                    :removable="false"
                    :dirty="dirty"
                    :saving="busy"
                    @save="save"
                    @undo="emit('undo')"
                />
            </template>
        </TableHead>
        <div class="flex flex-col gap-4 pt-4">
            <ChangeAlert
                :failure="failure"
                :problems="placed.other"
                @read-again="emit('readAgain')"
            />
            <StatusPanel :access="access">
                <p v-for="sentence in sentences" :key="sentence" class="text-sm" role="status">
                    {{ sentence }}
                </p>
                <template #aside>
                    <fieldset class="contents" :disabled="busy">
                        <FormSwitch v-model="draft.api" :label="t('channels.api')" />
                    </fieldset>
                </template>
            </StatusPanel>
            <div class="@container">
                <div
                    class="grid items-start gap-6"
                    :class="{ '@3xl:grid-cols-[minmax(0,1fr)_minmax(0,20rem)]': draft.publicRead }"
                >
                    <div class="flex min-w-0 flex-col gap-6">
                        <fieldset
                            class="flex min-w-0 flex-col gap-6"
                            :class="{ 'opacity-70': !draft.api }"
                            :disabled="busy"
                        >
                            <DetailSection :title="t('channels.public')">
                                <template #help>
                                    <HelpLink
                                        topic="rules/overview"
                                        :label="t('channels.public')"
                                    />
                                </template>
                                <FormSwitch
                                    v-model="draft.publicRead"
                                    :label="t('channels.publicRead')"
                                />
                                <template v-if="draft.publicRead">
                                    <PublicFields
                                        v-model="draft.fields"
                                        :choices="publicChoices(draft.table)"
                                        :problems="placed.fields"
                                    />
                                    <PublicFilter
                                        v-model="draft.where"
                                        :table="draft.table"
                                        :problems="placed.where"
                                    />
                                </template>
                            </DetailSection>
                            <DetailSection :title="t('channels.roles')">
                                <RoleRights
                                    :key="draft.name"
                                    v-model="draft.roles"
                                    :schema="schema"
                                    :problems="placed.roles"
                                    :served="draft.api"
                                />
                            </DetailSection>
                            <DetailSection :title="t('channels.realtime')">
                                <FormSwitch
                                    v-model="draft.realtime"
                                    :label="t('channels.realtimeOn')"
                                    :name="t('channels.realtime')"
                                />
                                <p class="text-sm text-base-content/65">
                                    {{ t('channels.realtimeHint') }}
                                </p>
                                <p v-if="!draft.api" class="text-sm" role="status">
                                    {{ t('channels.noEffect') }}
                                </p>
                            </DetailSection>
                        </fieldset>
                        <DetailSection :title="t('channels.address')">
                            <ChannelAddress v-if="call" :call="call" />
                            <p v-else class="text-sm text-base-content/65">
                                {{ t('channels.notServed') }}
                            </p>
                        </DetailSection>
                    </div>
                    <VisitorPreview
                        v-if="draft.publicRead"
                        class="@3xl:sticky @3xl:top-20"
                        :state="state"
                    />
                </div>
            </div>
            <ReviewDialog
                :is-open="review !== null"
                :drop="false"
                :lost="review?.lost ?? {}"
                :hidden="review?.hidden ?? []"
                :revoked="review?.revoked ?? []"
                :name="review?.name ?? ''"
                :busy="busy"
                @confirm="confirm"
                @cancel="cancel"
            />
        </div>
    </div>
    <EmptyState v-else :title="t('tables.missingTitle')" :message="t('tables.missingMessage')">
        <BackButton />
    </EmptyState>
</template>
