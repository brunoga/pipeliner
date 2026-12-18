package entry

import "time"

// Standard field name constants. Provider-specific fields (tvdb_*, tmdb_*, etc.)
// retain raw API values; these standard fields hold normalised, human-readable
// equivalents usable in conditions, pathfmt patterns, and templates.
//
// Naming convention: fields are prefixed by their info type (video_, series_,
// movie_, torrent_, file_, rss_) except for the three GenericInfo fields
// (title, description, published_date) which apply to every entry type.
const (
	// GenericInfo — no prefix, universal.
	FieldTitle          = "title"
	FieldDescription    = "description"
	FieldPublishedDate  = "published_date"
	FieldEnriched       = "enriched"        // true when an external metainfo provider successfully enriched this entry
	FieldLibraryQuality = "library_quality" // quality of the matching media-library copy, set by the library filter

	// Release-window dates from TMDb, for gating on how a film can have been
	// sourced: a release appearing before the digital date is CAM/TS-sourced;
	// before the physical date, at best a streaming/PVOD rip.
	FieldMovieDigitalRelease  = "movie_digital_release"  // first digital (PVOD/streaming) release date
	FieldMoviePhysicalRelease = "movie_physical_release" // first physical (disc) release date

	// Whether the film was released in 3D by its studio, from the 3D film
	// lists metainfo_3d reads. A 3D copy of a film without one is a fan
	// conversion of the 2D film, however the release is labelled.
	FieldMovie3DOfficial = "movie_3d_official" // the studio released the film in 3D (shot in 3D or converted for release)
	FieldMovie3DNative   = "movie_3d_native"   // the film was shot in 3D rather than converted

	FieldVideoBitrateMbps     = "video_bitrate_mbps"     // implied VIDEO bitrate (container minus an audio estimate), set by the bitrate filter
	FieldContainerBitrateMbps = "container_bitrate_mbps" // implied bitrate of the whole file (size / runtime), set by the bitrate filter

	// The probe_* fields report what a release's own container states, read
	// from a sample of the torrent before it is downloaded. They exist because
	// a release name lies and a container does not: "COMPLETE BLURAY FULL-SBS"
	// is a side-by-side re-encode, "2160p" is sometimes a starved upscale.
	//
	// A field is absent when the container does not state it, so a condition
	// should test what it needs rather than assume the set is complete. In
	// particular FieldProbeIs3D is explicit in both directions: false means
	// the source says it is 2D, which is as useful an answer as true.
	FieldProbeOK   = "probe_ok"
	FieldProbeKind = "probe_kind"
	FieldProbeIs3D = "probe_is_3d"
	// FieldProbeUnreachable is true when nothing in the swarm would serve the
	// sample. Distinct from probe_ok=false, which also covers a parse failure
	// or a missing .torrent: this one says the full download would not have
	// gone any better either, which a tracker scrape cannot tell you.
	FieldProbeUnreachable = "probe_unreachable"
	FieldProbe3DLayout    = "probe_3d_layout"
	FieldProbeWidth       = "probe_width"
	FieldProbeHeight      = "probe_height"
	FieldProbeVideoCodec  = "probe_video_codec"
	FieldProbeDurationSec = "probe_duration_sec"
	// FieldProbeBitrateMbps is measured: the torrent's size over the
	// container's own duration, with no dependence on an enrichment runtime.
	// Kept separate from video_bitrate_mbps so the bitrate filter's estimate
	// and this measurement never silently overwrite one another.
	FieldProbeBitrateMbps       = "probe_bitrate_mbps"
	FieldProbeAudioCodecs       = "probe_audio_codecs"
	FieldProbeAudioLanguages    = "probe_audio_languages"
	FieldProbeSubtitleLanguages = "probe_subtitle_languages"
	FieldProbeBaseViewRight     = "probe_base_view_right"
	FieldProbeUpscale           = "probe_upscale" // coded frame is smaller than the resolution the name claims
	// FieldProbePieces and FieldProbeBytes record what the probe cost. On a
	// private tracker those bytes count against a ratio, so they are reported
	// rather than left to be guessed at.
	FieldProbePieces = "probe_pieces"
	FieldProbeBytes  = "probe_bytes"

	// Settle provenance, set by the movies/series filters when a release is
	// downloaded after waiting out a settle window. Carried into the failure
	// and download logs so the cost of settling is measurable: if settled
	// releases start failing disproportionately, the wait is doing harm.
	FieldSettled        = "settled"         // released after a settle window
	FieldSettledRevived = "settled_revived" // …and rebuilt from the recorded winner, no longer in any feed
	// FieldSource identifies the origin of an entry in the form "plugin:identifier"
	// (e.g. "jackett:1337x", "rss:nyaa.si", "filesystem:/downloads/watch").
	// Set by every source plugin; never mutated by processors or sinks.
	FieldSource = "source"
	// FieldSourceID is the identifier the SOURCE uses for this item, stable
	// across runs. It is deliberately scoped to the source rather than global:
	// a Jackett GUID identifies a torrent on one tracker, and the same torrent
	// on another tracker has a different one. Pair it with FieldSource, which
	// already names the origin, and the two are unique together.
	//
	// It exists because the obvious identifier is often not stable. Jackett
	// re-encrypts its proxy download links on every search, so a URL-keyed
	// blocklist never matches the same release twice — that is how one dead
	// torrent was re-grabbed nine times. An info hash solves it where the
	// indexer supplies one, but 3dtorrents supplies none at all, so there was
	// nothing durable left to key on.
	//
	// Use Entry.StableKeys rather than reading this directly: identity is a
	// ladder, and the info hash outranks this because it is global.
	FieldSourceID = "source_id"

	// VideoInfo — video_ prefix, shared by movies and series.
	FieldVideoYear          = "video_year"
	FieldVideoLanguage      = "video_language"
	FieldVideoOriginalTitle = "video_original_title"
	FieldVideoCountry       = "video_country"
	FieldVideoGenres        = "video_genres"
	FieldVideoRating        = "video_rating"
	FieldVideoPoster        = "video_poster"
	FieldVideoCast          = "video_cast"
	FieldVideoContentRating = "video_content_rating"
	FieldVideoRuntime       = "video_runtime"
	FieldVideoTrailers      = "video_trailers"
	FieldVideoAliases       = "video_aliases"
	FieldVideoImdbID        = "video_imdb_id"
	FieldVideoQuality       = "video_quality"
	FieldVideoResolution    = "video_resolution"
	FieldVideoSource        = "video_source"
	FieldVideoIs3D          = "video_is_3d"
	// FieldVideoLayout3D is the 3D layout the NAME states: "mvc", "mv-hevc",
	// "full", "half", "conv", or "unspecified" when the release is 3D but never said
	// how the views are packed. It shares probe_3d_layout's vocabulary, so a
	// rule can compare what the name claims against what the disc reports.
	FieldVideoLayout3D   = "video_3d_layout"
	FieldVideoProper     = "video_proper"
	FieldVideoRepack     = "video_repack"
	FieldVideoPopularity = "video_popularity"
	FieldVideoVotes      = "video_votes"
	FieldVideoHomepage   = "video_homepage"

	// MovieInfo — movie_ prefix.
	FieldMovieTitle   = "movie_title"
	FieldMovieTagline = "movie_tagline"

	// SeriesInfo — series_ prefix.
	FieldSeriesSeason             = "series_season"
	FieldSeriesEpisode            = "series_episode"
	FieldSeriesEpisodeID          = "series_episode_id"
	FieldSeriesNetwork            = "series_network"
	FieldSeriesStatus             = "series_status"
	FieldSeriesFirstAirDate       = "series_first_air_date"
	FieldSeriesLastAirDate        = "series_last_air_date"
	FieldSeriesAirDate            = "series_air_date"
	FieldSeriesNextAirDate        = "series_next_air_date"
	FieldSeriesEpisodeTitle       = "series_episode_title"
	FieldSeriesEpisodeDescription = "series_episode_description"
	FieldSeriesEpisodeAirDate     = "series_episode_air_date"
	FieldSeriesEpisodeImage       = "series_episode_image"
	FieldSeriesService            = "series_service"
	FieldSeriesDoubleEpisode      = "series_double_episode"
	// A season pack: series_pack is true, series_pack_id is its identity within
	// the show ("S01", "S01-S03", "COMPLETE"), series_season its first season
	// and series_season_end its last when it covers more than one. A pack has
	// no series_episode_id, which is what keeps it out of every episode-shaped
	// pipeline.
	FieldSeriesPack      = "series_pack"
	FieldSeriesPackID    = "series_pack_id"
	FieldSeriesSeasonEnd = "series_season_end"
	// FieldSeriesName is the normalized (lowercased, separator-collapsed) show
	// name used as the series tracker key. Distinct from FieldTitle, which
	// holds the human-readable display name.
	FieldSeriesName = "series_name"
	// FieldSeriesLifecycle classifies a tracked show's follow lifecycle.
	// Values: SeriesLifecycleComplete, SeriesLifecycleDormant,
	// SeriesLifecycleActive. Set by the series_lifecycle processor.
	FieldSeriesLifecycle = "series_lifecycle"
	// Tracker aggregate fields emitted by the series_tracker source — one
	// entry per tracked show, summarising its per-episode records.
	FieldSeriesEpisodeCount     = "series_episode_count"      // downloaded episodes on record
	FieldSeriesNewestEpisode    = "series_newest_episode"     // highest tracked episode ID (e.g. S03E08)
	FieldSeriesLastDownloadedAt = "series_last_downloaded_at" // most recent download timestamp
	FieldSeriesInactive         = "series_inactive"           // true when the show is deactivated in the tracker
	// Aired-vs-tracked comparison fields set by series_lifecycle when the
	// TVDB episode list was fetched successfully.
	FieldSeriesAiredEpisodeCount   = "series_aired_episode_count"
	FieldSeriesMissingEpisodeCount = "series_missing_episode_count"

	// MediaType is set by metainfo_file to classify an entry as "series",
	// "movie", or "" (neither/unknown). Downstream filters and route() can use
	// it to dispatch entries by detected media type without re-parsing the title.
	FieldMediaType = "media_type"

	// MediaType values written by metainfo_file.
	MediaTypeSeries = "series"
	MediaTypeMovie  = "movie"

	// FieldSeriesLifecycle values written by the series_lifecycle processor.
	SeriesLifecycleComplete = "complete" // ended and every aired episode is tracked
	SeriesLifecycleDormant  = "dormant"  // ended but aired episodes are missing (backfill candidate)
	SeriesLifecycleActive   = "active"   // still running, upcoming, or status unknown

	// RoutePort is set by the route processor on matched entries to identify
	// which named port they matched. Used by route_selector nodes downstream.
	FieldRoutePort = "_route_port"

	// FieldSeriesTrackerName carries the normalized matched show name (the
	// series tracker key) from the series or premiere filter's match phase to
	// its commit phase. Internal (underscore-prefixed); also read by the
	// torrent sinks' grab records so failed-grab recovery can un-track the
	// episode.
	FieldSeriesTrackerName = "_series_tracker_name"

	// FieldMoviesTrackerTitle carries the matched (normalized) movie title —
	// the movies tracker key — from the movies filter's match phase to its
	// commit phase. Internal; also read by the torrent sinks' grab records.
	FieldMoviesTrackerTitle = "_movies_tracker_title"

	// FieldSeriesTrackerEpisodeID and the three numbers beside it complete the
	// series tracker key alongside FieldSeriesTrackerName, carrying the
	// episode identity the filter actually decided with.
	//
	// They exist for the same reason the movies ones below do: series_episode_id
	// is not stable across a run. metainfo_tvdb re-parses the release name and
	// overwrites it (along with series_season / series_episode) with whatever
	// its own parse yields, and it normally sits DOWNSTREAM of the series and
	// premiere filters. Commit runs last, so reading those fields there can
	// key the record to a different episode than the one the decision was
	// made about — which both re-downloads the episode and leaves a record
	// against an episode nobody grabbed.
	FieldSeriesTrackerEpisodeID = "_series_tracker_episode_id"
	FieldSeriesTrackerSeason    = "_series_tracker_season"
	FieldSeriesTrackerEpisode   = "_series_tracker_episode"
	FieldSeriesTrackerDouble    = "_series_tracker_double_episode"

	// FieldSeriesTrackerTVDBID carries the TheTVDB id the series filter knows
	// the matched show by, from the list or from the tracker's own records, to
	// commit, which records it. Never an id metainfo_tvdb resolved by name
	// search: that runs downstream and can land on a same-named show, and a
	// wrong id recorded here would then refuse the right show's releases.
	FieldSeriesTrackerTVDBID = "_series_tracker_tvdb_id"

	// FieldMoviesTrackerYear and FieldMoviesTrackerIs3D complete the movies
	// tracker key alongside FieldMoviesTrackerTitle, carrying the year and 3D
	// flag the filter actually decided with.
	//
	// They exist because video_year is not stable across a run: the external
	// metadata plugins (metainfo_tmdb/trakt/tvdb) overwrite it with the year
	// of whichever title they matched, and they normally sit DOWNSTREAM of the
	// movies filter. Commit runs last, so reading video_year there can yield a
	// different year than the upgrade decision used — storing the record under
	// a key no later lookup will find, which re-downloads the film on every
	// subsequent run. Stamping the key at decision time keeps the write and
	// the read in agreement.
	FieldMoviesTrackerYear = "_movies_tracker_year"
	FieldMoviesTrackerIs3D = "_movies_tracker_is_3d"

	// FieldMoviesSettleKey is the settle window the movies filter held a
	// release in. It can differ from the tracker key's year by one: a film
	// released a year after its festival premiere is named with either year,
	// and both releases join one window. Commit clears this key, so it clears
	// the window that actually held the release.
	FieldMoviesSettleKey = "_movies_settle_key"

	// FieldMoviesTrackerBucket names the store bucket the movies filter wrote
	// to, so failed-grab recovery un-tracks from the same place. A node with
	// local=true keeps its own bucket, and guessing from the task name alone
	// would be wrong for a task whose movies node is shared.
	FieldMoviesTrackerBucket = "_movies_tracker_bucket"

	// EmptyMarker is set to true on the synthetic marker entry emitted by
	// the report_empty processor when its upstream was empty. Downstream
	// expressions can branch on it to distinguish marker-fired runs from
	// runs with real entries.
	FieldEmptyMarker = "empty_marker"

	// TorrentInfo — torrent_ prefix.
	FieldTorrentInfoHash  = "torrent_info_hash"
	FieldTorrentFileSize  = "torrent_file_size"
	FieldTorrentFileCount = "torrent_file_count"
	FieldTorrentFiles     = "torrent_files"
	// FieldTorrentArchive is true when the torrent's video is packed in
	// archives (RAR, ZIP, 7z) rather than shipped as video files; see
	// ArchivedPayload.
	FieldTorrentArchive      = "torrent_archive"
	FieldTorrentSeeds        = "torrent_seeds"
	FieldTorrentLeechers     = "torrent_leechers"
	FieldTorrentGrabs        = "torrent_grabs" // number of times downloaded from the indexer
	FieldTorrentAnnounce     = "torrent_announce"
	FieldTorrentAnnounceList = "torrent_announce_list"
	FieldTorrentCreatedBy    = "torrent_created_by"
	FieldTorrentCreationDate = "torrent_creation_date"
	FieldTorrentPrivate      = "torrent_private"
	// FieldTorrentLinkType is set by sources that can determine the link type
	// without an HTTP fetch (e.g. Jackett via the Torznab magneturl attribute).
	// Values: "torrent" (URL serves a .torrent file) or "magnet" (URL is a
	// magnet URI). When absent, metainfo plugins fall back to URL inspection.
	FieldTorrentLinkType = "torrent_link_type"

	// Torrent session fields — set by the torrent_session source, which emits
	// one entry per torrent in a download client's session. The info-hash is
	// carried in FieldTorrentInfoHash (same field the metainfo plugins set).
	FieldTorrentState        = "torrent_state"         // normalized client state, see torrentclient.States
	FieldTorrentRatio        = "torrent_ratio"         // upload ratio (float)
	FieldTorrentSeedTime     = "torrent_seed_time"     // cumulative seeding time in seconds
	FieldTorrentAddedAt      = "torrent_added_at"      // when the torrent was added to the session
	FieldTorrentLastActivity = "torrent_last_activity" // last upload/download activity (absent when unknown)
	FieldTorrentProgress     = "torrent_progress"      // download completion percentage, 0-100
	FieldTorrentError        = "torrent_error"         // client error message when torrent_state == "errored"
	// FieldTorrentGrabTitle and FieldTorrentGrabPipeline say what pipeliner
	// added the torrent as: the release name and the pipeline, from the grab
	// record written when a download sink added it. A client names a torrent
	// after its content, which can be a folder called "Downloads"; this is
	// the name the release was found under. Absent for torrents pipeliner did
	// not add.
	FieldTorrentGrabTitle    = "torrent_grab_title"
	FieldTorrentGrabPipeline = "torrent_grab_pipeline"
	// FieldTorrentFailedReason is torrent_failed's verdict on a torrent it
	// accepts as dead. It outlives the accept reason, which every later node
	// that accepts the entry overwrites.
	FieldTorrentFailedReason = "torrent_failed_reason"
	FieldTorrentDownloadDir  = "torrent_download_dir"    // directory the torrent's data lives in
	FieldTorrentDownloaded   = "torrent_downloaded"      // all-time downloaded payload in bytes
	FieldTorrentUploaded     = "torrent_uploaded"        // all-time uploaded payload in bytes
	FieldTorrentDownRate     = "torrent_download_rate"   // current download rate in bytes/second
	FieldTorrentUpRate       = "torrent_upload_rate"     // current upload rate in bytes/second
	FieldTorrentConnSeeds    = "torrent_connected_seeds" // connected peers that have the complete torrent
	FieldTorrentConnPeers    = "torrent_connected_peers" // connected peers that do not have it all
	FieldTorrentETA          = "torrent_eta"             // estimated seconds to completion (absent when unknown)
	FieldTorrentLabel        = "torrent_label"           // client-side label/category (absent when unset)
	FieldTorrentTrackerHost  = "torrent_tracker_host"    // primary tracker host (absent when unknown)
	FieldTorrentCompletedAt  = "torrent_completed_at"    // when the download finished (absent while incomplete)

	// FileInfo — file_ prefix.
	FieldFileName         = "file_name"
	FieldFileExtension    = "file_extension"
	FieldFileLocation     = "file_location"
	FieldFileSize         = "file_size"
	FieldFileModifiedTime = "file_modified_time"

	// RSSInfo — rss_ prefix.
	FieldRSSFeed          = "rss_feed"
	FieldRSSGUID          = "rss_guid"
	FieldRSSLink          = "rss_link"
	FieldRSSEnclosureURL  = "rss_enclosure_url"
	FieldRSSEnclosureType = "rss_enclosure_type"
	// FieldRSSCategory is the item category from the standard RSS <category> element
	// or namespace extensions (e.g. nyaa:category). Multiple categories are
	// joined with ", ".
	FieldRSSCategory = "rss_category"

	// BlurayInfo — bluray_ prefix. Set by the bluray_releases source and the
	// metainfo_bluray processor. Distinct from video_is_3d (which describes the
	// release file itself); bluray_3d_release means a real 3D Blu-ray exists in
	// the Blu-ray.com catalog for this movie.
	FieldBlurayID           = "bluray_id"
	FieldBlurayParentID     = "bluray_parent_id"
	FieldBlurayURL          = "bluray_url"
	FieldBlurayFormat       = "bluray_format" // "BD", "UHD", "BD3D", "DVD"
	FieldBlurayStudio       = "bluray_studio"
	FieldBlurayCountry      = "bluray_country"
	FieldBlurayYear         = "bluray_year"
	FieldBlurayReleaseDate  = "bluray_release_date" // "YYYY-MM-DD"
	FieldBlurayRuntimeMin   = "bluray_runtime_minutes"
	FieldBlurayRated        = "bluray_rated"
	FieldBlurayCodec        = "bluray_codec"
	FieldBlurayResolution   = "bluray_resolution"
	FieldBlurayAspectRatio  = "bluray_aspect_ratio"
	FieldBlurayHDR          = "bluray_hdr"
	FieldBlurayEdition      = "bluray_edition"
	FieldBlurayAudio        = "bluray_audio"
	FieldBluraySubtitles    = "bluray_subtitles"
	FieldBlurayPlayback     = "bluray_playback"
	FieldBlurayCoverURL     = "bluray_cover_url"
	FieldBlurayRating       = "bluray_rating"
	FieldBlurayReviewRating = "bluray_review_rating"
	FieldBlurayUserRating   = "bluray_user_rating"
	FieldBlurayNative3D     = "bluray_native_3d"
	FieldBlurayConverted3D  = "bluray_converted_3d"
	FieldBluray3DRelease    = "bluray_3d_release"    // movie has a real 3D Blu-ray release
	FieldBlurayIs3DEdition  = "bluray_is_3d_edition" // this specific release is the 3D edition
)

