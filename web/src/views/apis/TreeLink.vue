<script setup lang="ts">
import { RouterLink, type RouteLocationRaw } from 'vue-router'

// The name of an entry of the tree, leading to its page.
defineProps<{ to: RouteLocationRaw; ident?: boolean }>()
</script>

<template>
    <RouterLink
        class="link link-hover inline-flex min-h-8 min-w-0 items-center text-sm font-semibold break-all pointer-coarse:min-h-11"
        :class="{ ident }"
        :to="to"
    >
        <slot />
    </RouterLink>
</template>
