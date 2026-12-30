import { mount, RouterLinkStub, type VueWrapper } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import type { Component } from 'vue'
import { Columns3, Download, MapPin, Save, Table2, Undo2, X } from '@lucide/vue'
import type { FieldType, Shape } from '@/api/schema'
import ButtonFace from '@/components/ButtonFace.vue'
import type { ButtonTone } from '@/components/buttonTone'
import FieldTypeIcon from '@/components/FieldTypeIcon.vue'
import { HUE } from '@/components/iconHues'
import SidebarEntry from '@/components/shell/SidebarEntry.vue'
import { NAV_ENTRIES } from '@/router'

const setupFace = (icon: Component, tone: ButtonTone) =>
    mount(ButtonFace, { props: { icon, label: 'items', tone } })

const setupType = (props: { type: FieldType; shape?: Shape }) => mount(FieldTypeIcon, { props })

const setupEntry = (active: boolean) =>
    mount(SidebarEntry, {
        props: {
            label: 'items',
            icon: Table2,
            hue: HUE.sky,
            to: '/tables',
            active,
            reduced: false
        },
        global: { stubs: { RouterLink: RouterLinkStub } }
    })

const svgOf = (wrapper: VueWrapper) => wrapper.get('svg')

const hueOf = (wrapper: VueWrapper) => wrapper.get('[role="img"]').classes()

describe('the icon of a button', () => {
    it.each<[string, Component, string]>([
        ['Table2', Table2, HUE.sky],
        ['Save', Save, HUE.violet],
        ['Undo2', Undo2, HUE.orange],
        ['Download', Download, HUE.pink],
        ['Columns3', Columns3, HUE.green],
        ['MapPin', MapPin, HUE.teal]
    ])('takes the hue of the family of %s on a plain button', (_name, icon, hue) => {
        expect(svgOf(setupFace(icon, 'plain')).classes()).toContain(hue)
    })

    it('takes the colour of the text when its icon is of no family', () => {
        expect(svgOf(setupFace(X, 'plain')).classes()).toContain('text-base-content')
    })

    it.each<ButtonTone>(['main', 'danger', 'remove'])(
        'has no hue on the icon of a %s button',
        (tone) => {
            expect(svgOf(setupFace(Save, tone)).attributes('class')).not.toMatch(/text-hue-/)
        }
    )
})

describe('the icon of a field type', () => {
    it.each<[FieldType, string]>([
        ['text', HUE.sky],
        ['integer', HUE.green],
        ['date', HUE.orange],
        ['relation', HUE.violet],
        ['file', HUE.pink],
        ['geometry', HUE.teal]
    ])('takes the hue of the family of %s', (type, hue) => {
        expect(hueOf(setupType({ type }))).toContain(hue)
    })

    it.each<Shape>(['point', 'linestring', 'polygon', 'geometrycollection'])(
        'is teal for a %s',
        (shape) => {
            expect(hueOf(setupType({ type: 'geometry', shape }))).toContain(HUE.teal)
        }
    )
})

describe('the navigation', () => {
    it('gives no entry the hue of its neighbour', () => {
        const sameAsNext = NAV_ENTRIES.filter(
            (entry, index) => entry.hue === NAV_ENTRIES[index + 1]?.hue
        )

        expect(sameAsNext.map(({ name }) => name)).toEqual([])
    })

    it('gives the active entry the beacon, not its hue', () => {
        const classes = svgOf(setupEntry(true)).classes()

        expect(classes).toContain('text-beacon')
        expect(classes).not.toContain(HUE.sky)
    })

    it('keeps the hue of an entry that is not active', () => {
        expect(svgOf(setupEntry(false)).classes()).toContain(HUE.sky)
    })
})
