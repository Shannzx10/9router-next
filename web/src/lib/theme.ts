/**
 * Theme families (9router-next).
 *
 * A family is a full token palette — brand scale, surfaces, text, card
 * radius — selected by the `data-theme` attribute on <html> and defined in
 * index.css. There is no separate light/dark mode (9router-next): each
 * family is one dark appearance, and the family choice in Settings is the
 * whole appearance control. The `.dark` class stays pinned on <html> as an
 * implementation detail — the token blocks and Tailwind's dark variant key
 * off it — but nothing toggles it.
 *
 * The choice is per-browser (localStorage): it is a display preference of
 * the operator's device, not gateway state. An inline bootstrap in
 * index.html applies it before first paint; this module is the runtime API
 * the Settings picker uses.
 */

export type ThemeFamilyId = 'material-you' | 'classic' | 'night-owl' | 'sakura'

export interface ThemeFamily {
  id: ThemeFamilyId
  name: string
  description: string
  /** Preview swatches for the Settings picker: [background, surface, brand]. */
  swatches: [string, string, string]
}

export const THEME_FAMILIES: ThemeFamily[] = [
  {
    id: 'material-you',
    name: 'Material You',
    description: 'Default 9router-next look — Material 3 tonal surfaces, large radii, terracotta seed.',
    swatches: ['#171310', '#2f2823', '#e05c33'],
  },
  {
    id: 'classic',
    name: 'Classic',
    description: 'The original 9router-go look this fork started from — warm paper and charcoal.',
    swatches: ['#1a1a1a', '#303030', '#e56a4a'],
  },
  {
    id: 'night-owl',
    name: 'Night Owl',
    description: 'Deep-sea dark palette with a blue accent.',
    swatches: ['#011627', '#0e2c47', '#5286f0'],
  },
  {
    id: 'sakura',
    name: 'Sakura',
    description: 'Soft pink family on deep plum surfaces.',
    swatches: ['#221419', '#3a222c', '#e0527e'],
  },
]

export const DEFAULT_THEME_FAMILY: ThemeFamilyId = 'material-you'
const STORAGE_KEY = '9router-theme-family'

export function getThemeFamily(): ThemeFamilyId {
  if (typeof window === 'undefined') return DEFAULT_THEME_FAMILY
  const stored = localStorage.getItem(STORAGE_KEY)
  return THEME_FAMILIES.some((f) => f.id === stored)
    ? (stored as ThemeFamilyId)
    : DEFAULT_THEME_FAMILY
}

export function themeFamily(id: ThemeFamilyId): ThemeFamily {
  return THEME_FAMILIES.find((f) => f.id === id) ?? THEME_FAMILIES[0]
}

/**
 * Applies a family: sets `data-theme` on <html> and persists the choice.
 * The `.dark` class is pinned unconditionally — every family is a dark
 * appearance, and the class is what the token blocks and dark: utilities
 * read. The legacy mode keys are written once as 'dark' so nothing stale
 * from the removed toggle can resurrect a light appearance.
 */
export function applyThemeFamily(id: ThemeFamilyId): void {
  if (typeof window === 'undefined') return
  document.documentElement.dataset.theme = id
  localStorage.setItem(STORAGE_KEY, id)
  document.documentElement.classList.add('dark')
  document.documentElement.classList.remove('light')
  localStorage.setItem('9router-theme', 'dark')
  localStorage.setItem('theme', 'dark')
}
