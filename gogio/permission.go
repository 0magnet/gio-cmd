package main

var AndroidPermissions = map[string][]string{
	"network": {
		"android.permission.INTERNET",
	},
	"networkstate": {
		"android.permission.ACCESS_NETWORK_STATE",
	},
	"bluetooth": {
		"android.permission.BLUETOOTH",
		"android.permission.BLUETOOTH_ADMIN",
		"android.permission.ACCESS_FINE_LOCATION",
	},
	"camera": {
		"android.permission.CAMERA",
	},
	"storage": {
		"android.permission.READ_EXTERNAL_STORAGE",
		"android.permission.WRITE_EXTERNAL_STORAGE",
	},
	"allfiles": {
		"android.permission.MANAGE_EXTERNAL_STORAGE",
		"android.permission.READ_EXTERNAL_STORAGE",
		"android.permission.WRITE_EXTERNAL_STORAGE",
	},
	"wakelock": {
		"android.permission.WAKE_LOCK",
	},
	"microphone": {
		"android.permission.RECORD_AUDIO",
	},
	"foreground": {
		"android.permission.FOREGROUND_SERVICE",
		"android.permission.FOREGROUND_SERVICE_SPECIAL_USE",
		"android.permission.POST_NOTIFICATIONS",
	},
}

// AndroidPermissionsMaxSDK limits a permission of a package to the API levels
// where it has an effect. A permission that another package also declares is
// kept without the limit.
var AndroidPermissionsMaxSDK = map[string]map[string]int{
	// Android 11 grants all files access with MANAGE_EXTERNAL_STORAGE, and
	// WRITE_EXTERNAL_STORAGE gives nothing more.
	// https://developer.android.com/training/data-storage/manage-all-files
	"allfiles": {
		"android.permission.WRITE_EXTERNAL_STORAGE": 29,
	},
}

// AndroidLegacyStorage lists the packages whose apps need file path access to
// shared storage on Android 10, which requestLegacyExternalStorage keeps.
// https://developer.android.com/training/data-storage/use-cases#opt-out-in-production-app
var AndroidLegacyStorage = map[string]bool{
	"allfiles": true,
}

var AndroidFeatures = map[string][]string{
	"default": {`glEsVersion="0x00020000"`, `name="android.hardware.type.pc"`},
	"bluetooth": {
		`name="android.hardware.bluetooth"`,
		`name="android.hardware.bluetooth_le"`,
	},
	"camera": {
		`name="android.hardware.camera"`,
	},
}
