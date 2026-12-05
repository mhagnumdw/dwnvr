import './app.css';
import { mount } from 'svelte';
import App from './App.svelte';
// Loaded at boot, and not with My account: the `system` theme follows the
// device on any screen.
import './lib/theme.svelte.ts';
import { loadLanguage, startLanguage } from './lib/i18n/language.ts';

const target = document.getElementById('app');
if (!target) throw new Error('index.html has no #app');

// The texts come before the first screen: the catalog of the language in use
// is a separate chunk, and the other language's is never downloaded. If it
// doesn't arrive, a line in both languages says so, instead of a blank page.
loadLanguage(startLanguage()).then(
  () => mount(App, { target }),
  () => {
    target.textContent =
      'Não deu para abrir o dwnvr: recarregue a página. · dwnvr failed to open: reload the page.';
  },
);
