# TODO: Live and Recordings break when the browser blocks site data

Found while testing the choice of language (step 6 of
[i18n](v1.0.0/i18n.md), 24/12/2026), with a `localStorage` that throws on
access, as Chrome does with "block all cookies" on.

- `Live.svelte` (the layout and the "always on" option) and `Recordings.svelte`
  (the thumbnails, the export duration and the pinned controls) read
  `localStorage` while the screen is being created, outside a `try`.
- Confirmed on Live, the default screen: a `SecurityError`, and the screen
  doesn't open. Recordings has the same kind of read, and wasn't tested.
- The theme, the language, the version check and the browser card of
  Diagnostics already have the `try`, so login and My account work.

## How to implement

One module in `web/src/lib/` with a `read(key)` that returns null and a
`write(key, value)` that does nothing when the browser refuses, and every
`localStorage` of the screens going through it. The script in
`web/index.html` stays as it is: it runs before any module.

- Pro: the rule lives in one place, and a new preference can't forget the `try`.
- Con: it touches the preferences of two large screens, for a rare setting.

## Verdict

Low priority: nobody has reported it, and whoever blocks site data also blocks
the session cookie, so it only shows with authentication off or with a browser
that blocks one and not the other. It is a small change, good to do along with
any later work on the preferences of those screens.
