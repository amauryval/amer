<script setup lang="ts">
import { ChevronLeft, Search } from '@lucide/vue'
import { t } from '@/i18n/text'
import IconButton from './IconButton.vue'

defineProps<{
    hasSelection: boolean
    searchPlaceholder: string
    emptyDetailMessage: string
}>()
defineEmits<{ close: [] }>()

const query = defineModel<string>('query', { required: true })
</script>

<!-- Below lg, one pane at a time: the list without a selection, the detail with one. -->
<template>
    <div class="flex h-full min-h-0 flex-col gap-5 lg:flex-row">
        <div
            class="min-h-0 flex-1 flex-col gap-3 lg:flex lg:w-72 lg:flex-none"
            :class="hasSelection ? 'hidden' : 'flex'"
        >
            <div class="flex shrink-0 items-center gap-2">
                <label class="input input-sm w-auto min-w-0 grow">
                    <Search class="h-4 w-4 opacity-50" aria-hidden="true" />
                    <input
                        v-model="query"
                        type="search"
                        :placeholder="searchPlaceholder"
                        :aria-label="searchPlaceholder"
                    />
                </label>
                <slot name="create" />
            </div>
            <div class="flex min-h-0 flex-1 flex-col gap-2 overflow-y-auto pr-1">
                <slot name="list" />
            </div>
        </div>
        <div
            class="min-h-0 min-w-0 flex-1 flex-col overflow-hidden rounded-lg border border-base-content/10"
            :class="hasSelection ? 'flex' : 'hidden lg:flex'"
        >
            <div v-if="hasSelection" class="shrink-0 px-3 pt-3 lg:hidden">
                <IconButton
                    :icon="ChevronLeft"
                    :label="t('action.back')"
                    variant="ghost"
                    @click="$emit('close')"
                />
            </div>
            <div class="min-h-0 flex-1 overflow-y-auto px-3 py-4 sm:px-4 lg:px-6">
                <slot v-if="hasSelection" name="detail" />
                <p
                    v-else
                    class="flex h-40 items-center justify-center text-sm text-base-content/65"
                >
                    {{ emptyDetailMessage }}
                </p>
            </div>
        </div>
    </div>
</template>
