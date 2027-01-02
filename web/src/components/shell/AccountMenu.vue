<script setup lang="ts">
import { FlaskConical } from '@lucide/vue'
import { useTemplateRef } from 'vue'
import { appHomePath } from '@/api/address'
import SignOutForm from '@/components/SignOutForm.vue'
import { t } from '@/i18n/text'
import ThemeSelector from './ThemeSelector.vue'
import UserAvatarBadge from './UserAvatarBadge.vue'
import { useDismiss } from './useDismiss'

defineProps<{ userName: string; isSimulated: boolean }>()

const root = useTemplateRef<HTMLElement>('root')
const trigger = useTemplateRef<HTMLButtonElement>('trigger')
const { isOpen, toggle, closeOnFocusOut } = useDismiss(root, trigger)
const home = appHomePath()
</script>

<template>
    <div
        ref="root"
        class="relative shrink-0 outline-none"
        tabindex="-1"
        @focusout="closeOnFocusOut"
    >
        <button
            ref="trigger"
            type="button"
            class="btn btn-ghost btn-circle"
            :title="t('auth.accountMenu')"
            :aria-label="t('auth.accountMenu')"
            :aria-expanded="isOpen"
            aria-controls="account-panel"
            @click="toggle"
        >
            <UserAvatarBadge :name="userName" />
        </button>

        <div
            v-if="isOpen"
            id="account-panel"
            class="panel pop-in absolute top-full right-0 z-50 mt-2 w-64 overflow-hidden rounded-box shadow-xl"
        >
            <div class="flex items-center justify-between gap-2 border-b border-(--rule) px-4 py-3">
                <div class="flex min-w-0 items-center gap-3">
                    <UserAvatarBadge :name="userName" size="sm" />
                    <div class="flex min-w-0 flex-col">
                        <span
                            class="truncate text-sm font-semibold"
                            :title="t('auth.signedInAs', { name: userName })"
                            >{{ userName }}</span
                        >
                        <span
                            v-if="isSimulated"
                            class="flex items-center gap-1 text-xs text-base-content/70"
                        >
                            <FlaskConical class="h-3 w-3 shrink-0" aria-hidden="true" />
                            {{ t('auth.simulated') }}
                        </span>
                    </div>
                </div>
                <SignOutForm />
            </div>
            <div v-if="home" class="flex min-h-11 items-center px-4 text-sm">
                <a :href="home" class="link link-hover font-medium">
                    {{ t('shell.appHome') }}
                </a>
            </div>
            <p class="eyebrow px-3 pb-1 pt-3">{{ t('theme.title') }}</p>
            <div class="px-2 pb-2">
                <ThemeSelector class="w-full" />
            </div>
        </div>
    </div>
</template>
