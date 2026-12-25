package api

import (
	"fmt"

	"github.com/mhagnumdw/dwnvr/internal/language"
)

// texts are the texts, in one language, of the emails the API sends. The alert's
// are in internal/alert.
type texts struct {
	inviteSubject string
	inviteBody    func(name, username, link string, minutes int) string

	testSubject, testBody string
}

var emailTexts = language.Texts[texts]{
	"pt-BR": {
		inviteSubject: "Defina sua senha no dwnvr",
		inviteBody: func(name, username, link string, minutes int) string {
			return fmt.Sprintf("Olá, %s.\n\n"+
				"Abra o link abaixo para definir a sua senha no dwnvr. Ele vale %d minutos e funciona uma vez só.\n\n"+
				"%s\n\n"+
				"Seu usuário para entrar: %s\n\n"+
				"Se o link vencer, peça outro a quem administra o dwnvr.\n",
				name, minutes, link, username)
		},
		testSubject: "Teste do dwnvr",
		testBody: "Este é um e-mail de teste do dwnvr, mandado pela tela Diagnóstico.\n\n" +
			"Se ele chegou, o envio de e-mail está funcionando.\n",
	},
	"en-US": {
		inviteSubject: "Set your dwnvr password",
		inviteBody: func(name, username, link string, minutes int) string {
			return fmt.Sprintf("Hello, %s.\n\n"+
				"Open the link below to set your dwnvr password. It is valid for %d minutes and works only once.\n\n"+
				"%s\n\n"+
				"Your username to sign in: %s\n\n"+
				"If the link expires, ask whoever runs this dwnvr for another one.\n",
				name, minutes, link, username)
		},
		testSubject: "dwnvr test",
		testBody: "This is a test e-mail from dwnvr, sent from the Diagnostics screen.\n\n" +
			"If it arrived, sending e-mail is working.\n",
	},
}
