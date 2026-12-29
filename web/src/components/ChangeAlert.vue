<script setup lang="ts">
import { computed } from 'vue'
import { RotateCw } from '@lucide/vue'
import type { Problem } from '@/api/problems'
import AlertMessage from './AlertMessage.vue'
import IconButton from './IconButton.vue'
import { failureText, problemTexts, t } from '@/i18n/text'
import type { Failure } from './composables/useDraft'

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
    <AlertMessage v-if="failure" type="error" :message="failureText(failure.code, failure.params)">
        <IconButton
            tone="plain"
            named
            v-if="failure.code === 'conflict'"
            :icon="RotateCw"
            :label="t('action.readAgain')"
            @click="emit('readAgain')"
        />
    </AlertMessage>
    <AlertMessage v-for="(line, position) in lines" :key="position" type="error" :message="line" />
</template>
