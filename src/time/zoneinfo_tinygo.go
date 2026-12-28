package time

// This target has no file system, so never look for zoneinfo files.
var platformZoneSources = []string{}

func initLocal() {
	localLoc.name = "UTC"
}
