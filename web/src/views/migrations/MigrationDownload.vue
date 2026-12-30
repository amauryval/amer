<script setup lang="ts">
import { Download } from '@lucide/vue'
import { migrationLink } from '@/api/migrations'
import ButtonFace from '@/components/ButtonFace.vue'
import { buttonClasses } from '@/components/buttonTone'
import { t } from '@/i18n/text'

defineProps<{ name: string; named?: boolean }>()
</script>

<template>
    <a
        :class="buttonClasses('plain', named)"
        :href="migrationLink(name)"
        :download="name"
        :title="t('migrations.download')"
        :aria-label="t('migrations.download')"
    >
        <ButtonFace
            tone="plain"
            :icon="Download"
            :label="t('migrations.download')"
            :named="named"
        />
    </a>
</template>
