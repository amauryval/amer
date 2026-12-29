<script setup lang="ts">
import { onBeforeUnmount, ref, watch } from 'vue'
import { Copy } from '@lucide/vue'
import { ApiError } from '@/api/http'
import { getMigrationText } from '@/api/migrations'
import AlertMessage from '@/components/AlertMessage.vue'
import BaseModal from '@/components/BaseModal.vue'
import { useCopy } from '@/components/composables/useCopy'
import IconButton from '@/components/IconButton.vue'
import LoadingSpinner from '@/components/LoadingSpinner.vue'
import { errorText, t } from '@/i18n/text'
import MigrationDownload from './MigrationDownload.vue'

// Open while a name is given.
const props = defineProps<{ name: string | null }>()
defineEmits<{ close: [] }>()

const copy = useCopy()
const text = ref<string | null>(null)
const errorCode = ref<string | null>(null)
let underWay: AbortController | null = null

const load = async (name: string | null) => {
    underWay?.abort()
    text.value = null
    errorCode.value = null
    if (name === null) return
    const controller = new AbortController()
    underWay = controller
    try {
        const read = await getMigrationText(name, controller.signal)
        if (!controller.signal.aborted) text.value = read
    } catch (error) {
        if (controller.signal.aborted) return
        errorCode.value = error instanceof ApiError ? error.code : 'unknown'
    }
}

watch(() => props.name, load, { immediate: true })
onBeforeUnmount(() => underWay?.abort())
</script>

<template>
    <BaseModal :is-open="name !== null" :title="name ?? ''" @close="$emit('close')">
        <AlertMessage v-if="errorCode" type="error" :message="errorText(errorCode)" />
        <pre
            v-else-if="text !== null"
            tabindex="0"
            class="max-h-[60dvh] overflow-auto rounded-md bg-base-200 p-3 font-mono text-xs"
            >{{ text }}</pre
        >
        <LoadingSpinner v-else :message="t('common.loading')" />
        <template v-if="name !== null" #footer>
            <IconButton
                v-if="text !== null"
                tone="plain"
                named
                :icon="Copy"
                :label="t('migrations.copy')"
                @click="copy(text)"
            />
            <MigrationDownload :name="name" named />
        </template>
    </BaseModal>
</template>
