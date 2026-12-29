import { getJson, sendJson } from './http'

export interface Place {
    x: number
    y: number
}

export type Places = Record<string, Place>

export const getDiagram = async (signal?: AbortSignal): Promise<Places> =>
    (await getJson<{ cards: Places }>('/api/diagram', signal)).cards

export const putDiagram = async (cards: Places): Promise<Places> =>
    (await sendJson<{ cards: Places }>('PUT', '/api/diagram', { cards })).cards
