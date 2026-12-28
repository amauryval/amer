<script setup lang="ts">
import { computed, watch } from 'vue'
import { ChevronDown, RotateCw } from '@lucide/vue'
import type { AmerFile } from '@/api/files'
import AlertMessage from '@/components/AlertMessage.vue'
import BaseModal from '@/components/BaseModal.vue'
import { takesType } from '@/components/fileKinds'
import IconButton from '@/components/IconButton.vue'
import LoadingSpinner from '@/components/LoadingSpinner.vue'
import { errorText, t } from '@/i18n/text'
import { detailText } from './fileTexts'
import FileThumb from './FileThumb.vue'
import { useFilePages } from './useFilePages'

const props = defineProps<{
    isOpen: boolean
    accept: string[] | undefined
    excluded: string[]
}>()
const emit = defineEmits<{ choose: [file: AmerFile]; close: [] }>()

const { query, items, next, loading, errorCode, open, type, more, retry, cancel } = useFilePages()

watch(
    () => props.isOpen,
    (opened) => (opened ? void open() : cancel())
)

const offered = computed(
    () =>
        items.value?.filter(
            (file) => takesType(props.accept, file.type) && !props.excluded.includes(file.id)
        ) ?? []
)

const onInput = (event: Event) => {
    if (event.target instanceof HTMLInputElement) type(event.target.value)
}
</script>

<template>
    <BaseModal :is-open="isOpen" :title="t('files.pickerTitle')" @close="emit('close')">
        <div class="flex flex-col gap-3">
            <input
                :value="query"
                class="input input-sm w-full"
                type="search"
                autocomplete="off"
                :aria-label="t('files.search')"
                :placeholder="t('files.search')"
                @input="onInput"
            />
            <AlertMessage v-if="errorCode" type="error" :message="errorText(errorCode)">
                <IconButton
                    tone="open"
                    :icon="RotateCw"
                    :label="t('common.retry')"
                    @click="retry"
                />
            </AlertMessage>
            <ul
                v-if="offered.length > 0"
                class="grid gap-1 sm:grid-cols-2"
                :aria-label="t('files.results')"
            >
                <li v-for="file in offered" :key="file.id" class="min-w-0">
                    <button
                        type="button"
                        class="flex w-full cursor-pointer items-center gap-2 rounded-md border border-base-content/10 p-2 text-left hover:bg-base-content/8"
                        :aria-label="t('files.pick', { name: file.name })"
                        @click="emit('choose', file)"
                    >
                        <FileThumb :file="file" />
                        <span class="flex min-w-0 flex-col">
                            <span class="truncate text-sm">{{ file.name }}</span>
                            <span class="truncate text-xs text-base-content/65">{{
                                detailText(file)
                            }}</span>
                            <span v-if="file.private" class="badge badge-sm">{{
                                t('files.privateBadge')
                            }}</span>
                        </span>
                    </button>
                </li>
            </ul>
            <LoadingSpinner v-if="loading" :message="t('common.loading')" />
            <p v-else-if="items && offered.length === 0" class="text-sm" role="status">
                {{ query ? t('files.noneNamed', { typed: query }) : t('files.none') }}
            </p>
            <IconButton
                v-if="next"
                tone="move"
                class="self-center"
                :icon="ChevronDown"
                :label="t('files.more')"
                :disabled="loading"
                @click="more"
            />
        </div>
    </BaseModal>
</template>
