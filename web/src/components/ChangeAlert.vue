<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import { RotateCw } from '@lucide/vue'
import { MAIN_API } from '@/api/apis'
import type { Problem } from '@/api/problems'
import AlertMessage from './AlertMessage.vue'
import IconButton from './IconButton.vue'
import { failureText, problemTexts, t } from '@/i18n/text'
import type { Failure } from './composables/useDraft'

const props = defineProps<{ failure: Failure | null; problems: Problem[] }>()
const emit = defineEmits<{ readAgain: [] }>()

// The versions of the API a refusal `served` names.
const serving = computed(() => {
    const names = props.failure?.code === 'served' ? props.failure.params.versions : undefined
    return Array.isArray(names) ? names.filter((name) => typeof name === 'string') : []
})
// `v1` is a version of the main API, `shop/v1` of another.
const pageOf = (name: string) => {
    const [api, version] = name.includes('/') ? name.split('/') : [MAIN_API, name]
    return { name: 'api-version', params: { api, version } }
}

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
        <RouterLink
            v-for="name in serving"
            :key="name"
            class="link inline-flex items-center text-sm pointer-coarse:min-h-11"
            :to="pageOf(name)"
            >{{ t('apis.servedBy', { name }) }}</RouterLink
        >
    </AlertMessage>
    <AlertMessage v-for="(line, position) in lines" :key="position" type="error" :message="line" />
</template>
