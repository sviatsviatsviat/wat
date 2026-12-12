// Package config loads .wat.json. Require checks that a directory holds it,
// Read decodes it (a missing file as {}), the modules bind their settings
// through the returned File, File.Validate reports the problems, and
// File.Encode writes the merged settings for wat init.
package config
