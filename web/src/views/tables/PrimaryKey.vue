<script setup lang="ts">
import { KeyRound } from '@lucide/vue'
import { t } from '@/i18n/text'
import { FIELD_HUES } from '@/components/iconHues'
import { LEDGER_CELL, LEDGER_LINE } from './ledger'

const COLUMN = 'id'
</script>

<template>
    <li :class="LEDGER_LINE">
        <span :class="LEDGER_CELL">
            <KeyRound
                class="h-3.5 w-3.5 shrink-0"
                :class="FIELD_HUES.relation"
                aria-hidden="true"
            />
        </span>
        <span class="ident font-semibold" :class="LEDGER_CELL">{{ COLUMN }}</span>
        <span class="text-base-content/65" :class="LEDGER_CELL">{{ t('tables.primaryKey') }}</span>
    </li>
</template>
