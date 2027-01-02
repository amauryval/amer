---
name: vue3-implementation
description:
    Handles the Vue 3/TypeScript of the administration in web/ — components, composables, API client,
    texts, and taking a component of web-platform into Amer. Use for any screen, component, composable
    or style of the admin, and for reviewing them.
---

## When to Use This Skill

- Writing, changing or reviewing a `.vue` or `.ts` file of `web/src`
- Taking an existing component of `../MyAppLibs/web-platform` into Amer

# Vue 3 Implementation Skill

`spec/admin.md` says what the user gets; how it is written is here and in the neighbouring code. The
rules of the `essentials` skill come first.

## Layout of `web/src`

| Path          | Holds                                                                    |
| ------------- | ------------------------------------------------------------------------ |
| `main.ts`     | the start: the router, the texts, the style                              |
| `App.vue`     | the shell: navigation, version, page                                     |
| `router.ts`   | the pages and the navigation's entries                                   |
| `api/`        | the only code calling `fetch`: `http.ts` and one client per API subject  |
| `components/` | what several pages use, knowing no page                                  |
| `views/`      | one directory per page, with the components and composables it alone uses |
| `i18n/`       | the texts, one French catalog, and the formats                           |

A view never calls `fetch`: `api/` → composable → view. A store is added when two pages share a state,
never before.

## Taking a component into Amer (ADR-0013)

1. Look in `../MyAppLibs/web-platform/src` before writing a component. It is read, never changed.
2. Copy it only when a screen uses it, with the helpers it needs and no others. Cut its props,
   variants and branches that no screen of Amer uses.
3. Replace its imports by Amer's own (`@/…`). Nothing imports `@myapplibs`.
4. A new npm dependency is agreed with the user first, at least 14 days old (ADR-0005), its exact
   version written.

## Writing

- `<script setup lang="ts">`, never the Options API.
- A comment is short and tells why, or what the code cannot say; never what it does, nor its history.
- Files under ~300 lines; a component past it is split.
- **No type assertion** (`x as T`) nor non-null `!`; `as const` is allowed. An `unknown` is read with
  `typeof`, `instanceof` or `Array.isArray`. Templates are guarded with `v-if`.
- Imports carry no `.ts` suffix.
- `ref` for a value, `computed` for what derives from it, `shallowRef` for a list replaced as a whole.
  No `reactive()`. A timer or a listener is released with the component.
- `PascalCase` for components, `camelCase` for the rest, `UPPER_SNAKE_CASE` for constants.
- The admin is served under `/admin/`: every address goes through the router or the bundler's base, none
  is written by hand. The API is called from the root, `/api/…`.
- The admin works under a strict Content-Security-Policy: no inline script, no remote font, script
  or image.

## Texts

- **No text in code** (ESLint refuses it in a template). Every text is a message of `i18n/fr.ts`, named
  `<area>.<name>`, the name saying what it is (`title`, `empty`), and asked for where it is shown.
- A message holds its parameters and its plural; sentences are never joined in code.
- Numbers, sizes, durations and dates go through the formats of `i18n/`, never an `Intl` of one's own.
- The server sends codes (ADR-0003): a failure is shown with the message of its code, never its body.

## What the user sees

- Every page has its four states: loading, empty, failed, filled. A refresh never blanks a page.
- **What matters is named, what repeats is an icon** (`spec/admin.md` §A0): `IconButton`, `IconLink`, or a `ChoiceGroup`, with its label
  in `title` and `aria-label`; `named` shows the label too, for the main action of a page, those of a window and those of an empty state.
  One `main` tone on a screen.
- Colours come from the theme, light and dark both read well. A state is never told by colour alone.
- It works with the keyboard and at a phone's width.

## Tests

Written by the `test-writer` agent. Vitest, `__tests__/<file>.spec.ts` beside the code: one file per
helper, composable or component holding logic. `fetch` is stubbed with `vi.stubGlobal`; a component is
mounted with `@vue/test-utils`, and what it shows is asserted, never its internals. Timers are vitest's.

## Verify

From `web/`: `npx eslint <files>`, `npm run type-check`, `npx vitest run <tests>`. The whole:
`mise run lint`, `mise run test-front`.
