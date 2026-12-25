package users

import "github.com/mhagnumdw/dwnvr/internal/message"

// What this package says to the screen (see package message).
var (
	msgUserNotFound  = message.Define("userNotFound", "user not found")
	msgInviteInvalid = message.Define("inviteInvalid", "link expired or already used: ask the administrator for another one")
	msgNoAvatar      = message.Define("avatarNotFound", "photo not found")

	// The person forms, field by field.
	msgUsernameEmpty   = message.Define("usernameEmpty", "empty username")
	msgUsernameTooLong = message.Define("usernameTooLong", "username longer than {max} characters")
	msgUsernameFormat  = message.Define("usernameFormat", "a username only takes lowercase letters, digits, dot, _ and -")
	msgUsernameOfOwner = message.Define("usernameOfOwner", "this is the owner's username, from dwnvr.yaml")
	msgUsernameTaken   = message.Define("usernameTaken", "someone already has this username")
	msgNameEmpty       = message.Define("nameEmpty", "empty name")
	msgNameTooLong     = message.Define("nameTooLong", "name longer than {max} characters")
	msgNameControlChar = message.Define("nameControlChar", "name with a control character")
	msgLanguageUnknown = message.Define("languageUnknown", "unknown language \"{language}\"")
	msgEmailTooLong    = message.Define("emailTooLong", "e-mail longer than {max} characters")
	msgEmailTaken      = message.Define("emailTaken", "someone already has this e-mail")

	// MsgEmailInvalid is also the answer to a test e-mail to a bad address.
	MsgEmailInvalid = message.Define("emailInvalid", "invalid e-mail: write only the address, like someone@example.com")

	// msgPass, and not msgPassword: betterleaks takes a name ending in
	// "password" next to a text for a secret.
	msgPassTooShort = message.Define("passwordTooShort", "the password needs at least {min} characters")
	msgPassTooLong  = message.Define("passwordTooLong", "the password is longer than {max} characters")
	msgPassWrong    = message.Define("passwordWrong", "the current password doesn't match")
	msgPassChanged  = message.Define("passwordChangedMeanwhile", "the password changed in the meantime: sign in again")

	// MsgAvatarTooLarge is also the answer to a body over the ceiling, which
	// isn't read to the end.
	MsgAvatarTooLarge = message.Define("avatarTooLarge", "the photo is over {maxKB} KB")
	msgAvatarNotJPEG  = message.Define("avatarNotJpeg", "the photo isn't a readable JPEG")
	msgAvatarShape    = message.Define("avatarShape", "the photo has to be square, up to {sidePx} pixels")

	// The entries of users.json, which only editing by hand can get wrong.
	msgEntryIgnored    = message.Define("userEntryIgnored", "user #{position} (\"{username}\") ignored: {reason}")
	msgEntryOfOwner    = message.Define("userEntryOfOwner", "it's the same username as the owner's, from dwnvr.yaml")
	msgEntryRepeated   = message.Define("userEntryRepeated", "repeated; the first entry is the one that counts")
	msgEntryRole       = message.Define("userEntryRole", "unknown role \"{role}\"")
	msgEntryEmail      = message.Define("userEntryEmail", "user \"{username}\": e-mail \"{email}\" ignored, the person has no e-mail")
	msgEntryEmailTwice = message.Define("userEntryEmailTwice", "user \"{username}\": the e-mail \"{email}\" is the same as \"{other}\"'s, and neither of them signs in by e-mail")
)
