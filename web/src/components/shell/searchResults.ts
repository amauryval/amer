// What the search finds: tables, functions and pages, by a part of their name.
import type { Component } from 'vue'
import type { RouteLocationRaw } from 'vue-router'
import type { Schema } from '@/api/schema'
import { accessOfTable, type Access } from '@/components/access'
import { t } from '@/i18n/text'
import { NAV_ENTRIES } from '@/router'

export interface SearchResult {
    label: string
    to: RouteLocationRaw
    // A table says who may read it, a page has its icon.
    access?: Access
    icon?: Component
}

export interface SearchGroup {
    id: 'tables' | 'functions' | 'pages'
    title: string
    results: SearchResult[]
}

const plain = (text: string) =>
    text
        .normalize('NFD')
        .replace(/\p{Diacritic}/gu, '')
        .toLowerCase()

const byName = <T>(record: Record<string, T>): [string, T][] =>
    Object.entries(record).sort(([a], [b]) => a.localeCompare(b))

const tableResults = (schema: Schema | null): SearchResult[] =>
    byName(schema?.tables ?? {}).map(([name, table]) => ({
        label: name,
        to: { name: 'records-table', params: { table: name } },
        access: accessOfTable(table)
    }))

const functionResults = (schema: Schema | null): SearchResult[] =>
    byName(schema?.functions ?? {}).map(([name]) => ({
        label: name,
        to: { name: 'channel-function', params: { name } }
    }))

const pageResults = (): SearchResult[] =>
    NAV_ENTRIES.map((entry) => ({
        label: t(entry.labelKey),
        to: { name: entry.name },
        icon: entry.icon
    }))

// The groups holding a match, in the order shown.
export const searchGroups = (schema: Schema | null, query: string): SearchGroup[] => {
    const wanted = plain(query.trim())
    const groups: SearchGroup[] = [
        { id: 'tables', title: t('search.tables'), results: tableResults(schema) },
        { id: 'functions', title: t('search.functions'), results: functionResults(schema) },
        { id: 'pages', title: t('search.pages'), results: pageResults() }
    ]
    return groups
        .map((group) => ({
            ...group,
            results: group.results.filter(({ label }) => plain(label).includes(wanted))
        }))
        .filter(({ results }) => results.length > 0)
}
