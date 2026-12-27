<script setup lang="ts">
import { LogIn } from '@lucide/vue'
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { loginUrl } from '@/api/session'
import AlertMessage from '@/components/AlertMessage.vue'
import { t } from '@/i18n/text'

const FAILURES = ['expired', 'refused', 'failed'] as const

const route = useRoute()
const router = useRouter()
const failure = ref<(typeof FAILURES)[number] | null>(null)
const signIn = ref<HTMLAnchorElement | null>(null)

const href = computed(() => loginUrl(router.resolve(route.fullPath).href))

watch(
    () => route.query.sign_in,
    (reason) => {
        if (reason === undefined) return
        failure.value = FAILURES.find((known) => known === reason) ?? null
        void router.replace({ query: { ...route.query, sign_in: undefined }, hash: route.hash })
    },
    { immediate: true }
)

onMounted(() => signIn.value?.focus())
</script>

<template>
    <p class="text-sm text-base-content/70">{{ t('auth.intro') }}</p>
    <AlertMessage v-if="failure" type="error" :message="t(`auth.${failure}`)" />
    <a ref="signIn" :href="href" class="btn btn-primary gap-2">
        <LogIn class="h-4 w-4" aria-hidden="true" />
        {{ t('auth.signIn') }}
    </a>
</template>
