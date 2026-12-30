<script setup lang="ts">
import { computed, ref } from 'vue'
import { RotateCw } from '@lucide/vue'
import { CSV_TYPE, type CorrectedType } from '@/api/dataFiles'
import AlertMessage from '@/components/AlertMessage.vue'
import IconButton from '@/components/IconButton.vue'
import LoadingSpinner from '@/components/LoadingSpinner.vue'
import { t } from '@/i18n/text'
import ColumnTypeDialog from './ColumnTypeDialog.vue'
import { dataFailureText } from './dataFailure'
import DataHead from './DataHead.vue'
import DataRows from './DataRows.vue'
import { useDataFile } from './useDataFile'

const props = defineProps<{ id: string }>()

const { file, table, failure, saving, message, revision, refresh, correct } = useDataFile(props.id)

const editing = ref<string | null>(null)
const column = computed(() => table.value?.columns.find(({ name }) => name === editing.value))

const edit = (name: string) => {
    message.value = ''
    editing.value = name
}

const save = async (type: CorrectedType | null) => {
    if (editing.value !== null && (await correct(editing.value, type))) editing.value = null
}
</script>

<template>
    <div class="flex h-full flex-col gap-2 p-3 sm:p-4">
        <DataHead :file="file" :rows="table?.rows ?? null" />
        <AlertMessage
            v-if="failure"
            type="error"
            :message="dataFailureText(failure.code, failure.params)"
        >
            <IconButton
                tone="plain"
                named
                :icon="RotateCw"
                :label="t('common.retry')"
                @click="refresh"
            />
        </AlertMessage>
        <DataRows
            v-if="table"
            :id="id"
            :table="table"
            :correctable="file?.type === CSV_TYPE"
            :revision="revision"
            @refresh="refresh"
            @type="edit"
        />
        <LoadingSpinner v-else-if="!failure" :message="t('data.reading')" />
        <ColumnTypeDialog
            v-if="column"
            :id="id"
            :key="column.name"
            :column="column"
            :saving="saving"
            :message="message"
            @save="save"
            @close="editing = null"
        />
    </div>
</template>
