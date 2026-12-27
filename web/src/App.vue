<script setup lang="ts">
import { displayName, isSimulated } from './api/session'
import AdminShell from './components/shell/AdminShell.vue'
import { useSession } from './components/shell/useSession'
import LoadingSpinner from './components/LoadingSpinner.vue'
import { t } from './i18n/text'
import AccessScreen from './views/sign-in/AccessScreen.vue'
import NotAdministratorView from './views/sign-in/NotAdministratorView.vue'
import SignInView from './views/sign-in/SignInView.vue'
import UnavailableView from './views/sign-in/UnavailableView.vue'

const { state, retry } = useSession()
</script>

<template>
    <div class="relative flex h-dvh overflow-hidden bg-base-100">
        <div class="app-canvas" aria-hidden="true" />
        <AdminShell
            v-if="state.kind === 'administrator'"
            :user-name="displayName(state.session)"
            :is-simulated="isSimulated(state.session)"
        />
        <AccessScreen v-else>
            <LoadingSpinner v-if="state.kind === 'loading'" :message="t('common.loading')" />
            <SignInView v-else-if="state.kind === 'signedOut'" />
            <NotAdministratorView
                v-else-if="state.kind === 'notAdministrator'"
                :user-name="displayName(state.session)"
            />
            <UnavailableView v-else :code="state.code" @retry="retry" />
        </AccessScreen>
    </div>
</template>