// --- Tier 1: Generic ---

// GenericInfo holds fields applicable to any entry type.
type GenericInfo struct {
	Title         string
	Description   string
	PublishedDate string
	Enriched      bool // set to true by external metainfo providers (TVDB, TMDb, Trakt, etc.)
}

// --- Tier 2: Video ---

// VideoInfo holds fields shared by all video content (movies and series).
type VideoInfo struct {
	GenericInfo
	// Layout3D is the name-stated 3D layout; see FieldVideoLayout3D.
	Layout3D      string
	Year          int
	Language      string
	OriginalTitle string
	Country       string
	Genres        []string
	Rating        float64
	Poster        string
	Cast          []string
	ContentRating string
	Runtime       int
	Trailers      []string
	Aliases       []string
	ImdbID        string
	Quality       string
	Resolution    string
	Source        string
	Is3D          bool
	Proper        bool // PROPER release marker — corrected re-release of any video content
	Repack        bool // REPACK release marker
	Popularity    float64
	Votes         int
	Homepage      string
}

// --- Tier 3a: Movie ---

// MovieInfo holds movie-specific fields on top of VideoInfo.
type MovieInfo struct {
	VideoInfo
	Tagline string
}

// --- Tier 3b: Series ---

// SeriesInfo holds series-specific fields on top of VideoInfo.
type SeriesInfo struct {
	VideoInfo
	Season             int
	Episode            int
	EpisodeID          string
	Network            string
	Status             string
	FirstAirDate       time.Time
	LastAirDate        time.Time
	NextAirDate        time.Time
	EpisodeTitle       string
	EpisodeDescription string
	EpisodeAirDate     time.Time
	EpisodeImage       string
	Service            string
	DoubleEpisode      int
}

