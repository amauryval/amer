<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ArchiveRestore, Undo2 } from '@lucide/vue'
import type { Archive } from '@/api/archives'
import BaseModal from '@/components/BaseModal.vue'
import FormInput from '@/components/form/FormInput.vue'
import IconButton from '@/components/IconButton.vue'
import { formatDate } from '@/i18n/formats'
import { t } from '@/i18n/text'

const props = defineProps<{ archive: Archive | null; busy: boolean }>()
const emit = defineEmits<{ close: []; confirm: [name: string] }>()

const typed = ref('')
const confirmed = computed(() => typed.value === t('archives.word'))

watch(
    () => props.archive?.name,
    () => (typed.value = '')
)

const confirm = () => {
    if (props.archive && confirmed.value && !props.busy) emit('confirm', props.archive.name)
}
</script>

<template>
    <BaseModal
        :is-open="archive !== null"
        :title="t('archives.restoreTitle')"
        @close="emit('close')"
    >
        <div v-if="archive" class="flex flex-col gap-2">
            <p class="font-semibold">
                {{ t('archives.restoreOf', { time: formatDate(archive.made_at) }) }}
            </p>
            <p>{{ t('archives.lost') }}</p>
            <p>{{ t('archives.savedFirst') }}</p>
            <p>{{ t('archives.cut') }}</p>
            <FormInput
                v-model="typed"
                :label="t('archives.typeWord', { word: t('archives.word') })"
                @keydown.enter.prevent="confirm"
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
                tone="danger"
                named
                :icon="ArchiveRestore"
                :label="t('archives.confirmRestore')"
                :disabled="!confirmed || busy"
                @click="confirm"
            />
        </template>
    </BaseModal>
</template>
