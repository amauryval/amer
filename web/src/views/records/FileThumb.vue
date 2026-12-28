<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { File, FileText, Film, Globe, Image, Music, Video } from '@lucide/vue'
import { thumbnailUrl, type AmerFile } from '@/api/files'

const props = defineProps<{ file: AmerFile }>()

const broken = ref(false)
const source = computed(() => thumbnailUrl(props.file))
watch(source, () => (broken.value = false))

const icon = computed(() => {
    const { type } = props.file
    if (type === 'link/video') return Video
    if (type === 'link/image' || type.startsWith('image/')) return Image
    if (type.startsWith('link/')) return Globe
    if (type.startsWith('video/')) return Film
    if (type.startsWith('audio/')) return Music
    return type === 'application/pdf' || type.startsWith('text/') ? FileText : File
})
</script>

<template>
    <span
        class="flex h-12 w-12 shrink-0 items-center justify-center overflow-hidden rounded-md bg-base-200"
    >
        <img
            v-if="source && !broken"
            :src="source"
            alt=""
            loading="lazy"
            class="h-full w-full object-cover"
            @error="broken = true"
        />
        <component :is="icon" v-else class="h-5 w-5 text-base-content/65" aria-hidden="true" />
    </span>
</template>
