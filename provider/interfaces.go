package provider

import (
	"context"
	"time"

	"github.com/cliamp/provider-bandcamp/playlist"
)

// Searcher is implemented by providers that support searching for tracks.
type Searcher interface {
	SearchTracks(ctx context.Context, query string, limit int) ([]playlist.Track, error)
}

// ArtistBrowser is implemented by providers that support listing artists
// and their albums.
type ArtistBrowser interface {
	Artists() ([]ArtistInfo, error)
	ArtistAlbums(artistID string) ([]AlbumInfo, error)
}

// AlbumBrowser is implemented by providers that support paginated album
// listing with configurable sort order.
type AlbumBrowser interface {
	AlbumList(sortType string, offset, size int) ([]AlbumInfo, error)
	AlbumSortTypes() []SortType
	DefaultAlbumSort() string
}

// AlbumSortSaver is implemented by providers that persist album sort changes.
type AlbumSortSaver interface {
	SaveAlbumSort(sortType string) error
}

// AlbumTrackLoader is implemented by providers that can return the tracks
// of a specific album (as opposed to a playlist).
type AlbumTrackLoader interface {
	AlbumTracks(albumID string) ([]playlist.Track, error)
}

// PlaybackReporter is implemented by providers that accept now-playing and
// playback-completion reports for tracks they originated.
type PlaybackReporter interface {
	CanReportPlayback(track playlist.Track) bool
	// ReportNowPlaying and ReportScrobble return the failure so the caller can
	// record it; reporting is best-effort and never blocks playback.
	ReportNowPlaying(track playlist.Track, position time.Duration, canSeek bool) error
	ReportScrobble(track playlist.Track, elapsed, duration time.Duration, canSeek bool) error
}

// PlaylistWriter is implemented by providers that support adding tracks
// to existing playlists.
type PlaylistWriter interface {
	AddTrackToPlaylist(ctx context.Context, playlistID string, track playlist.Track) error
}

// PlaylistTargetFilter is implemented by PlaylistWriters whose playlist list
// includes entries that cannot take new tracks, such as saved albums or
// playlists that another user owns.
type PlaylistTargetFilter interface {
	CanAddToPlaylist(pl playlist.PlaylistInfo) bool
}

// PlaylistBatchWriter is implemented by providers that support adding multiple
// tracks to existing playlists in one operation.
type PlaylistBatchWriter interface {
	AddTracksToPlaylist(ctx context.Context, playlistID string, tracks []playlist.Track) (added, skipped int, err error)
}

// PlaylistCreator is implemented by providers that support creating new
// playlists.
type PlaylistCreator interface {
	CreatePlaylist(ctx context.Context, name string) (string, error)
}

// TrackFavoriter is implemented by providers that keep a favorite state for
// tracks on their own service, such as liked or starred songs. The local
// favorites store stays the source of truth. The UI copies each change to the
// provider that owns the track.
type TrackFavoriter interface {
	// CanFavoriteTrack reports whether track belongs to this provider. It must
	// not do I/O because the UI calls it on the Update goroutine.
	CanFavoriteTrack(track playlist.Track) bool
	// SetTrackFavorite sets or clears the favorite state of track on the
	// provider's service.
	SetTrackFavorite(ctx context.Context, track playlist.Track, favorite bool) error
}

// TrackRater is implemented by providers that store a numeric rating for
// tracks on their own service. A rating of 0 removes the rating.
type TrackRater interface {
	// CanRateTrack reports whether track belongs to this provider. It must not
	// do I/O because callers may invoke it on the Update goroutine.
	CanRateTrack(track playlist.Track) bool
	// SetTrackRating sets track's rating on the provider's service. rating must
	// be between 0 and 5; 0 removes the rating.
	SetTrackRating(ctx context.Context, track playlist.Track, rating int) error
}

// Closer is implemented by providers that hold resources (sessions,
// connections) that should be released on shutdown.
type Closer interface {
	Close()
}
