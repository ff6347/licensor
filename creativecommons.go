// ABOUTME: Fetches Creative Commons licenses from creativecommons.org
// ABOUTME: Provides metadata and plaintext license bodies for CC licenses not in choosealicense.com

package main

// ccLicenseMeta holds metadata for a Creative Commons license
type ccLicenseMeta struct {
	Name   string
	SpdxID string
	Type   string
}

// ccLicenseMetadata contains the CC 4.0 licenses not available in choosealicense.com
var ccLicenseMetadata = map[string]ccLicenseMeta{
	"cc-by-nd-4.0": {
		Name:   "Creative Commons Attribution No Derivatives 4.0 International",
		SpdxID: "CC-BY-ND-4.0",
		Type:   "restrictive",
	},
	"cc-by-nc-4.0": {
		Name:   "Creative Commons Attribution Non Commercial 4.0 International",
		SpdxID: "CC-BY-NC-4.0",
		Type:   "non-commercial",
	},
	"cc-by-nc-sa-4.0": {
		Name:   "Creative Commons Attribution Non Commercial Share Alike 4.0 International",
		SpdxID: "CC-BY-NC-SA-4.0",
		Type:   "non-commercial",
	},
	"cc-by-nc-nd-4.0": {
		Name:   "Creative Commons Attribution Non Commercial No Derivatives 4.0 International",
		SpdxID: "CC-BY-NC-ND-4.0",
		Type:   "non-commercial",
	},
}
