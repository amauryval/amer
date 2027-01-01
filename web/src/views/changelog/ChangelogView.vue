<script setup lang="ts">
import { computed, onMounted, useId } from 'vue'
import type { Release } from '@/changelog/types'
import { useReleases } from '@/changelog/useReleases'
import ChunkLoad from '@/components/ChunkLoad.vue'
import { useVersion } from '@/components/composables/useVersion'
import { t } from '@/i18n/text'
import ReleaseNotes from './ReleaseNotes.vue'

const { releases, failed, load } = useReleases()
const version = useVersion()

const bare = (number: string) => number.replace(/^v/, '')

// What is to come is shown only when it brings something.
const shown = computed(() =>
    releases.value?.filter(
        ({ version, added, changed, fixed }) =>
            version !== null || added.length + changed.length + fixed.length > 0
    )
)

// A development build is none of the releases.
const isInstalled = (release: Release) =>
    release.version !== null &&
    version.value !== null &&
    bare(release.version) === bare(version.value.version)

const installedId = useId()
const jump = () => {
    const target = document.getElementById(installedId)
    target?.scrollIntoView?.({ block: 'start' })
    target?.focus({ preventScroll: true })
}

onMounted(load)
</script>

<template>
    <div class="mx-auto flex w-full max-w-2xl flex-col gap-8 px-3 py-4 text-sm sm:px-6 sm:py-6">
        <ChunkLoad v-if="!shown" :failed="failed" :message="t('changelog.failed')" @retry="load" />
        <div v-else lang="en" class="flex flex-col gap-8 wrap-break-word">
            <button
                v-if="shown.some(isInstalled)"
                type="button"
                class="btn btn-ghost self-start"
                @click="jump"
            >
                {{ t('changelog.jumpInstalled') }}
            </button>
            <ReleaseNotes
                v-for="release in shown"
                :key="release.version ?? 'upcoming'"
                :id="isInstalled(release) ? installedId : undefined"
                :tabindex="isInstalled(release) ? -1 : undefined"
                :release="release"
                :installed="isInstalled(release)"
            />
        </div>
    </div>
</template>
