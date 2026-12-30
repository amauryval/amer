<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { FileUp } from '@lucide/vue'
import type { AmerFile } from '@/api/files'
import BaseModal from '@/components/BaseModal.vue'
import IconButton from '@/components/IconButton.vue'
import { t } from '@/i18n/text'
import { importedRoute } from '@/views/table-copy/copyRoute'
import ImportSending from './ImportSending.vue'

// A table made of a file, sent for that alone.
defineProps<{ named?: boolean }>()

const router = useRouter()
const importing = ref(false)

const sent = async ({ id }: AmerFile) => {
    // Closed first: what is not saved may be asked about.
    importing.value = false
    await router.push(importedRoute(id))
}
</script>

<template>
    <IconButton
        tone="plain"
        :named="named"
        :class="{ 'border border-(--edge)': named }"
        :icon="FileUp"
        :label="t('tableCopy.import.title')"
        @click="importing = true"
    />
    <BaseModal :is-open="importing" :title="t('tableCopy.import.title')" @close="importing = false">
        <ImportSending @sent="sent" />
    </BaseModal>
</template>
