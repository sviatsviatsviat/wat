// Package config loads .wat.json. Read decodes it, the modules bind their
// settings through the returned File, File.Validate reports the problems, and
// File.Encode writes the merged settings for wat init.
package config