// --- Leaf: Torrent ---

// TorrentInfo holds all BitTorrent-specific metadata.
type TorrentInfo struct {
	GenericInfo
	FileSize     int64
	FileCount    int
	Files        []string
	Seeds        int
	Leechers     int
	InfoHash     string
	Announce     string
	AnnounceList []string
	CreatedBy    string
	CreationDate time.Time
	Private      bool
}

// --- Leaf: File ---

// FileInfo holds filesystem entry metadata.
type FileInfo struct {
	GenericInfo
	Filename     string
	Extension    string
	Location     string
	FileSize     int64
	ModifiedTime time.Time
}

// --- Leaf: RSS ---

// RSSInfo holds RSS/Atom feed entry metadata.
type RSSInfo struct {
	GenericInfo
	Feed          string
	GUID          string
	Link          string
	EnclosureURL  string
	EnclosureType string
}

// --- Setters ---

// SetTitleIfEmpty writes v to FieldTitle only if no value is already present.
// Inferred-title plugins (metainfo_file, metainfo_torrent, metainfo_magnet —
// which read titles from filenames or torrent display names) use this so they
// never clobber a canonical title set by an external metadata provider
// (metainfo_tmdb, metainfo_tvdb, metainfo_trakt).
func (e *Entry) SetTitleIfEmpty(v string) {
	if v == "" {
		return
	}
	if existing, ok := e.Fields[FieldTitle].(string); ok && existing != "" {
		return
	}
	e.Fields[FieldTitle] = v
}

