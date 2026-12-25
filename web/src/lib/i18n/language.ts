// The language of the screen, and the catalog of its texts.
//
// One catalog per language, written by hand: `pt-BR.ts` gives the shape and
// `en-US.ts` has to match it, key by key, or the build fails. A text with a
// number or a name in it is a function, so each language orders the words
// and picks the plural its own way.
//
// Only the language in use is downloaded: `main.ts` loads its catalog with
// `import()` before mounting the app, and the other one never leaves the
// server. The language is fixed for the life of the page: changing it reloads
// the page, so every text, including the ones computed once at load (the tab
// names), comes out in the new one without each screen having to react.
//
// Which language: the one the person chose in My account, then the browser's,
// and English for any other. The choice lives on the server, with the person;
// `dwnvr.language` is this device's copy of it, so the page already opens in
// the right language, before knowing who is there (see `followChoice`).

import type { Catalog } from './pt-BR.ts';

export type Language = 'pt-BR' | 'en-US';

// The server accepts the same ones (`users.Languages`).
export const LANGUAGES: readonly Language[] = ['pt-BR', 'en-US'];

// Each one in its own language, whatever the screen's: whoever landed on a
// language they can't read still finds theirs.
export const LANGUAGE_NAMES: Record<Language, string> = {
  'pt-BR': 'Português (Brasil)',
  'en-US': 'English (US)',
};

// For a browser in a language dwnvr doesn't have.
export const FALLBACK: Language = 'en-US';

const STORAGE_KEY = 'dwnvr.language';

const catalogs: Record<Language, () => Promise<{ default: Catalog }>> = {
  'pt-BR': () => import('./pt-BR.ts'),
  'en-US': () => import('./en-US.ts'),
};

// The language in use, for `Intl`. Set once, before the app mounts.
export let language: Language = FALLBACK;

// The texts of the language in use. Set once, before the app mounts: nothing
// reads it before `loadLanguage` resolves.
export let t: Catalog;

function isLanguage(v: string | null): v is Language {
  return LANGUAGES.includes(v as Language);
}

// browserLanguage picks, in the browser's order of preference, the first one
// dwnvr has. A bare tag counts for its variant: `pt` and `pt-PT` read
// Brazilian Portuguese, `en-GB` reads American English.
export function browserLanguage(preferred: readonly string[] = navigator.languages): Language {
  for (const tag of preferred) {
    const base = tag.toLowerCase().split('-')[0];
    const found = LANGUAGES.find((l) => l.toLowerCase().split('-')[0] === base);
    if (found) return found;
  }
  return FALLBACK;
}

// startLanguage is the language the page opens in.
export function startLanguage(): Language {
  let saved: string | null = null;
  try {
    saved = localStorage.getItem(STORAGE_KEY);
  } catch {
    // Blocked site data: the browser's language.
  }
  return isLanguage(saved) ? saved : browserLanguage();
}

// followChoice makes this device follow the person's choice, or the browser when
// there is none, and reloads the page if it is in another language. It says
// whether it is reloading, so the caller doesn't start anything on a page about
// to go away.
//
// It asks `startLanguage` what the reloaded page would open in, instead of
// comparing with the choice: with site data blocked the copy doesn't stick, the
// answer is the language already on screen, and the page doesn't reload
// forever.
export function followChoice(choice: Language | undefined): boolean {
  try {
    if (choice) localStorage.setItem(STORAGE_KEY, choice);
    else localStorage.removeItem(STORAGE_KEY);
  } catch {
    // Blocked site data: the browser's language.
  }
  if (startLanguage() === language) return false;
  location.reload();
  return true;
}

export async function loadLanguage(lang: Language) {
  t = (await catalogs[lang]()).default;
  language = lang;
  document.documentElement.lang = lang;
}
