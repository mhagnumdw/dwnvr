package alert

import (
	"github.com/mhagnumdw/dwnvr/internal/detect"
	"github.com/mhagnumdw/dwnvr/internal/language"
)

// texts are the texts of the alert e-mail in one language. The words are the
// screen's (web/src/lib/i18n). `names` is always a list already joined.
type texts struct {
	// language goes in the <html lang>.
	language string

	// families are the names in the middle of a sentence, in lowercase.
	families map[detect.Family]string
	weekdays [7]string // from Sunday, as time.Weekday counts
	// dateLayout is the date as time.Format takes it. The clock is 24-hour in
	// every language, like the screen's.
	dateLayout string
	decimal    string // the decimal separator of the score
	and        string // before the last name of a list

	// when is the day and the time; space goes around the word between the two.
	when func(weekday, date, clock, space string) string
	// subject: where is the camera, with the areas.
	subject func(where, families, clock string) string
	// firstLine opens the plain text; the first letter is capitalized later.
	firstLine func(families, camera, when string) string
	header    func(camera string) string
	camera    func(name string) string
	footer    func(camera string) string
	// frame is the image's alternative text.
	frame func(camera, clock string) string

	// areas and inAreas are where the object fell: "areas Gate and Sidewalk", "in
	// the areas Gate and Sidewalk".
	areas, inAreas func(n int, names string) string
	wholeImage     string

	// button is the link to the recording; the others stand in for it without
	// server.publicUrl, in the HTML (around the key's name) and in the plain text.
	button                                string
	noLinkBefore, noLinkAfter, noLinkText string
}

var alertTexts = language.Texts[texts]{
	"pt-BR": {
		language: "pt-BR",
		families: map[detect.Family]string{
			detect.Person:  "pessoa",
			detect.Vehicle: "veículo",
			detect.Animal:  "animal",
		},
		weekdays: [7]string{"domingo", "segunda-feira", "terça-feira", "quarta-feira",
			"quinta-feira", "sexta-feira", "sábado"},
		dateLayout: "02/01/2006",
		decimal:    ",",
		and:        "e",
		when: func(weekday, date, clock, space string) string {
			return weekday + ", " + date + space + "às" + space + clock
		},
		subject: func(where, families, clock string) string {
			return "[Alerta] " + where + ": " + families + " às " + clock
		},
		firstLine: func(families, camera, when string) string {
			return families + " na câmera " + camera + ", " + when + "."
		},
		header: func(camera string) string { return "Alerta · " + camera },
		camera: func(name string) string { return "Câmera " + name },
		footer: func(camera string) string { return "Alerta da câmera " + camera },
		frame:  func(camera, clock string) string { return "Quadro da câmera " + camera + " às " + clock },
		areas: func(n int, names string) string {
			return plural(n, "área ", "áreas ") + names
		},
		inAreas: func(n int, names string) string {
			return plural(n, "na área ", "nas áreas ") + names
		},
		wholeImage: "imagem inteira",
		button:     "Ver na gravação",
		noLinkBefore: "Veja mais detalhes na tela de Gravações. Para aparecer aqui um botão que leva " +
			"direto a este momento, peça ao administrador que defina ",
		noLinkAfter: ".",
		noLinkText: "Veja mais detalhes na tela de Gravações. Para aparecer aqui o link que leva " +
			"direto a este momento, peça ao administrador que defina server.publicUrl.",
	},
	"en-US": {
		language: "en-US",
		families: map[detect.Family]string{
			detect.Person:  "person",
			detect.Vehicle: "vehicle",
			detect.Animal:  "animal",
		},
		weekdays: [7]string{"Sunday", "Monday", "Tuesday", "Wednesday",
			"Thursday", "Friday", "Saturday"},
		dateLayout: "01/02/2006",
		decimal:    ".",
		and:        "and",
		when: func(weekday, date, clock, space string) string {
			return weekday + ", " + date + space + "at" + space + clock
		},
		subject: func(where, families, clock string) string {
			return "[Alert] " + where + ": " + families + " at " + clock
		},
		firstLine: func(families, camera, when string) string {
			return families + " on camera " + camera + ", " + when + "."
		},
		header: func(camera string) string { return "Alert · " + camera },
		camera: func(name string) string { return "Camera " + name },
		footer: func(camera string) string { return "Alert from camera " + camera },
		frame:  func(camera, clock string) string { return "Frame from camera " + camera + " at " + clock },
		areas: func(n int, names string) string {
			return plural(n, "area ", "areas ") + names
		},
		inAreas: func(n int, names string) string {
			return plural(n, "in the area ", "in the areas ") + names
		},
		wholeImage: "whole image",
		button:     "View in the recording",
		noLinkBefore: "See more details on the Recordings screen. To have a button here that goes " +
			"straight to this moment, ask the administrator to set ",
		noLinkAfter: ".",
		noLinkText: "See more details on the Recordings screen. To have a link here that goes " +
			"straight to this moment, ask the administrator to set server.publicUrl.",
	},
}