// SetGenericInfo writes non-zero Tier-1 fields into the entry's Fields map.
func (e *Entry) SetGenericInfo(info GenericInfo) {
	if info.Title != "" {
		e.Fields[FieldTitle] = info.Title
	}
	if info.Description != "" {
		e.Fields[FieldDescription] = info.Description
	}
	if info.PublishedDate != "" {
		e.Fields[FieldPublishedDate] = info.PublishedDate
	}
	if info.Enriched {
		e.Fields[FieldEnriched] = true
	}
}

// SetVideoInfo writes non-zero VideoInfo fields into the entry's Fields map.
func (e *Entry) SetVideoInfo(info VideoInfo) {
	e.SetGenericInfo(info.GenericInfo)
	if info.Year > 0 {
		e.Fields[FieldVideoYear] = info.Year
	}
	if info.Language != "" {
		e.Fields[FieldVideoLanguage] = info.Language
	}
	if info.OriginalTitle != "" {
		e.Fields[FieldVideoOriginalTitle] = info.OriginalTitle
	}
	if info.Country != "" {
		e.Fields[FieldVideoCountry] = info.Country
	}
	if len(info.Genres) > 0 {
		e.Fields[FieldVideoGenres] = info.Genres
	}
	if info.Rating > 0 {
		e.Fields[FieldVideoRating] = info.Rating
	}
	if info.Poster != "" {
		e.Fields[FieldVideoPoster] = info.Poster
	}
	if len(info.Cast) > 0 {
		e.Fields[FieldVideoCast] = info.Cast
	}
	if info.ContentRating != "" {
		e.Fields[FieldVideoContentRating] = info.ContentRating
	}
	if info.Runtime > 0 {
		e.Fields[FieldVideoRuntime] = info.Runtime
	}
	if len(info.Trailers) > 0 {
		e.Fields[FieldVideoTrailers] = info.Trailers
	}
	if len(info.Aliases) > 0 {
		e.Fields[FieldVideoAliases] = info.Aliases
	}
	if info.ImdbID != "" {
		e.Fields[FieldVideoImdbID] = info.ImdbID
	}
	if info.Quality != "" {
		e.Fields[FieldVideoQuality] = info.Quality
	}
	if info.Resolution != "" {
		e.Fields[FieldVideoResolution] = info.Resolution
	}
	if info.Source != "" {
		e.Fields[FieldVideoSource] = info.Source
	}
	if info.Is3D {
		e.Fields[FieldVideoIs3D] = true
	}
	if info.Layout3D != "" {
		e.Fields[FieldVideoLayout3D] = info.Layout3D
	}
	if info.Proper {
		e.Fields[FieldVideoProper] = true
	}
	if info.Repack {
		e.Fields[FieldVideoRepack] = true
	}
	if info.Popularity > 0 {
		e.Fields[FieldVideoPopularity] = info.Popularity
	}
	if info.Votes > 0 {
		e.Fields[FieldVideoVotes] = info.Votes
	}
	if info.Homepage != "" {
		e.Fields[FieldVideoHomepage] = info.Homepage
	}
}

