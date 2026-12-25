// What the server says, in the language of the screen.
//
// The server has no language: each message comes with a code, its parameters
// and the text in English (docs/api.md, §Errors). The code picks the text in the
// `server` section of the catalog.

import { t } from './i18n/language.ts';

// ServerMessage is a message in the JSON. Often it is not an object of its own:
// `error`, `code` and `params` come next to the other fields of what they
// explain, like the `since` of an outage.
//
// No `code` means somebody else wrote it - the e-mail server, the network -,
// and `error` goes to the screen as it came.
export interface ServerMessage {
  error: string;
  code?: string;
  params?: Record<string, unknown>;
}

// The same, where the message may not be there: with no `error`, there is
// nothing to say.
export type MaybeMessage = Partial<ServerMessage>;

const isMessage = (v: unknown): v is ServerMessage =>
  typeof v === 'object' && v !== null && typeof (v as MaybeMessage).error === 'string';

// A parameter that is a message, like the reason an e-mail didn't go, or a list
// of them, like the problems of a camera, goes into the sentence already in
// words.
function inWords(v: unknown): unknown {
  if (Array.isArray(v)) return v.map(inWords);
  return isMessage(v) ? serverText(v) : v;
}

// serverText writes the message. A code the catalog doesn't have, from a server
// newer than the screen, comes out in the server's English.
export function serverText(m: ServerMessage): string {
  const texts: Record<string, string | ((params: never) => string)> = t.server;
  const text = m.code && Object.hasOwn(texts, m.code) ? texts[m.code] : undefined;
  if (text === undefined) return m.error;
  if (typeof text === 'string') return text;
  const params = Object.entries(m.params ?? {}).map(([name, v]) => [name, inWords(v)]);
  return text(Object.fromEntries(params) as never);
}

// serverError is the message of an object that may carry one, or undefined.
export const serverError = (m: MaybeMessage | undefined) =>
  isMessage(m) ? serverText(m) : undefined;
