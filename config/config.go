package config

type BandcampConfig struct {
	URL        string // API endpoint override; empty uses the official default
	User       string
	Password   string
	BrowseSort string // album browse sort order, e.g. "newest"
}

// IsSet reports whether the Bandcamp Subsonic credentials are present.
// The URL is optional (it defaults to the official endpoint).
func (b BandcampConfig) IsSet() bool {
	return b.User != "" && b.Password != ""
}