// SetMovieInfo writes non-zero MovieInfo fields into the entry's Fields map.
func (e *Entry) SetMovieInfo(info MovieInfo) {
	e.SetVideoInfo(info.VideoInfo)
	if info.Title != "" {
		e.Fields[FieldMovieTitle] = info.Title
	}
	if info.Tagline != "" {
		e.Fields[FieldMovieTagline] = info.Tagline
	}
}

// MoviesTrackerKey returns the movies tracker key the movies filter decided
// with: the matched title plus the year and 3D flag as they stood at decision
// time. ok is false when the entry never passed through the movies filter (no
// matched title), in which case there is nothing to track.
//
// Year falls back to video_year for entries stamped by an older build, whose
// records predate FieldMoviesTrackerYear. The fallback reproduces the old
// (buggy) behaviour rather than inventing a year, so nothing silently shifts
// key on upgrade.
func (e *Entry) MoviesTrackerKey() (title string, year int, is3D bool, ok bool) {
	title = e.GetString(FieldMoviesTrackerTitle)
	if title == "" {
		return "", 0, false, false
	}
	if _, stamped := e.Fields[FieldMoviesTrackerYear]; stamped {
		return title, e.GetInt(FieldMoviesTrackerYear), e.GetBool(FieldMoviesTrackerIs3D), true
	}
	return title, e.GetInt(FieldVideoYear), e.GetBool(FieldVideoIs3D), true
}

