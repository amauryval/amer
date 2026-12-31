<script setup lang="ts">
import { computed } from 'vue'
import { ChevronRight, TriangleAlert } from '@lucide/vue'
import { RouterLink } from 'vue-router'
import BeaconMark from '@/components/BeaconMark.vue'
import { LOCALE } from '@/i18n/locale'
import { formatDate } from '@/i18n/formats'
import { countText, t } from '@/i18n/text'
import type { WatchPoint } from './watchPoints'

const props = defineProps<{
    points: WatchPoint[]
    // When the watch was last read, null before it ever was.
    readAt: Date | null
    unread: boolean
    remoteAt?: string
    latestLocalOnly: boolean
    // The server does not answer.
    down: boolean
}>()

const troubled = computed(() => props.points.length > 0 || props.unread)
// Out only until the watch is first read.
const lit = computed(() => props.down || troubled.value || !!props.readAt)
const light = computed(() => {
    if (props.down) return '[--color-beacon:var(--color-error)]'
    return troubled.value ? '[--color-beacon:var(--color-warning)]' : ''
})

const relativeTime = new Intl.RelativeTimeFormat(LOCALE)

const remoteAge = computed(() => {
    if (!props.remoteAt || !props.readAt) return ''
    const minutes = Math.max(
        0,
        Math.floor((props.readAt.getTime() - Date.parse(props.remoteAt)) / 60_000)
    )
    if (minutes >= 1440) return relativeTime.format(-Math.floor(minutes / 1440), 'day')
    if (minutes >= 60) return relativeTime.format(-Math.floor(minutes / 60), 'hour')
    return relativeTime.format(-minutes, 'minute')
})

const verdict = computed(() => {
    if (props.points.length > 0) return countText('state.points', props.points.length)
    if (props.unread) return t('state.unread')
    return t(props.readAt ? 'state.well' : 'state.checking')
})
</script>

<template>
    <section
        aria-labelledby="watch-title"
        data-theme="ink"
        class="night-sea overflow-hidden rounded-box text-night-content"
    >
        <div class="flex flex-col gap-4 p-5 sm:flex-row sm:gap-8 sm:p-8">
            <div
                class="relative flex h-14 w-14 shrink-0 items-center justify-center sm:h-28 sm:w-28"
                :class="light"
            >
                <div v-if="lit" class="beacon-sweep absolute -inset-6" aria-hidden="true" />
                <BeaconMark
                    :lit="lit"
                    class="relative h-14 w-14 sm:h-24 sm:w-24"
                    :class="{ 'text-night-muted [&_circle]:opacity-40': !lit }"
                />
            </div>
            <div class="flex min-w-0 flex-1 flex-col justify-center gap-2">
                <h2 id="watch-title" class="eyebrow">{{ t('state.watch') }}</h2>
                <p
                    role="status"
                    class="text-2xl leading-tight font-semibold tracking-tight text-balance sm:text-3xl lg:text-4xl"
                >
                    {{ verdict }}
                </p>
                <p v-if="unread && points.length > 0" class="text-sm text-night-muted">
                    {{ t('state.unread') }}
                </p>
                <p v-if="remoteAt && remoteAge" class="text-sm text-night-muted">
                    <RouterLink :to="{ name: 'archives' }" class="underline">{{
                        t('state.remoteArchive', { time: formatDate(remoteAt), age: remoteAge })
                    }}</RouterLink>
                    <template v-if="latestLocalOnly"> {{ t('archives.notSent') }}</template>
                </p>
                <p v-if="readAt" class="text-sm text-night-muted">
                    {{ t('state.checked', { time: formatDate(readAt, 'time') }) }}
                </p>
            </div>
        </div>
        <ul
            v-if="points.length > 0"
            class="divide-y divide-night-content/12 border-t border-night-content/12"
        >
            <li v-for="point in points" :key="point.key">
                <component
                    :is="point.to ? RouterLink : 'div'"
                    v-bind="point.to ? { to: point.to } : {}"
                    class="flex min-h-12 items-center gap-3 px-5 py-2.5 sm:px-8"
                    :class="{
                        'hover:bg-night-content/8 focus-visible:-outline-offset-2': point.to
                    }"
                >
                    <TriangleAlert class="h-4 w-4 shrink-0 text-warning" aria-hidden="true" />
                    <span class="min-w-0 flex-1 text-[0.9375rem] wrap-anywhere">{{
                        point.text
                    }}</span>
                    <ChevronRight
                        v-if="point.to"
                        class="h-4 w-4 shrink-0 text-night-muted"
                        aria-hidden="true"
                    />
                </component>
            </li>
        </ul>
        <div class="chart-edge chart-edge-night" aria-hidden="true" />
    </section>
</template>
