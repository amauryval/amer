import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it } from 'vitest'
import { createMemoryHistory } from 'vue-router'
import chapters from '@/help/fr'
import { createAppRouter } from '@/router'
import HelpView from '@/views/help/HelpView.vue'

const mounted: { unmount: () => void }[] = []

const openHelp = async (path: string) => {
    const router = createAppRouter(createMemoryHistory())
    await router.push(path)
    const wrapper = mount(HelpView, { global: { plugins: [router] }, attachTo: document.body })
    mounted.push(wrapper)
    await flushPromises()
    return wrapper
}

const sectionTitle = (chapterId: string, sectionId: string) =>
    chapters
        .find((chapter) => chapter.id === chapterId)
        ?.sections.find((section) => section.id === sectionId)?.title ?? ''

afterEach(() => {
    mounted.splice(0).forEach((wrapper) => wrapper.unmount())
})

describe('HelpView', () => {
    it('shows the first chapter when none is named', async () => {
        const wrapper = await openHelp('/help')

        expect(wrapper.get('article h2').text()).toBe(chapters[0]?.title)
    })

    it('shows the chapter named by the address', async () => {
        const wrapper = await openHelp('/help/jobs')

        expect(wrapper.get('article h2').text()).toBe(
            chapters.find((chapter) => chapter.id === 'jobs')?.title
        )
    })

    it('says « Chapitre introuvable » for a chapter that does not exist', async () => {
        const wrapper = await openHelp('/help/nope')

        expect(wrapper.text()).toContain('Chapitre introuvable')
    })

    it('lists the thirteen chapters in the contents, the data files after the maps', async () => {
        const wrapper = await openHelp('/help')
        const listed = wrapper
            .findAll('nav[aria-label="Sommaire"] > ul > li')
            .map((item) => item.get('a').text())

        expect(listed).toHaveLength(13)
        expect(listed).toEqual(chapters.map((chapter) => chapter.title))
        expect(listed.indexOf('Fichiers de données')).toBe(listed.indexOf('Cartes') + 1)
    })

    it('finds the paragraphs of a search, whatever the case, and links to them', async () => {
        const wrapper = await openHelp('/help')
        await wrapper
            .get('input[type="search"]')
            .setValue(sectionTitle('jobs', 'run').toUpperCase())

        const hrefs = wrapper
            .findAll('nav[aria-label="Résultats de la recherche"] a')
            .map((link) => link.attributes('href'))
        expect(hrefs).toContain('/help/jobs#run')
    })

    it('says « Aucun résultat. » when a search finds nothing', async () => {
        const wrapper = await openHelp('/help')
        await wrapper.get('input[type="search"]').setValue('zzqxw')

        expect(wrapper.text()).toContain('Aucun résultat.')
    })

    it('marks the paragraph of the address', async () => {
        const wrapper = await openHelp('/help/jobs#run')

        expect(wrapper.get('[data-section="run"]').attributes('aria-current')).toBe('true')
        expect(wrapper.get('[data-section="overview"]').attributes('aria-current')).toBeUndefined()
    })
})
