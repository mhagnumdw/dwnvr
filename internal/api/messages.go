package api

import "github.com/mhagnumdw/dwnvr/internal/message"

// What the API says to the screen (see package message).
//
// The ones used with Server.fail say what the server was doing when it broke:
// the error itself goes only to the log.
var (
	// Any route.
	msgInvalidBody      = message.Define("invalidBody", "invalid body")
	msgNotAuthenticated = message.Define("notAuthenticated", "not authenticated")
	msgAdminOnly        = message.Define("adminOnly", "administrator only")
	msgUIUnavailable    = message.Define("uiUnavailable", "UI unavailable")
	msgWebSocketOnly    = message.Define("webSocketOnly", "expected a websocket")

	// The parameters of the URL. The screen only builds valid ones: these are
	// for whoever calls the API directly.
	msgParamMissing     = message.Define("parameterMissing", "missing parameter {name}")
	msgParamInvalid     = message.Define("parameterInvalid", "invalid parameter {name}")
	msgParamDay         = message.Define("parameterDay", "invalid parameter day (use YYYY-MM-DD)")
	msgParamLimit       = message.Define("parameterLimit", "invalid parameter limit (from 1 to {max})")
	msgParamAlert       = message.Define("parameterAlert", "invalid parameter alert (only alert=1)")
	msgParamRule        = message.Define("parameterRuleWithoutArea", "parameter rule without area")
	msgParamAreas       = message.Define("parameterAreas", "invalid parameter areas: \"{item}\" isn't <camera>/<id>")
	msgParamAreaFormat  = message.Define("parameterAreaFormat", "invalid parameter area: use <camera>:<x>,<y>,<x>,<y> and so on")
	msgParamAreaPairs   = message.Define("parameterAreaPairs", "invalid parameter area: X and Y go in pairs")
	msgParamAreaValues  = message.Define("parameterAreaValues", "invalid parameter area: \"{x}\",\"{y}\" aren't thousandths from 0 to 1000")
	msgParamAreaPoints  = message.Define("parameterAreaPoints", "invalid parameter area: {reason}")
	msgBeforeAndAfter   = message.Define("beforeAndAfter", "use before or after, not both")
	msgRangeBackwards   = message.Define("rangeBackwards", "to has to be greater than from")
	msgFamilyUnknown    = message.Define("familyUnknown", "unknown family \"{family}\"")
	msgCameraOfArea     = message.Define("areaCameraUnknown", "camera \"{camera}\" of the area not registered")
	msgCameraWithoutIt  = message.Define("areaNotInCamera", "camera \"{camera}\" has no area \"{area}\"")
	msgStoredAreaBroken = message.Define("areaBroken", "area \"{area}\" of camera \"{camera}\": {reason}")

	// Login and people.
	msgWrongLogin      = message.Define("wrongLogin", "invalid username or password")
	msgTooManyAttempts = message.Define("tooManyAttempts", "too many attempts; try again in {seconds} s")
	msgAuthOff         = message.Define("authOff", "authentication is off: set server.username and server.password in dwnvr.yaml")
	msgOwnerPassInYAML = message.Define("ownerPasswordInYaml", "the owner's password lives in dwnvr.yaml, and is changed there")
	msgInviteMalformed = message.Define("inviteMalformed", "invalid link: send the link as the screen shows it")
	msgInviteOfOther   = message.Define("inviteOfSomeoneElse", "the link isn't this person's")
	msgPersonNoEmail   = message.Define("personWithoutEmail", "{name} has no e-mail registered")

	msgCreatingUser     = message.Define("creatingUser", "creating the user")
	msgCheckingUser     = message.Define("checkingUser", "checking the new user")
	msgRemovingUser     = message.Define("removingUser", "removing the user")
	msgCreatingLink     = message.Define("creatingLink", "generating the new link")
	msgCheckingLink     = message.Define("checkingLink", "checking the link")
	msgChangingEmail    = message.Define("changingEmail", "changing the e-mail")
	msgCheckingEmail    = message.Define("checkingEmail", "checking the e-mail")
	msgChangingName     = message.Define("changingName", "changing the name")
	msgChangingLang     = message.Define("changingLanguage", "changing the language")
	msgChangingPass     = message.Define("passwordChanging", "changing the password")
	msgSettingPass      = message.Define("passwordSetting", "setting the password")
	msgSessionAfterPass = message.Define("openingSessionAfterChange", "opening the session of who just changed the password")
	msgSessionAfterSet  = message.Define("openingSessionAfterInvite", "opening the session of who just set the password")
	msgSavingAvatar     = message.Define("savingAvatar", "storing the photo")
	msgRemovingAvatar   = message.Define("removingAvatar", "removing the photo")
	msgOpeningAvatar    = message.Define("openingAvatar", "opening the photo")

	// E-mail. `reason` is a message of the config or email package, or the
	// answer of the e-mail server as it came.
	msgEmailNotSet    = message.Define("emailNotSetUp", "e-mail is off: set up the smtp section of dwnvr.yaml (see docs/configuration.md)")
	msgEmailOff       = message.Define("emailOff", "e-mail is off: {reason}")
	msgEmailDidNotGo  = message.Define("emailNotSent", "the e-mail didn't go: {reason}")
	msgCameraRejected = message.Define("cameraRejected", "{problems}")

	// Cameras and go2rtc.
	msgStreamNotFound     = message.Define("streamNotFound", "go2rtc has no stream called \"{stream}\"")
	msgStreamUnknown      = message.Define("streamUnknown", "go2rtc has no stream with that name")
	msgCameraUnknown      = message.Define("cameraUnknown", "camera \"{camera}\" not registered")
	msgCameraNotFound     = message.Define("cameraNotFound", "camera not registered")
	msgSavingCameras      = message.Define("savingCameras", "writing cameras.json")
	msgReadingCameraIndex = message.Define("readingCameraIndex", "reading the camera's index")
	msgRestartRefused     = message.Define("go2rtcRestartRefused", "go2rtc didn't accept restarting: {reason}")
	msgGo2rtcNoAnswer     = message.Define("go2rtcNoAnswer", "go2rtc didn't answer")
	msgGo2rtcURLInvalid   = message.Define("go2rtcUrlInvalid", "invalid go2rtc URL")
	msgGo2rtcUnavailable  = message.Define("go2rtcUnavailable", "go2rtc unavailable")
	msgGo2rtcNotSet       = message.Define("go2rtcNotSetUp", "not configured")

	// The Settings screen.
	msgSettingsUnreadable = message.Define("settingsUnreadable", "settings.json can't be read, and nothing is saved over it: fix the file, or delete it, and restart dwnvr")
	msgSettingsDelete     = message.Define("settingsDeleteRecordings", "this change deletes recordings, and needs a confirmation")
	msgCountingLoss       = message.Define("countingRecordingsToDelete", "checking which recordings the change deletes")
	msgSavingSettings     = message.Define("savingSettings", "writing settings.json")

	// Recordings and detections.
	msgDeletingRecordings = message.Define("deletingRecordings", "deleting the recordings")
	msgListingOrphans     = message.Define("listingOrphans", "listing orphan recordings")
	msgNoRecordings       = message.Define("noRecordings", "there are no recordings for this camera")
	msgNoneInRange        = message.Define("noRecordingInRange", "no recording in the range")
	msgSegmentNotFound    = message.Define("segmentNotFound", "segment not found")
	msgSegmentNotInIndex  = message.Define("segmentNotInIndex", "segment not found in the index")
	msgSegmentNoFragment  = message.Define("segmentWithoutFragment", "segment without an indexed first fragment")
	msgExportTooLong      = message.Define("exportTooLong", "range over the maximum of {minutes} min")
	msgExportTwoCodecs    = message.Define("exportAcrossCodecs", "the range crosses a codec change; export the parts separately")
	msgReadingIndex       = message.Define("readingIndex", "reading the index")
	msgReadingInit        = message.Define("readingInit", "reading the init segment")
	msgInitUnreadable     = message.Define("initUnreadable", "unreadable init segment")
	msgInitWithoutVideo   = message.Define("initWithoutVideo", "init without a video track")
	msgReadingMotion      = message.Define("readingMotionMarks", "reading the motion marks")
	msgReadingDetections  = message.Define("readingDetections", "reading the detections")
	msgReadingDays        = message.Define("readingDetectionDays", "reading the days with detections")
	msgNoFrame            = message.Define("detectionWithoutFrame", "detection without a frame")
	msgOpeningFrame       = message.Define("openingFrame", "opening the frame")

	// The write test of the storage, in Diagnostics.
	msgWriteStuck        = message.Define("writeTestStuck", "the previous test hasn't finished yet: the disk isn't responding")
	msgWriteTimeout      = message.Define("writeTestTimeout", "the disk didn't respond in {seconds} s")
	msgWriteReadOnly     = message.Define("writeTestReadOnly", "the file system is read-only")
	msgWriteNoPermission = message.Define("writeTestNoPermission", "no write permission (check DWNVR_UID and DWNVR_GID)")
	msgWriteDiskFull     = message.Define("writeTestDiskFull", "disk full")
	msgWriteNoDirectory  = message.Define("writeTestNoDirectory", "the storage directory doesn't exist")
	msgWriteFailed       = message.Define("writeTestFailed", "it failed (details in the dwnvr log)")
)
