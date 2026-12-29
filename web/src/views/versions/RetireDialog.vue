<script setup lang="ts">
import { computed, ref, useId, watch } from 'vue'
import { Check, Undo2 } from '@lucide/vue'
import type { Retirement, VersionList } from '@/api/versions'
import AlertMessage from '@/components/AlertMessage.vue'
import BaseModal from '@/components/BaseModal.vue'
import FormSelect from '@/components/form/FormSelect.vue'
import IconButton from '@/components/IconButton.vue'
import { countText, t } from '@/i18n/text'
import { lastUseText } from './versionTexts'

// A version read since then still has applications.
const RECENT_MS = 30 * 24 * 3600 * 1000
const CHOICES = [
    { how: 'deprecate', label: 'versions.deprecate', hint: 'versions.deprecateHint' },
    { how: 'delete', label: 'versions.delete', hint: 'versions.deleteHint' }
] as const

const props = defineProps<{ isOpen: boolean; list: VersionList; busy: boolean }>()
const emit = defineEmits<{ close: []; retire: [keep: string, how: Retirement] }>()

const chosen = ref('')
const how = ref<Retirement>('deprecate')
const name = useId()

watch(
    () => props.isOpen,
    () => {
        chosen.value = props.list.current
        how.value = 'deprecate'
    },
    { immediate: true }
)

// Keeping the oldest would retire nothing.
const options = computed(() => [
    { value: props.list.current, label: t('versions.currentOption', { name: props.list.current }) },
    ...props.list.versions
        .slice(1)
        .reverse()
        .map((one) => ({ value: one.name, label: one.name }))
])
// The current one when the one chosen is no longer among them, the list read again.
const keep = computed({
    get: () =>
        options.value.some((one) => one.value === chosen.value) ? chosen.value : props.list.current,
    set: (name: string) => (chosen.value = name)
})

// Those before the one kept, the latest first. The current one comes after them all.
const concerned = computed(() => {
    const { versions } = props.list
    const kept = versions.findIndex((one) => one.name === keep.value)
    return versions.slice(0, kept < 0 ? versions.length : kept).reverse()
})

const recent = computed(() =>
    concerned.value.filter(
        ({ last_used_at }) => !!last_used_at && Date.now() - Date.parse(last_used_at) < RECENT_MS
    )
)

const action = computed(() => {
    const key = how.value === 'delete' ? 'versions.deleteCount' : 'versions.deprecateCount'
    return countText(key, concerned.value.length)
})

const useless = computed(
    () => how.value === 'deprecate' && concerned.value.every((one) => !!one.deprecated_at)
)
</script>

<template>
    <BaseModal :is-open="isOpen" :title="t('versions.retire')" @close="emit('close')">
        <div class="flex flex-col gap-4 text-sm">
            <FormSelect v-model="keep" :label="t('versions.keep')" :options="options" />
            <section>
                <h3 class="eyebrow">{{ t('versions.concerned') }}</h3>
                <ul class="divide-y divide-(--rule)">
                    <li
                        v-for="version in concerned"
                        :key="version.name"
                        class="flex flex-wrap items-center gap-x-3 gap-y-1 py-1"
                    >
                        <span class="ident font-semibold">{{ version.name }}</span>
                        <span class="text-xs text-base-content/65">{{ lastUseText(version) }}</span>
                        <span v-if="version.deprecated_at" class="badge badge-sm badge-warning">{{
                            t('versions.deprecated')
                        }}</span>
                    </li>
                </ul>
            </section>
            <fieldset class="flex flex-col">
                <legend class="sr-only">{{ t('versions.how') }}</legend>
                <label
                    v-for="choice in CHOICES"
                    :key="choice.how"
                    class="flex min-h-11 cursor-pointer items-start gap-3 py-1"
                >
                    <input
                        v-model="how"
                        type="radio"
                        class="radio radio-sm mt-0.5"
                        :name="name"
                        :value="choice.how"
                    />
                    <span class="flex min-w-0 flex-col">
                        <span class="font-medium">{{ t(choice.label) }}</span>
                        <span class="text-xs text-base-content/65">{{ t(choice.hint) }}</span>
                    </span>
                </label>
            </fieldset>
            <AlertMessage
                v-if="how === 'delete' && recent.length > 0"
                type="warning"
                :message="
                    t(
                        'versions.recentlyUsed',
                        { names: recent.map((one) => one.name).join(', ') },
                        recent.length
                    )
                "
            />
        </div>
        <template #footer>
            <IconButton
                tone="plain"
                named
                :icon="Undo2"
                :label="t('action.cancel')"
                @click="emit('close')"
            />
            <IconButton
                :tone="how === 'delete' ? 'danger' : 'main'"
                named
                :icon="Check"
                :label="action"
                :disabled="busy || useless"
                @click="emit('retire', keep, how)"
            />
        </template>
    </BaseModal>
</template>
