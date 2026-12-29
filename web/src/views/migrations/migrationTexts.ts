import type { Migration, MigrationList } from '@/api/migrations'

const NAME = /^\d{8}-\d{6}_(.+)\.sql$/

// The part of the name that says what was done: table and field names make it no sentence.
export const migrationSlug = (name: string): string => NAME.exec(name)?.[1] ?? name

// Made here and missing from what the application gives: the next update stops without it.
export const isWaiting = ({ origin, missing }: Migration): boolean => origin === 'admin' && missing

export const waitingMigrations = ({ given, applied }: MigrationList): Migration[] =>
    given ? applied.filter(isWaiting) : []
