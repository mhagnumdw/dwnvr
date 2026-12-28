package config

import "github.com/mhagnumdw/dwnvr/internal/message"

// What this package says to the screen (see package message): the rejections of
// a camera, which the API returns, and the problems of dwnvr.yaml that
// Diagnostics shows. `field` is the field as written in the file.
var (
	// A value with a list of accepted ones, or a number with a range (see
	// Range.reject).
	msgValueUnknown        = message.Define("valueUnknown", "{field} \"{value}\" not accepted: use {accepted}")
	msgValueTooLow         = message.Define("valueTooLow", "{field} {value} not accepted: use {min} {unit} or more")
	msgValueOutOfRange     = message.Define("valueOutOfRange", "{field} {value} not accepted: use from {min} to {max}")
	msgValueOutOfRangeUnit = message.Define("valueOutOfRangeUnit", "{field} {value} not accepted: use from {min} to {max} {unit}")

	// The options of the Settings screen (see settings).
	msgSettingUnknown    = message.Define("settingUnknown", "{field} isn't an option of the Settings screen")
	msgSettingUnreadable = message.Define("settingUnreadable", "{field}: value not accepted")
	msgPublicURLInvalid  = message.Define("publicUrlInvalid", "\"{value}\" isn't dwnvr's address: use one like https://dwnvr.example.ts.net")
	msgAddressInvalid    = message.Define("addressInvalid", "\"{value}\" isn't an e-mail address")

	msgCameraIDEmpty     = message.Define("cameraIdEmpty", "empty id")
	msgCameraIDPath      = message.Define("cameraIdPath", "invalid id \"{id}\": it can't contain a path")
	msgCameraIDSeparator = message.Define("cameraIdSeparator", "invalid id \"{id}\": it contains a path separator")
	msgCameraIDComma     = message.Define("cameraIdComma", "invalid id \"{id}\": it can't contain a comma")

	// The areas of a camera. `value` is the area's name.
	msgAreasTooMany     = message.Define("areasTooMany", "{field} \"{value}\" not accepted: use up to {max} areas per camera")
	msgAreaNameEmpty    = message.Define("areaNameEmpty", "{field} \"{value}\" not accepted: use a name that isn't empty")
	msgAreaNameRepeated = message.Define("areaNameRepeated", "{field} \"{value}\" not accepted: use a name that doesn't repeat in the camera")
	msgAreaIDInvalid    = message.Define("areaIdInvalid", "{field} \"{value}\" not accepted: use an id of 1 to {max} lowercase letters and digits")
	msgAreaIDRepeated   = message.Define("areaIdRepeated", "{field} \"{value}\" not accepted: use an id that doesn't repeat in the camera")
	msgAreaRuleUnknown  = message.Define("areaRuleUnknown", "{field} \"{value}\" not accepted: use the rule {accepted}")
	msgAreaPoints       = message.Define("areaPoints", "{field} \"{value}\" not accepted: use from {min} to {max} points, with the coordinates from 0 to 1")

	// The alert of a camera.
	msgAlertFamilyUnknown     = message.Define("alertFamilyUnknown", "{field} \"{value}\" not accepted: use a family: {accepted}")
	msgAlertFamilyRepeated    = message.Define("alertFamilyRepeated", "{field} \"{value}\" not accepted: use a family that doesn't repeat in the alert")
	msgAlertFamiliesEmpty     = message.Define("alertFamiliesEmpty", "{field} empty, not accepted: use at least one family with the alert on")
	msgAlertAreaUnknown       = message.Define("alertAreaUnknown", "{field} \"{value}\" not accepted: use the id of an area of this camera")
	msgAlertAreaRepeated      = message.Define("alertAreaRepeated", "{field} \"{value}\" not accepted: use an area that doesn't repeat in the alert")
	msgAlertAreasGone         = message.Define("alertAreasGone", "{field} without any area that exists, not accepted: use at least one area of the camera, or none for the whole image")
	msgAlertSchedulesTooMany  = message.Define("alertSchedulesTooMany", "{field} {from} to {to} not accepted: use up to {max} schedules per camera")
	msgAlertSchedulesInvalid  = message.Define("alertSchedulesInvalid", "{field} without any valid schedule, not accepted: use at least one valid schedule, or none for any time")
	msgAlertScheduleNoDays    = message.Define("alertScheduleNoDays", "{field} empty, not accepted: use at least one day, from 0 (Sunday) to 6 (Saturday)")
	msgAlertScheduleDay       = message.Define("alertScheduleDay", "{field} {value} not accepted: use a day from 0 (Sunday) to 6 (Saturday)")
	msgAlertScheduleDayTwice  = message.Define("alertScheduleDayRepeated", "{field} {value} not accepted: use a day that doesn't repeat in the schedule")
	msgAlertScheduleTime      = message.Define("alertScheduleTime", "{field} \"{value}\" not accepted: use an HH:MM time, from 00:00 to 23:59")
	msgAlertScheduleEndsFirst = message.Define("alertScheduleEndsBeforeStart", "{field} \"{value}\" not accepted: use a time after the from {from}; the night is two schedules, one until 23:59 and another from 00:00")

	// The smtp section of dwnvr.yaml.
	msgSMTPHostEmpty       = message.Define("smtpHostEmpty", "smtp.host empty: without it there's nowhere to send to")
	msgSMTPHostInvalid     = message.Define("smtpHostInvalid", "smtp.host \"{value}\" is neither a name nor an IP")
	msgSMTPHostWithPort    = message.Define("smtpHostWithPort", "smtp.host \"{value}\": the port goes in smtp.port")
	msgSMTPLoginIncomplete = message.Define("smtpLoginIncomplete", "smtp.username and smtp.password go together: fill in both, or neither if the server doesn't ask for a login")
	msgSMTPLoginWithoutTLS = message.Define("smtpLoginWithoutTls", "smtp.security none with a login on {host}: the password only goes out over TLS; use starttls or tls")
	msgSMTPFromEmpty       = message.Define("smtpFromEmpty", "smtp.from empty, and smtp.username isn't an e-mail address: set the sender in smtp.from")
	msgSMTPFromInvalid     = message.Define("smtpFromInvalid", "smtp.from \"{value}\" isn't an e-mail address")

	// The alerts section of dwnvr.yaml.
	msgAlertsUnreadable     = message.Define("alertsUnreadable", "the alerts section (line {line}) isn't in the expected format, and no alert e-mail goes out")
	msgAlertsItemUnreadable = message.Define("alertsItemUnreadable", "alerts.email.to has on line {line} an item that isn't an e-mail address, and it was left out of the list")
	msgAlertsListUnreadable = message.Define("alertsListUnreadable", "alerts.email.to (line {line}) has to be an address or a list of addresses, and no alert e-mail goes out")
	msgAlertsAddressInvalid = message.Define("alertsAddressInvalid", "alerts.email.to \"{value}\" isn't an e-mail address and was left out of the list")
	msgAlertsWithoutSMTP    = message.Define("alertsWithoutSmtp", "the smtp section is missing, and without it the alerts.email.to list gets nothing")
)
