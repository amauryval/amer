// The background of the map, from the address the settings hold.
import type { StyleSpecification } from 'maplibre-gl'
import { IGN_ATTRIBUTION } from '@/components/mapStyles'

export interface Background {
    // The address of a MapLibre style, or of image tiles; '' for none.
    address: string
    attribution?: string
}

const TILE_PARTS = ['{z}', '{x}', '{y}']

export const isImageTiles = (address: string) => TILE_PARTS.every((part) => address.includes(part))

const hostOf = (address: string): string => {
    try {
        return new URL(address).hostname
    } catch {
        return ''
    }
}

// A style tells its own attribution, image tiles none: their provider is named.
export const backgroundOf = (address: string): Background => {
    if (address === '') return { address }
    const host = hostOf(address)
    if (host === 'data.geopf.fr') return { address, attribution: IGN_ATTRIBUTION }
    return isImageTiles(address) ? { address, attribution: host } : { address }
}

export const plainStyle = (color: string): StyleSpecification => ({
    version: 8,
    sources: {},
    layers: [{ id: 'amer-plain', type: 'background', paint: { 'background-color': color } }]
})

const IMAGE_MAX_ZOOM = 19

export const styleOf = ({ address }: Background, color: string): string | StyleSpecification => {
    if (address === '') return plainStyle(color)
    if (!isImageTiles(address)) return address
    const plain = plainStyle(color)
    return {
        ...plain,
        sources: {
            background: {
                type: 'raster',
                tiles: [address],
                tileSize: 256,
                maxzoom: IMAGE_MAX_ZOOM
            }
        },
        layers: [...plain.layers, { id: 'background', type: 'raster', source: 'background' }]
    }
}