// SeriesTrackerKey is the series tracker key the series or premiere filter
// decided with, plus the episode numbers the tracker needs to mark the parts
// of a double episode.
type SeriesTrackerKey struct {
	Show          string
	EpisodeID     string
	Season        int
	Episode       int
	DoubleEpisode int
}

// SeriesTrackerKey returns the key the filter decided with. ok is false when
// the entry never passed through a series or premiere filter (no matched show,
// or no episode id), in which case there is nothing to track.
//
// The episode fields fall back to series_episode_id and friends for entries
// stamped by an older build, whose records predate
// FieldSeriesTrackerEpisodeID. The fallback reproduces the old (unstable)
// behaviour rather than inventing an identity.
func (e *Entry) SeriesTrackerKey() (SeriesTrackerKey, bool) {
	k := SeriesTrackerKey{Show: e.GetString(FieldSeriesTrackerName)}
	if k.Show == "" {
		return SeriesTrackerKey{}, false
	}
	if _, stamped := e.Fields[FieldSeriesTrackerEpisodeID]; stamped {
		k.EpisodeID = e.GetString(FieldSeriesTrackerEpisodeID)
		k.Season = e.GetInt(FieldSeriesTrackerSeason)
		k.Episode = e.GetInt(FieldSeriesTrackerEpisode)
		k.DoubleEpisode = e.GetInt(FieldSeriesTrackerDouble)
	} else {
		k.EpisodeID = e.GetString(FieldSeriesEpisodeID)
		k.Season = e.GetInt(FieldSeriesSeason)
		k.Episode = e.GetInt(FieldSeriesEpisode)
		k.DoubleEpisode = e.GetInt(FieldSeriesDoubleEpisode)
	}
	if k.EpisodeID == "" {
		return SeriesTrackerKey{}, false
	}
	return k, true
}

