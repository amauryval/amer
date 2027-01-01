// What the search finds: tables, functions and pages, by a part of their name.
import type { Component } from 'vue'
import type { RouteLocationRaw } from 'vue-router'
import type { Schema } from '@/api/schema'
import { accessOfTable, type Access } from '@/components/access'
import { fold } from '@/components/fold'
import { t } from '@/i18n/text'
import { NAV_ENTRIES } from '@/router'

export interface SearchResult {
    label: string
    to: RouteLocationRaw
    // A table says who may read it, a page has its icon.
    access?: Access
    destination?: string
    icon?: Component
    hue?: string
}

export interface SearchGroup {
    id: 'tables' | 'functions' | 'pages'
    title: string
    results: SearchResult[]
}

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
        icon: entry.icon,
        hue: entry.hue
    }))

// The groups holding a match, in the order shown.
export const searchGroups = (schema: Schema | null, query: string): SearchGroup[] => {
    const wanted = fold(query.trim())
    const groups: SearchGroup[] = [
        { id: 'tables', title: t('search.tables'), results: tableResults(schema) },
        { id: 'functions', title: t('search.functions'), results: functionResults(schema) },
        { id: 'pages', title: t('search.pages'), results: pageResults() }
    ]
    return groups
        .map((group) => ({
            ...group,
            results: group.results.filter(({ label }) => fold(label).includes(wanted))
        }))
        .filter(({ results }) => results.length > 0)
        .map((group) => {
            if (group.id !== 'tables' || !wanted) return group
            return {
                ...group,
                results: group.results.flatMap((result) => [
                    result,
                    {
                        ...result,
                        destination: t('tables.tabStructure'),
                        to: { name: 'table', params: { table: result.label } }
                    },
                    {
                        ...result,
                        destination: t('tables.tabChannel'),
                        to: { name: 'channel-table', params: { table: result.label } }
                    }
                ])
            }
        })
}
