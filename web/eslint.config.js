import vue from 'eslint-plugin-vue'
import tsPlugin from '@typescript-eslint/eslint-plugin'
import tsParser from '@typescript-eslint/parser'
import vueParser from 'vue-eslint-parser'
import unusedImports from 'eslint-plugin-unused-imports'
import prettierConfig from 'eslint-config-prettier'
import globals from 'globals'
import vueI18n from '@intlify/eslint-plugin-vue-i18n'

export default [
    {
        plugins: {
            vue,
            '@typescript-eslint': tsPlugin,
            'unused-imports': unusedImports
        },
        languageOptions: {
            globals: {
                ...globals.browser,
                ...globals.node,
                defineProps: 'readonly',
                defineEmits: 'readonly',
                defineExpose: 'readonly',
                withDefaults: 'readonly'
            }
        },
        rules: {
            ...tsPlugin.configs.recommended.rules,
            'no-console': 'off',
            'no-unused-vars': 'off',
            '@typescript-eslint/no-unused-vars': 'off',
            'unused-imports/no-unused-imports': 'error',
            'unused-imports/no-unused-vars': ['warn', { ignoreRestSiblings: true }],
            'no-restricted-imports': [
                'error',
                {
                    patterns: [
                        {
                            group: ['@myapplibs/*'],
                            message: 'Amer is standalone: a component is copied, never imported'
                        }
                    ]
                }
            ]
        }
    },
    {
        files: ['**/*.vue'],
        languageOptions: {
            parser: vueParser,
            parserOptions: {
                parser: tsParser,
                sourceType: 'module',
                ecmaVersion: 'latest'
            }
        },
        rules: {
            ...vue.configs['flat/recommended'].rules,
            'vue/multi-word-component-names': 'off',
            'vue/max-attributes-per-line': 'off'
        }
    },
    // No text written in a template: every text is a message of the catalog
    {
        files: ['src/**/*.vue'],
        plugins: { '@intlify/vue-i18n': vueI18n },
        rules: {
            '@intlify/vue-i18n/no-raw-text': [
                'error',
                {
                    ignorePattern: '^[\\s\\d.,:;!?()\\[\\]{}/\\\\|·•…—–+×✕©~%#*&<>=-]*$',
                    attributes: {
                        '/.+/': ['title', 'aria-label', 'placeholder', 'alt', 'label', 'message']
                    }
                }
            ]
        }
    },
    {
        files: ['**/*.ts'],
        languageOptions: {
            parser: tsParser,
            parserOptions: {
                sourceType: 'module',
                ecmaVersion: 'latest'
            }
        }
    },
    {
        ignores: ['**/dist/**', '**/coverage/**']
    },
    prettierConfig
]
