import { createI18n } from 'vue-i18n'
import { fr } from './fr'
import { LOCALE } from './locale'

export const i18n = createI18n({
    legacy: false,
    locale: LOCALE,
    messages: { [LOCALE]: fr },
    missingWarn: import.meta.env.DEV
})
