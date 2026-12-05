// The English texts of the screen. The `Catalog` type makes it carry every key
// of the Portuguese one, and no other (see `language.ts`). Domain terms follow
// the glossary (docs/TODO/v1.0.0/glossario.md).

import type { Catalog } from './pt-BR.ts';

const enUS: Catalog = {
  common: {
    loading: 'loading…',
    reload: 'Reload',
  },

  screens: {
    live: 'Live',
    recordings: 'Recordings',
    detections: 'Detections',
    cameras: 'Cameras',
    users: 'Users',
    diagnostics: 'Diagnostics',
    account: 'My account',
  },

  roles: {
    admin: 'administrator',
    viewer: 'viewer',
  },

  app: {
    noticesInDiagnostics: (n) => `${n} ${n === 1 ? 'notice' : 'notices'} in Diagnostics`,
    shareScreen: 'Share this screen',
    linkCopied: 'link copied',
    copyFailed: "couldn't copy",
    newVersion: (next, current) =>
      `New dwnvr version: ${next} (you are on ${current}). See what changed and how to update.`,
    accountOf: (name) => `${name}'s account`,
    signOut: 'Sign out',
    signingOut: 'signing out…',
    updated: 'dwnvr has been updated.',
    reloadForNewVersion: 'Reload to use the new version.',
    screenFailed: "Couldn't open this screen",
    screenFailedUpdated:
      'dwnvr has been updated since this page was opened. Reload to continue; you come back to this same screen.',
    screenFailedConnection: 'The connection to dwnvr failed. Reload to try again.',
  },

  login: {
    prompt: 'Sign in to see the cameras',
    username: 'username or email',
    signIn: 'Sign in',
    signingIn: 'signing in…',
    tooManyAttempts: (seconds) => `Too many attempts. Try again in ${seconds} s.`,
    lostAccess: 'Forgot your password? Ask whoever runs dwnvr for a new link.',
  },

  password: {
    placeholder: 'password',
    show: 'show password',
    hide: 'hide password',
  },

  dayPicker: {
    months: [
      'January',
      'February',
      'March',
      'April',
      'May',
      'June',
      'July',
      'August',
      'September',
      'October',
      'November',
      'December',
    ],
    weekInitials: ['S', 'M', 'T', 'W', 'T', 'F', 'S'],
    monthYear: (month, year) => `${month} ${year}`,
    recording: 'recording',
    day: (date) => `day: ${date}`,
    calendar: (material) => `calendar: days with ${material}`,
    previousMonth: 'previous month',
    nextMonth: 'next month',
    cellDate: (day, month, year) => `${month} ${day}, ${year}`,
    withMaterial: (has, material) => `${has ? 'with' : 'without'} ${material}`,
    selected: 'selected',
    today: 'Today',
  },

  format: {
    today: (time) => `today ${time}`,
    yesterday: (time) => `yesterday ${time}`,
    days: (n) => `${n} ${n === 1 ? 'day' : 'days'}`,
  },
};

export default enUS;