// SetSeriesInfo writes non-zero SeriesInfo fields into the entry's Fields map.
func (e *Entry) SetSeriesInfo(info SeriesInfo) {
	e.SetVideoInfo(info.VideoInfo)
	if info.Season > 0 {
		e.Fields[FieldSeriesSeason] = info.Season
	}
	if info.Episode > 0 {
		e.Fields[FieldSeriesEpisode] = info.Episode
	}
	if info.EpisodeID != "" {
		e.Fields[FieldSeriesEpisodeID] = info.EpisodeID
	}
	if info.Network != "" {
		e.Fields[FieldSeriesNetwork] = info.Network
	}
	if info.Status != "" {
		e.Fields[FieldSeriesStatus] = info.Status
	}
	if !info.FirstAirDate.IsZero() {
		e.Fields[FieldSeriesFirstAirDate] = info.FirstAirDate
	}
	if !info.LastAirDate.IsZero() {
		e.Fields[FieldSeriesLastAirDate] = info.LastAirDate
	}
	if !info.NextAirDate.IsZero() {
		e.Fields[FieldSeriesNextAirDate] = info.NextAirDate
	}
	if info.EpisodeTitle != "" {
		e.Fields[FieldSeriesEpisodeTitle] = info.EpisodeTitle
	}
	if info.EpisodeDescription != "" {
		e.Fields[FieldSeriesEpisodeDescription] = info.EpisodeDescription
	}
	if !info.EpisodeAirDate.IsZero() {
		e.Fields[FieldSeriesEpisodeAirDate] = info.EpisodeAirDate
	}
	if info.EpisodeImage != "" {
		e.Fields[FieldSeriesEpisodeImage] = info.EpisodeImage
	}
	if info.Service != "" {
		e.Fields[FieldSeriesService] = info.Service
	}
	if info.DoubleEpisode > 0 {
		e.Fields[FieldSeriesDoubleEpisode] = info.DoubleEpisode
	}
}

