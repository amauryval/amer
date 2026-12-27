import { getJson } from './http'

export interface Version {
    version: string
    commit: string
    build_date: string
}

export const getVersion = (): Promise<Version> => getJson('/api/version')
