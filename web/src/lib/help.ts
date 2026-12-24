// The motion detection sensitivity ladder. It lives here, and not on the
// screen, because the label and the cost appear in two places - the list chip
// and the form. The help texts shared between screens (the Diagnostics column
// and the chip on the Cameras screen show the SAME quantity) live together in
// the catalog's `help`, for the same reason.
//
// `perHour` is the cost PER CAMERA, and repeats by hand
// internal/detect/params.go's OnsetsPerHour: with ten cameras at level 4 that
// is 500 inferences per hour, not 50.
//
// The levels go from 1 to 5, in order: level n is LEVELS[n - 1], and whoever
// only has the number asks level(). The label is a getter: this module loads
// before the catalog does.
import { t } from './i18n/language.ts';

export const LEVELS = [6, 12, 25, 50, 100].map((perHour, i) => ({
  get label() {
    return t.help.levels[i] ?? '';
  },
  perHour,
}));

export const level = (n: number | undefined) => (n === undefined ? undefined : LEVELS[n - 1]);
