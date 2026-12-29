<script setup lang="ts">
import { Download } from '@lucide/vue'
import { migrationUrl } from '@/api/migrations'
import ButtonFace from '@/components/ButtonFace.vue'
import { buttonClasses } from '@/components/buttonTone'
import { t } from '@/i18n/text'

defineProps<{ name: string; named?: boolean }>()
</script>

<template>
    <a
        :class="buttonClasses('plain', named)"
        :href="migrationUrl(name)"
        :download="name"
        :title="t('migrations.download')"
        :aria-label="t('migrations.download')"
    >
        <ButtonFace :icon="Download" :label="t('migrations.download')" :named="named" />
    </a>
</template>
