<script setup lang="ts">
import { computed } from 'vue'
import { RotateCw } from '@lucide/vue'
import type { Problem } from '@/api/problems'
import AlertMessage from '@/components/AlertMessage.vue'
import IconButton from '@/components/IconButton.vue'
import { errorText, problemTexts, t } from '@/i18n/text'
import type { Failure } from './useTableDraft'

const props = defineProps<{ failure: Failure | null; problems: Problem[] }>()
const emit = defineEmits<{ readAgain: [] }>()

const lines = computed(() =>
    props.problems.flatMap((problem) => {
        const name = problem.path.split('.').at(-1)
        return problemTexts(problem).map((message) =>
            name ? t('problem.at', { name, message }) : message
        )
    })
)
</script>

<template>
    <AlertMessage v-if="failure" type="error" :message="errorText(failure.code, failure.params)">
        <IconButton
            v-if="failure.code === 'conflict'"
            :icon="RotateCw"
            :label="t('action.readAgain')"
            @click="emit('readAgain')"
        />
    </AlertMessage>
    <AlertMessage v-for="(line, position) in lines" :key="position" type="error" :message="line" />
</template>