// SetTorrentInfo writes non-zero TorrentInfo fields into the entry's Fields map.
func (e *Entry) SetTorrentInfo(info TorrentInfo) {
	e.SetGenericInfo(info.GenericInfo)
	if info.FileSize > 0 {
		e.Fields[FieldTorrentFileSize] = info.FileSize
	}
	if info.FileCount > 0 {
		e.Fields[FieldTorrentFileCount] = info.FileCount
	}
	if len(info.Files) > 0 {
		e.Fields[FieldTorrentFiles] = info.Files
		e.Fields[FieldTorrentArchive] = ArchivedPayload(info.Files)
	}
	if info.Seeds > 0 {
		e.Fields[FieldTorrentSeeds] = info.Seeds
	}
	if info.Leechers > 0 {
		e.Fields[FieldTorrentLeechers] = info.Leechers
	}
	if info.InfoHash != "" {
		e.Fields[FieldTorrentInfoHash] = info.InfoHash
	}
	if info.Announce != "" {
		e.Fields[FieldTorrentAnnounce] = info.Announce
	}
	if len(info.AnnounceList) > 0 {
		e.Fields[FieldTorrentAnnounceList] = info.AnnounceList
	}
	if info.CreatedBy != "" {
		e.Fields[FieldTorrentCreatedBy] = info.CreatedBy
	}
	if !info.CreationDate.IsZero() {
		e.Fields[FieldTorrentCreationDate] = info.CreationDate
	}
	if info.Private {
		e.Fields[FieldTorrentPrivate] = true
	}
}

// SetFileInfo writes non-zero FileInfo fields into the entry's Fields map.
func (e *Entry) SetFileInfo(info FileInfo) {
	e.SetGenericInfo(info.GenericInfo)
	if info.Location != "" {
		// For a file the path IS the identity, and unlike an indexer link it
		// does not rotate.
		e.Fields[FieldSourceID] = info.Location
	}
	if info.Filename != "" {
		e.Fields[FieldFileName] = info.Filename
	}
	if info.Extension != "" {
		e.Fields[FieldFileExtension] = info.Extension
	}
	if info.Location != "" {
		e.Fields[FieldFileLocation] = info.Location
	}
	if info.FileSize > 0 {
		e.Fields[FieldFileSize] = info.FileSize
	}
	if !info.ModifiedTime.IsZero() {
		e.Fields[FieldFileModifiedTime] = info.ModifiedTime
	}
}

// SetRSSInfo writes non-zero RSSInfo fields into the entry's Fields map.
func (e *Entry) SetRSSInfo(info RSSInfo) {
	e.SetGenericInfo(info.GenericInfo)
	if info.Feed != "" {
		e.Fields[FieldRSSFeed] = info.Feed
	}
	if info.GUID != "" {
		e.Fields[FieldRSSGUID] = info.GUID
		// An RSS GUID is required by the spec to be stable for the item, which
		// is exactly what the identity ladder wants — including the opaque
		// urn:uuid forms this package otherwise declines to treat as a URL.
		e.Fields[FieldSourceID] = info.GUID
	}
	if info.Link != "" {
		e.Fields[FieldRSSLink] = info.Link
	}
	if info.EnclosureURL != "" {
		e.Fields[FieldRSSEnclosureURL] = info.EnclosureURL
	}
	if info.EnclosureType != "" {
		e.Fields[FieldRSSEnclosureType] = info.EnclosureType
	}
}
