import { describe, expect, it } from 'vitest'
import { bindGestures } from '../gestures'
import { fakeMap, pointer, setupEditor, type Given } from './editing'

const open = setupEditor()

const LINE = JSON.stringify({
    type: 'LineString',
    coordinates: [
        [0, 0],
        [100, 0],
        [200, 0]
    ]
})
const POINT = JSON.stringify({ type: 'Point', coordinates: [0, 0] })

const bound = (given: Given) => {
    const { text, write, editor } = open(given)
    const fake = fakeMap()
    const unbind = bindGestures(fake.map, editor)
    return { ...fake, text, write, editor, unbind }
}

const touch = (pixel: [number, number], fingers = 1) => ({
    ...pointer(pixel),
    points: Array.from({ length: fingers }, () => ({}))
})

const key = (target: EventTarget, name: string) => {
    const event = new KeyboardEvent('keydown', { key: name, bubbles: true, cancelable: true })
    target.dispatchEvent(event)
    return event
}

describe('bindGestures', () => {
    it('prevents the move of the map on a press on a handle', () => {
        const { fire } = bound({ text: POINT })
        const event = pointer([0, 0])

        fire('mousedown', event)

        expect(event.preventDefault).toHaveBeenCalled()
    })

    it('gives a drag up on a second finger', () => {
        const { fire, text, write } = bound({ text: POINT })

        fire('touchstart', touch([0, 0]))
        fire('touchmove', touch([30, 40]))
        fire('touchmove', touch([30, 40], 2))
        fire('touchend', touch([30, 40]))

        expect(write).not.toHaveBeenCalled()
        expect(text.value).toBe(POINT)
    })

    it('removes the vertex of a right click', () => {
        const { fire, text } = bound({ shape: 'linestring', text: LINE })
        const event = pointer([100, 0])

        fire('contextmenu', event)

        expect(event.preventDefault).toHaveBeenCalled()
        expect(JSON.parse(text.value)).toEqual({
            type: 'LineString',
            coordinates: [
                [0, 0],
                [200, 0]
            ]
        })
    })

    it('finishes a drawing on a double click, and prevents the zoom', () => {
        const { fire, text, editor } = bound({ shape: 'linestring' })
        editor.startTool('LineString')
        fire('click', pointer([0, 0]))
        fire('click', pointer([100, 0]))
        const event = pointer([100, 0])

        fire('dblclick', event)

        expect(event.preventDefault).toHaveBeenCalled()
        expect(JSON.parse(text.value)).toEqual({
            type: 'LineString',
            coordinates: [
                [0, 0],
                [100, 0]
            ]
        })
    })

    it('takes Enter, Backspace and Escape from the canvas only', () => {
        const { fire, canvas, container, text, editor } = bound({ shape: 'linestring' })
        editor.startTool('LineString')
        fire('click', pointer([0, 0]))
        fire('click', pointer([100, 0]))
        fire('click', pointer([100, 100]))

        key(container, 'Backspace')
        expect(editor.view.value.points).toHaveLength(3)

        key(canvas, 'Backspace')
        expect(editor.view.value.points).toEqual([
            [0, 0],
            [100, 0]
        ])

        key(canvas, 'Enter')
        expect(JSON.parse(text.value).coordinates).toEqual([
            [0, 0],
            [100, 0]
        ])
    })

    it('cancels a drawing on Escape from the canvas', () => {
        const { fire, canvas, write, editor } = bound({ shape: 'linestring' })
        editor.startTool('LineString')
        fire('click', pointer([0, 0]))

        key(canvas, 'Escape')

        expect(editor.tool.value).toBeNull()
        expect(write).not.toHaveBeenCalled()
    })

    it('takes no key pressed on the container', () => {
        const { fire, container, write, editor } = bound({ shape: 'linestring' })
        editor.startTool('LineString')
        fire('click', pointer([0, 0]))
        fire('click', pointer([100, 0]))

        key(container, 'Enter')

        expect(write).not.toHaveBeenCalled()
        expect(editor.tool.value).toBe('LineString')
    })

    it('acts on nothing in a disabled fieldset', () => {
        const { container, canvas, fire, text, write, editor } = bound({
            shape: 'linestring',
            text: LINE
        })
        const fieldset = document.createElement('fieldset')
        fieldset.disabled = true
        fieldset.append(container)
        editor.startTool('LineString')
        const press = pointer([0, 0])

        fire('mousedown', press)
        fire('click', pointer([50, 50]))
        fire('contextmenu', pointer([100, 0]))
        key(canvas, 'Escape')

        expect(press.preventDefault).not.toHaveBeenCalled()
        expect(editor.view.value.points).toEqual([])
        expect(editor.tool.value).toBe('LineString')
        expect(text.value).toBe(LINE)
        expect(write).not.toHaveBeenCalled()
    })

    it('unbinds every listener with the function returned', () => {
        const { on, off, canvas, unbind, editor } = bound({ shape: 'linestring' })
        editor.startTool('LineString')

        unbind()
        key(canvas, 'Escape')

        expect(off.mock.calls).toEqual(on.mock.calls)
        expect(editor.tool.value).toBe('LineString')
    })

    it('leaves a press to the map when it is not on a handle', () => {
        const { fire } = bound({ text: POINT })
        const event = pointer([50, 50])

        fire('mousedown', event)

        expect(event.preventDefault).not.toHaveBeenCalled()
    })

    it('leaves Escape to the page without a drawing', () => {
        const { canvas } = bound({ shape: 'linestring' })

        const event = key(canvas, 'Escape')

        expect(event.defaultPrevented).toBe(false)
    })

    it('does not end a drawing on a double click while the form saves', () => {
        const { container, fire, text, write, editor } = bound({ shape: 'linestring' })
        editor.startTool('LineString')
        fire('click', pointer([0, 0]))
        fire('click', pointer([100, 0]))
        const fieldset = document.createElement('fieldset')
        fieldset.disabled = true
        fieldset.append(container)
        const event = pointer([100, 0])

        fire('dblclick', event)

        expect(event.preventDefault).toHaveBeenCalled()
        expect(write).not.toHaveBeenCalled()
        expect(text.value).toBe('')
        expect(editor.tool.value).toBe('LineString')
    })
})
