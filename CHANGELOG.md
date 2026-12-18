# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.82.0] - 2026-12-18

### Added

- **`torrent_session` names each torrent after the release it was grabbed as** ([#717](https://github.com/brunoga/pipeliner/pull/717)). A client names a torrent after its content, and a release packed in a folder called "Downloads" reached the janitor's email under that name. `torrent_session` now sets `torrent_grab_title`, the release name, and `torrent_grab_pipeline` for each torrent pipeliner added. It looks them up in the grab records by info hash. Torrents added by hand get neither field.
- **`torrent_failed` keeps its verdict in `torrent_failed_reason`** ([#717](https://github.com/brunoga/pipeliner/pull/717)). A sink that accepts the entry afterwards, such as `torrent_control`, replaces the accept reason. So the janitor's email said "removed (with data)" instead of why the torrent was dead. The sample janitor card in `configs/torrent-janitor.star` now shows both new fields.

### Removed

- **Code nothing ran** ([#715](https://github.com/brunoga/pipeliner/pull/715)): the old single-hash tracker scrape, an unused response cache in the Blu-ray.com client, and several aliases and unused helpers. Behaviour is unchanged.

**Why 1.82.0**: new entry fields.

## [1.81.0] - 2026-11-21

### Changed

- **An ordering against a field an entry doesn't carry is now false** ([#712](https://github.com/brunoga/pipeliner/pull/712)). Expressions read an absent field as `""`. The comparisons `<`, `<=`, `>` and `>=` then compared it as text, and `""` sorts before every date and number. So `torrent_last_activity < daysago(30)` treated an unknown activity time as older than any date, and a retention rule written that way would have removed every torrent whose activity the client didn't report. Equality is unchanged, so `field != ""` still asks whether a field is present. A reject rule such as `video_rating < 7.0` used to refuse an entry with no rating and now lets it through. To keep refusing those, write `video_rating == "" or video_rating < 7.0`. The sample configs that relied on the old behaviour now say this explicitly.

### Fixed

- **`metainfo_tmdb` finds a film whose release name numbers its part** ([#713](https://github.com/brunoga/pipeliner/pull/713)). "The Hobbit Part 1 An Unexpected Journey" isn't a TMDb title, so a release named that way got no year and was refused. When the full title finds nothing, the search is repeated without "Part 1", "Part II" or "Part One", and finds *The Hobbit: An Unexpected Journey*. A title that really contains a part, such as *Dune: Part Two*, is still found as itself first.

**Why 1.81.0**: the expression change alters how existing rules evaluate.

## [1.80.2] - 2026-11-19

### Fixed

- **The `movies` settle window waits once per film, not once per year** ([#710](https://github.com/brunoga/pipeliner/pull/710)). The window was keyed on the exact year in the release name, while the download tracker treats years one apart as the same film. A film named with both its festival year and its release year therefore waited twice and was downloaded twice. *The Life of Chuck* premiered in 2024 and opened in 2025: its 1080p remux, named 2024, and its UHD remux, named 2025, each settled on its own. A release now joins a window already open for the same title one year either side, so the 2160p wins and only it is downloaded.

**Why 1.80.2**: a fix.

## [1.80.1] - 2026-11-17

### Fixed

- **A `route` with a catch-all port no longer warns below `dedup`** ([#708](https://github.com/brunoga/pipeliner/pull/708)). The ordering check treated every `route` as able to refuse a release, so a route placed after `dedup` was always flagged. A route with a port whose expression is always true hands every entry to some port and never refuses anything. Such a route is how a pipeline gives each group of kept releases its own `limit`, and now it passes without a warning.

**Why 1.80.1**: a fix.

## [1.80.0] - 2026-11-17

### Added

- **`trakt_list` gains `user_list`** ([#706](https://github.com/brunoga/pipeliner/pull/706)). It takes the slug of one of your own Trakt lists, the last part of the list's URL, and reads the whole list with your Trakt login. Before this, only Trakt's built-in lists such as the watchlist could be read. A pipeline can now be driven by a list you edit in Trakt. Only items of the plugin's `type` are returned, so one list can hold films and shows.

**Why 1.80.0**: a new plugin option.

## [1.79.1] - 2026-11-16

### Fixed

- **`discover` no longer files an older film under a newer one with the same title** ([#704](https://github.com/brunoga/pipeliner/pull/704)). `match_titles` compared years only when the query's text named one. A watchlist entry is titled "Dune" and carries the year 2021 in a field, so a release of Dune (1984) passed as a match for it. The release then inherited the 2021 film's TMDb ID, and `metainfo_tmdb`, which trusts an ID over the release name, relabelled it as Dune (2021). Two Dune (1984) 3D releases were filed as `Dune (2021)` this way. When the query text names no year, the query entry's `video_year` is now used.

**Why 1.79.1**: a fix.

## [1.79.0] - 2026-11-15

### Added

- **`filesystem` gains `empty_dirs`, and `delete` removes empty folders** ([#702](https://github.com/brunoga/pipeliner/pull/702)). When a torrent client deletes a removed torrent's files, it usually leaves the folder they were in. `delete` only pruned folders that one of its own deletions had emptied, so a media cleanup never removed these folders. With `empty_dirs=True`, the `filesystem` input also emits one entry per empty folder below its path. The mask does not apply to folders, and the scanned path itself is never emitted. `delete` now removes an empty folder as well as a file, and it still fails a folder that holds anything. `configs/torrent-retention.star` uses the option in media-cleanup.

**Why 1.79.0**: a new plugin option, and a sink that accepts a new kind of entry.

## [1.78.0] - 2026-11-13

### Added

- **Pipeline descriptions** ([#699](https://github.com/brunoga/pipeliner/pull/699)). `pipeline("name", description="…")` attaches a free-text explanation to a pipeline whose purpose isn't obvious from its name. Hovering the name shows it: on the dashboard card, where the name gets a dotted underline when a description is set, and on the pipeline label in the visual editor, where a new ⓘ button edits it. `/api/status` and `/api/config/parse` include it. `configs/torrent-retention.star` describes its three pipelines.

**Why 1.78.0**: a new config option.

## [1.77.1] - 2026-11-13

### Fixed

- **`torrent_leechers` is now set on Jackett results** ([#697](https://github.com/brunoga/pipeliner/pull/697)). Jackett's Torznab feed has no `leechers` attribute. It sends `peers`, which counts seeders and leechers together. Only `leechers` was read, so the field was never set, and every rule on it saw zero leechers. It is now `peers` minus `seeders`; a `leechers` attribute is still used when a server sends one.

**Why 1.77.1**: a fix.

## [1.77.0] - 2026-11-13

### Added

- **`dedup` gains `invert`** ([#695](https://github.com/brunoga/pipeliner/pull/695)). With `invert=True` the best copy of each item is set aside as kept, and the inferior copies go on, still accepted, for a cleanup to delete. An entry dedup cannot group is also kept, so having no opinion on a file never reads as "delete it". This fixes the 1.76.0 known issue: `configs/dedup-cleanup.star` now runs `accept_all → dedup(invert=True) → delete` and deletes the duplicates. The `swap_state` docs no longer show the dedup cleanup as working.

### Fixed

- **A probe no tracker answered is no longer a dead swarm** ([#694](https://github.com/brunoga/pipeliner/pull/694)). A tracker refusal, such as 3dtorrents' "torrents limit reached" while the account is at its torrent limit, left the probe with no peers. It was recorded as `probe_unreachable` for a whole `cache_ttl`, so gates refused the release for a week, and in the background it used up a retry. When every tracker errored and no piece data arrived, nothing is recorded now. A background job is retried after `retry_after` without being charged an attempt, and after 8 such tries it leaves the queue for the next run to queue again.

**Why 1.77.0**: a new plugin option, plus a fix.

## [1.76.0] - 2026-11-13

### Added

- **`limit` gains `invert`** ([#691](https://github.com/brunoga/pipeliner/pull/691)). With `invert=True` the top `n` are set aside as kept and everything ranked below them goes on, still accepted. That is the shape of a cleanup: keep the best n torrents, remove the rest. `configs/torrent-retention.star` gains `torrent-cap`, which keeps Deluge under its active-seeding limit, where queued torrents neither upload nor earn bonus points. It removes the excess with its data: least-protected trackers first, oldest first within each, and never a torrent still downloading.
- **`deluge` gains `max_upload_slots`** ([#693](https://github.com/brunoga/pipeliner/pull/693)): the number of peers each added torrent may upload to at once. A torrent can only be capped below Deluge's global limit, never given more, so favouring a ratio-strict tracker means capping the pipelines that grab from the others.

### Known issue

- **`configs/dedup-cleanup.star` deletes nothing** ([#691](https://github.com/brunoga/pipeliner/pull/691)). A filter drops the entries it rejects from its output, so `swap_state` never sees `dedup`'s losers: it flips the winners to rejected, and nothing reaches the sinks. The same applies to the `swap_state` README example it was based on. Both now say so. The fix, having `dedup` hand its losers downstream, comes separately.

**Why 1.76.0**: two new plugin options.

## [1.75.0] - 2026-11-13

Housekeeping for a download box that does not cost share ratio. Torrents are retired per tracker, their files go with them, and an age-based sweep deletes leftover media files without touching anything a torrent still seeds from.

### Added

- **`torrent_in_use`** filter ([#689](https://github.com/brunoga/pipeliner/pull/689)): rejects files a download client's torrent still uses (anything below its download directory joined with its name). When the client can't be asked, every file is rejected. It is the guard in front of an age-based cleanup: deleting a file a torrent seeds from stops the seeding, and on a ratio-strict tracker that costs the account.
- **`delete`** sink ([#689](https://github.com/brunoga/pipeliner/pull/689)): deletes the file at `file_location`, and the folders that leaves empty.
  - It deletes only below the configured `roots`, and never a root itself, even an emptied one.
  - Paths outside the roots, `..` escapes and directories fail the entry.
  - Symlinks are removed, never followed. A dry run deletes nothing.
- **`configs/torrent-retention.star`** ([#688](https://github.com/brunoga/pipeliner/pull/688), [#689](https://github.com/brunoga/pipeliner/pull/689)): two nightly pipelines.
  - `torrent-retention` removes torrents with their data, under a per-tracker rule: a ratio-strict private tracker seeds to 2.0, everything else for 7 days or to 2.0 after a day.
  - `media-cleanup` deletes media files older than 7 days that no torrent uses.
  - Both email what they removed, with each torrent's share ratio, upload/download totals, seeding time, tracker, and the reason it was removed.

### Changed

- **`configs/tvshows-ondemand.star`**: `tvshows-unpack` no longer removes a torrent once it has extracted it ([#689](https://github.com/brunoga/pipeliner/pull/689)). Removing it straight away stopped it seeding. Each torrent is now extracted once and retired later by retention. The config also gains `accept_all` and `metainfo_magnet` ([#687](https://github.com/brunoga/pipeliner/pull/687)): without them nothing was accepted, and magnet packs had no file list.

**Why 1.75.0**: two new plugins.

## [1.74.0] - 2026-11-13

Whole shows and seasons on demand. You push a show name (or a season), and pipeliner downloads what Plex is missing, as season packs where most of a season is missing. Packs shipped as plain video go straight to the library. Packs shipped in archives are extracted from a staging area once the download finishes.

### Added

- **Season packs** ([#680](https://github.com/brunoga/pipeliner/pull/680)).
  - `metainfo_file` reads `Show.S01`, `Show Season 2`, `Show S01-S03` and `Show The Complete Series` as packs. It sets `series_pack`, `series_pack_id` (`S01`, `S01-S03`, `COMPLETE`), `series_season` and `series_season_end`, and no episode id, so every episode pipeline keeps refusing packs. Before, a pack had no series reading and was classified as a film called "Agatha All Along S01".
  - `discover`'s `match_titles` matches a pack query only to a pack of the same show and exactly those seasons.
  - `dedup` keeps one copy per show and pack.
  - `library` never reports a pack as held. Before, a pack fell through to the film lookup, where a film with the same name refused it.
  - `metainfo_tvdb` enriches a pack by its show.
- **`series_gaps` scans only the seasons a request names** ([#681](https://github.com/brunoga/pipeliner/pull/681)). Seasons can be named with `series_season`/`series_season_end`, or with a title such as `Breaking Bad S02` or `The Wire S01-S03`. A named season overrides the `from_first_owned` floor, and two requests for different seasons of one show are both scanned. Before, `Breaking Bad S02` was searched on TheTVDB as a show of that name.
- **`torrent_archive`** ([#682](https://github.com/brunoga/pipeliner/pull/682)): `true` when a torrent's video is packed in RAR/ZIP/7z archives and it holds no video file other than a sample. `condition` cannot test a list, so a pipeline had no way to route archived releases.
- **`decompress` extracts RAR and ZIP in-process, and unpacks torrents from a staging area** ([#683](https://github.com/brunoga/pipeliner/pull/683)).
  - RAR 1.5–5 and multi-volume sets in both naming styles are read with `nwaples/rardecode`.
  - An entry from `torrent_session` is read at its download directory, and every archive set in it is extracted, skipping samples.
  - `mirror_from` maps a staging tree onto the library.
  - Nothing is ever overwritten. Files are written as `.partial` and renamed when complete, and an archive path that tries to escape the destination fails the extraction.
  - Extracted folders and files take the destination root's owner, group and permissions.
  - The Docker image gains `7zip` for 7z archives.
- **`configs/tvshows-ondemand.star`** ([#684](https://github.com/brunoga/pipeliner/pull/684)): the `tvshows-ondemand` and `tvshows-unpack` pipelines described above.

### Fixed

- **`decompress` could not start in the Docker image** ([#683](https://github.com/brunoga/pipeliner/pull/683)). It required `unrar`, `7z` or `unar` on PATH, and the image had none. Alpine's `7zip` cannot read RAR, and Alpine packages neither `unrar` nor `unar`.
- **`decompress` overwrote existing files** ([#683](https://github.com/brunoga/pipeliner/pull/683)). The system tools ran with `-y` / `-force-overwrite`; they now skip existing files. `delete_archive` now also removes `.partN.rar` and `.7z.NNN` volumes.

**Why 1.74.0**: new features (season packs, on-demand shows, in-process extraction), no breaking changes.

## [1.73.1] - 2026-11-11

### Fixed

- **The background probe worker has the transport stream reader, and survives a panic** ([#678](https://github.com/brunoga/pipeliner/pull/678)). 1.73.0 gave the probe its new `.m2ts` reader, but the background worker rebuilds each job's probe field by field and left the reader out. The first queued `.m2ts` called a nil function and panicked the daemon. The job was still queued, so the daemon panicked again after every restart until it was rolled back. The worker now has the reader. A panic in one job is logged with its stack and counted as a failed attempt, so the daemon stays up.

**Why 1.73.1**: 1.73.0 must not be run; this is its fix.

## [1.73.0] - 2026-11-11

### Added

- **`probe` reads bare transport streams** ([#675](https://github.com/brunoga/pipeliner/pull/675)). A main file ending in `.m2ts`, `.mts` or `.ts` is now read by bdtools v0.19.0's transport stream reader, which takes the program table from the file's first piece. A stream of type 0x20, the MVC dependent view, gives `probe_3d_layout == "mvc"`; a plain AVC, HEVC or VC-1 stream gives `2d`. The result reports `probe_kind == "m2ts"`, codecs and languages, but no duration or picture size. These files used to go to the disc image reader, which can only fail on them, so "San Andreas … MVC Remux", shipped as one `.m2ts`, timed out its probe on 3d-mvc every night. A BDMV-folder torrent is now read by its main clip as well.

**Why 1.73.0**: a new container the probe can read.

## [1.72.3] - 2026-11-11

### Fixed

- **HTTP tracker scrapes stay under 2 KB** ([#673](https://github.com/brunoga/pipeliner/pull/673)). A scrape carried up to 70 info hashes, a 4.4 KB URL, and 3dtorrents' tracker resets the connection on any URL over 4107 bytes. On 3d-mvc the first chunk failed every night, so 72 of 88 torrents came back with an unknown seed count instead of 0, and `torrent_alive` let dead swarms through to the probe, which spent 3 minutes on each. An HTTP request now also stops at a 2 KB URL, about 30 hashes.

**Why 1.72.3**: a scrape fix.

## [1.72.2] - 2026-11-08

### Fixed

- **HDR and HDR10 rank the same** ([#671](https://github.com/brunoga/pipeliner/pull/671)). The quality ladder put `HDR` below `HDR10`, though HDR10 is the base layer of every HDR release and the two words describe the same picture. `movies` therefore downloaded "The Odyssey 2026 2160p UHD Blu-ray Remux HEVC HDR10 DTS-HD MA 5 1-SPHD" as an upgrade over the CiNEPHiLES remux named "HDR", and the two were the same file. Dolby Vision still ranks above both, and a `hdr10` spec now accepts a release named "HDR".

**Why 1.72.2**: a ranking fix.

## [1.72.1] - 2026-11-04

### Fixed

- **`quality` names the failing dimension in its rejection reason** ([#668](https://github.com/brunoga/pipeliner/pull/668)). "1080p H.265 does not match spec "720p-1080p hdtv+"" was the whole message for "American Dad S04E16 1080p HEVC x265-MeGusta", and it reads as a match. What failed was the source, which the release never states and which therefore does not appear in the quality string. The reason now lists each failed dimension with what was detected and what the spec needs: "source not stated, needs HDTV+ (a trailing ? accepts an unstated one)".

**Why 1.72.1**: a message fix.

## [1.72.0] - 2026-11-04

### Added

- **`series` tracks each show's TheTVDB id and refuses other shows' releases** ([#666](https://github.com/brunoga/pipeliner/pull/666)). A series record now stores the id the show was known by when the episode was downloaded: the list's id, or one an earlier record held. That id is set as `tvdb_id` on releases that carry none, so `metainfo_tvdb` resolves the show by id even with a static list. A release whose indexer published a different `jackett_tvdb_id` is rejected as a same-named show ("series: release is TheTVDB 71477, not brothers (448114)"). An id `metainfo_tvdb` found by name search is never recorded, since a wrong one would then refuse the right show's releases.

### Fixed

- **`series` stamps the matched list show's TheTVDB id** ([#665](https://github.com/brunoga/pipeliner/pull/665)). "Brothers S01E08 … TURG" names no year, so `metainfo_tvdb` searched TheTVDB for "Brothers" and took the 1984 sitcom. The episode was filed under that show's folder and poster, and `dedup`, which separates shows by id, downloaded it next to the correct copy. The id from the favourites list is now on the entry before `metainfo_tvdb` runs.

**Why 1.72.0**: the id check is new filter behaviour; the stamp is the bug fix it builds on.

## [1.71.2] - 2026-11-02

### Fixed

- **`library` grades full-frame 3D files per eye** ([#663](https://github.com/brunoga/pipeliner/pull/663)). A full side-by-side 1080p file is a 3840x1080 frame, and Plex grades resolution by width, so it reported such files as "4k". The 3D library therefore read as 2160p, and every 1080p 3D release of a film it held was refused ("already in library at 2160p"). Plex listings now also read the frame's width and height. A frame 3:1 or wider, or narrower than 1.25:1, holds two views and is graded by one of them; every other Plex item keeps Plex's own resolution. Jellyfin, which grades by height, had the same problem with full over-under (1920x2160). It now also reads the width and takes the larger of the two classes, so a scope 1080p film (1920x800) is 1080p rather than 720p.

**Why 1.71.2**: a bug fix.

## [1.71.1] - 2026-10-27

### Fixed

- **`metainfo_bluray` matches numbered release names in the 3D catalog** ([#661](https://github.com/brunoga/pipeliner/pull/661)). The first live dry run with the catalog refused "Star Wars VII The Force Awakens … MVC" as having no 3D Blu-ray: without TMDb's title upstream, the release name keeps its numeral, which the catalog's "Star Wars: Episode VII - The Force Awakens" never matched. A miss is now retried with the numeral removed, as `metainfo_3d` does.

**Why 1.71.1**: a matching fix.

## [1.71.0] - 2026-10-26

### Added

- **`metainfo_bluray` `details` and `offline` options** ([#659](https://github.com/brunoga/pipeliner/pull/659)). `details=True` fetches the release page (codec, audio, ratings) even when the embedded catalog has answered. `offline=True` never contacts Blu-ray.com: films the catalog covers are answered from it, and newer ones are left unset.

### Changed

- **`metainfo_bluray` answers from the embedded 3D catalog first** ([#659](https://github.com/brunoga/pipeliner/pull/659)). 1.70.0 looked at the catalog only after searching Blu-ray.com and fetching the release page, so every new title still cost two requests. Now, for a film from a year the catalog covers completely (before 2026), the catalog answers with no request at all. A listed film gets `bluray_3d_release=true` and the release's catalog fields. An unlisted one gets an explicit `bluray_3d_release=false`, so a `bluray_3d_release == false` gate refuses only films known to have no 3D Blu-ray.

### Fixed

- **Eight films with 3D Blu-rays were missing from catalog lookups** ([#659](https://github.com/brunoga/pipeliner/pull/659)): Eternals, Shang-Chi, Doctor Strange in the Multiverse of Madness, Deadpool & Wolverine, Ralph Breaks the Internet, The Rise of Skywalker, The Fantastic 4: First Steps and Thunderbolts*. Catalog titles kept their "4K +" and "w/ …" suffixes and "Episode IX -" prefixes. They are now stripped, and titles are keyed the way `metainfo_3d` keys them: punctuation and a leading "The" ignored, number words read as digits.

**Why 1.71.0**: new options, and a lookup that no longer goes to the network for most films.

## [1.70.0] - 2026-10-26

### Added

- **A worldwide 3D Blu-ray catalog built into the Blu-ray.com plugins** ([#655](https://github.com/brunoga/pipeliner/pull/655)). `metainfo_bluray` and `bluray_releases` now carry an embedded snapshot of every 3D Blu-ray release Blu-ray.com lists worldwide: 14,163 releases of about 3,000 films, cut down to ID, title, edition, country, studio, year and date. `bluray_3d_release` is answered from the snapshot first. For films released before 2026 it is treated as complete, so a miss means no 3D Blu-ray exists and no request is made. Newer films and films with no known year still fall back to a live search. `bluray_releases` gains `embedded_3d=True`, which emits the snapshot as entries without touching the network.
- **More Blu-ray.com detail on each entry** ([#655](https://github.com/brunoga/pipeliner/pull/655)). `metainfo_bluray` parses more of the release and film pages and sets:
  - `bluray_parent_id`
  - `bluray_rated`
  - `bluray_hdr`
  - `bluray_audio` and `bluray_subtitles`
  - `bluray_playback` (region)
  - `bluray_cover_url`
  - `bluray_rating`, `bluray_review_rating` and `bluray_user_rating`
  - `bluray_native_3d` and `bluray_converted_3d`, from the film page's 3D notes

  When a release has no 3D sibling in the index, the film's full edition list is checked too.

### Changed

- **The Blu-ray.com client sends a full browser request profile** ([#655](https://github.com/brunoga/pipeliner/pull/655)): Chrome client hints and fetch-metadata headers, a session cookie jar with an optional homepage warm-up, and jittered rate limiting. `country` accepts every Blu-ray.com locale, plus `all` for worldwide results.

**Why 1.70.0**: new data and fields in two plugins; existing configs keep working unchanged.

## [1.69.2] - 2026-10-25

### Fixed

- **`metainfo_3d` no longer refuses *Thunderbolts\** and *The Fantastic 4: First Steps*** ([#653](https://github.com/brunoga/pipeliner/pull/653)). Checking the 3D library and the MVC inbox against the list turned up two studio 3D films read as fan conversions. The asterisk in the listed "Thunderbolts*" stayed in the match key, and "4" never matched the listed "Four". Punctuation is now ignored throughout, and number words read as digits.

**Why 1.69.2**: a matching fix.

## [1.69.1] - 2026-10-24

### Fixed

- **`metainfo_3d` matches more of the ways a release names a studio 3D film** ([#650](https://github.com/brunoga/pipeliner/pull/650)). The first live run refused four films that their studio did release in 3D, only because the name did not match the list: "Star Wars VII The Force Awakens" (a bare numeral), "Darkest Hour" (listed as "The Darkest Hour"), "Battle for Terra 2007" (a festival year, two before the 3D release) and "Warcraft The Beginning" (the international title of "Warcraft"). Numerals and a leading "The" are now ignored, the year window is two years, and a title that only starts with a listed one matches at the same year, so a sequel is never vouched for by the first film.

**Why 1.69.1**: a matching fix.

## [1.69.0] - 2026-10-24

### Added

- **`metainfo_3d`: was this film released in 3D by its studio?** ([#648](https://github.com/brunoga/pipeliner/pull/648)). A Blu-ray 3D image proves nothing about where its depth came from: fans author MVC discs of 2D films, and the probe reads them as genuine MVC because they are, so "Fight Club (1999) BD50 MVC" reached the 3D inbox. The new processor checks the film against Wikipedia's lists of 3D films, which cover everything shown in 3D in cinemas, shot in 3D or converted by the studio, and sets `movie_3d_official` and `movie_3d_native`. Matching uses TMDb's titles when present and the release name otherwise, at the 3D release year or, for a re-release, the original year, so *Titanic* matches at 1997 and *Mulan* at 2020 but not 1998. The list is fetched weekly and merged into the stored copy, never replaced, and when it has never been read the field stays unset so a gate refuses. The 3D sample configs gate on it before any network step, and `3d-mvc-harvest.star` also refuses MVC from a WEB source, which no service streams.

**Why 1.69.0**: a new plugin.

## [1.68.1] - 2026-10-23

### Changed

- **Stored run traces mask credentials too** ([#646](https://github.com/brunoga/pipeliner/pull/646)). 1.68.0 masked the logs and the failure log, but the run inspector's traces still stored each entry's URL and failure reasons verbatim, Jackett API key included. Traces are now stored with the same masking.

**Why 1.68.1**: completes 1.68.0's masking; nothing to configure.

## [1.68.0] - 2026-10-22

### Added

- **Credentials in URLs are masked in the logs** ([#644](https://github.com/brunoga/pipeliner/pull/644)). Indexer and tracker URLs carry their secret in the URL, and HTTP errors quote the whole URL, so a failed Jackett download wrote the Jackett API key into `pipeliner.log` and the Live Log. Query parameters such as `apikey`, `jackett_apikey`, `passkey`, `authkey` and `torrent_pass`, passkeys in announce paths, and `user:password@` pairs are now replaced with `REDACTED`; the host and path are kept. The failure log masks the same values before storing a record. Lines written earlier are not rewritten.

**Why 1.68.0**: a new safeguard in the logging path; nothing to configure.

## [1.67.3] - 2026-10-22

### Fixed

- **`discover` ignores punctuation when matching a movie query** ([#642](https://github.com/brunoga/pipeliner/pull/642)). `match_titles` kept punctuation, so "Star Wars: Episode VII The Force Awakens" missed every release spelled without the colon and an on-demand request reached only one spelling. Titles now compare the way the title lists do: punctuation and case are ignored, words are not.

**Why 1.67.3**: a matching fix.

## [1.67.2] - 2026-10-22

### Fixed

- **AI-enhanced and RIFE-interpolated 2D releases count as upscales** ([#640](https://github.com/brunoga/pipeliner/pull/640)). "Star Wars Episode I … 2160p Ai Enhanced BluRay 60FPS" and "… Attack of the Clones … A.I.RIFE 2160p 60fps BluRay REMUX DV" parsed as a native 2160p BluRay and a Dolby Vision remux and outranked every real copy. They now get 1.67.1's rule: one resolution step down, below a native release of that resolution. A bare `60fps` is left alone.

**Why 1.67.2**: a ranking fix.

## [1.67.1] - 2026-10-21

### Fixed

- **A 2D upscale ranks by what it was scaled from** ([#638](https://github.com/brunoga/pipeliner/pull/638)). "Bruce Almighty 2003-2160p UPSCALE UHD Blu-ray DTS 5 1 AV1" parsed as a native 2160p Blu-ray and outranked every real 1080p release, DTS-HD MA ones included, for a film only ever released in HD. A 2D name saying `UPSCALE`, `Upscaled`, `AI-Upscaled` or `Upscaling` is now read one resolution step down and marked `Upscaled`, which ranks straight after resolution, so a native release of that resolution wins. A `2160p` spec no longer matches an upscale. 3D names are unchanged: there the same words mean a conversion.

**Why 1.67.1**: a ranking fix.

## [1.67.0] - 2026-10-19

The janitor can now fail a download that is moving but will never finish.

### Added

- **`max_eta` on `torrent_failed`** ([#635](https://github.com/brunoga/pipeliner/pull/635)). A swarm serving a few KB/s keeps the last-activity time fresh, so `stall_timeout` never fails it while the download would take months. Each run now samples every downloading torrent's all-time downloaded counter in a new `torrent_failed_rates` bucket. A torrent is failed only once it has been watched downloading for a whole `slow_window` (default `24h`) and even the best of its lifetime, last-window and current rates leaves more than `max_eta` to go. One slow reading never fails a torrent that has been fast, and a speed-up keeps it. A pause, a re-add or leaving the session restarts the watch. Off unless set.

**Why 1.67.0**: a new option; nothing changes until it is set.

## [1.66.3] - 2026-10-18

### Fixed

- **`FBSB` reads as full side-by-side** ([#633](https://github.com/brunoga/pipeliner/pull/633)). It is a misspelling of `FSBS` that indexers carry: "Back to the Future Part II 1989 3D FBSB ATMOS mkv" read as 3D with an unstated layout, which fails a `spec="3dfull"` pipeline it should pass.

**Why 1.66.3**: a parser fix only.

## [1.66.2] - 2026-10-18

A fix to the background probe worker, which stalled on its first torrent with small pieces.

### Fixed

- **A probe could spin forever on a torrent with small pieces, stalling the background worker** ([#631](https://github.com/brunoga/pipeliner/pull/631)). A failed read reported only where it started, and the retry loop fetched only the piece holding that byte. A Vision Pro `.mov` cut into 256 KiB pieces asks for 2 MiB from byte 28, so the loop fetched piece 0, which was already present, and asked again: about 700,000 times in two minutes, on two cores, past its timeout. The loop now fetches every absent piece the failed read spans, ends with an error when none is absent, and checks its deadline after every round.
- **Probe samples were never removed** ([#631](https://github.com/brunoga/pipeliner/pull/631)). The torrent client names an incomplete file `<name>.part`, and the cleanup only removed `<name>`, so a daemon kept one sparse, image-sized file per release probed until it restarted.

### Changed

- **`max_pieces` is counted in 16 MiB pieces** ([#631](https://github.com/brunoga/pipeliner/pull/631)), the size it was measured on. A torrent cut into smaller pieces may fetch the same number of bytes; otherwise the default 6 would refuse a 2 MiB MP4 header on 256 KiB pieces.
- The `3d-mvc-harvest.star` sample now probes in the background, as a live install does ([#630](https://github.com/brunoga/pipeliner/pull/630)).

**Why 1.66.2**: fixes only; the `max_pieces` change admits reads it used to refuse on small-piece torrents and changes nothing for 16 MiB pieces and up.

## [1.66.1] - 2026-10-18

A fix to the background probe worker added in 1.66.0, found in its first 20 minutes on a live install.

### Fixed

- **The background worker lost a retry after every successful probe** ([#628](https://github.com/brunoga/pipeliner/pull/628)). Each job closed the shared torrent client when it finished, and the next job, often started straight after, could not bind the port the old client's UDP socket had not released yet: `bind: address already in use`. The worker now keeps one client per port open for as long as it runs.

### Changed

- `golang.org/x/crypto` 0.57.0 → 0.58.0 ([#626](https://github.com/brunoga/pipeliner/pull/626)).

**Why 1.66.1**: a fix and a dependency bump; no behaviour changes otherwise.

## [1.66.0] - 2026-10-18

`probe` moves out of the pipeline run. A swarm needs patience a run cannot afford: live MVC discs took 2m25s-2m58s to serve two pieces, and a seeder that can only dial in finds the probe at its next announce, often 30-60 minutes away. Also: Vision Pro release names that state no year now get one from TMDb, and a format the probe proves raises the release's quality.

### Added

- **`probe(background=True)` and the background probe worker** ([#625](https://github.com/brunoga/pipeliner/pull/625)). A background node replays known verdicts and queues every other release in a new `probe_queue` bucket instead of probing it in the run, so a run never waits on a swarm. The daemon's worker probes the queue one release at a time, at least 30 seconds apart, each film's best-ranked release before any film's second. A release nobody served is retried after `retry_after` (default `3h`, the n-th retry waits n times that) and its failure is recorded only once `retries` (default `2`) are spent. A job no run has re-queued in two weeks is dropped. The queue is in the database, so it survives restarts and a CLI run can add to it; only the daemon works it. `background` refuses `cache_only` and `require`.
- **`trigger=True` and the `probe` trigger kind** ([#625](https://github.com/brunoga/pipeliner/pull/625)). When the worker reads a release a pipeline queued, the pipeline runs again, at most once an hour. The run is a `probe` fire, which `run_on="schedule"` sources also run on, as they do for `startup`.
- **`only_missing_year` on `metainfo_tmdb`** ([#623](https://github.com/brunoga/pipeliner/pull/623)). Looks up only entries with no year, and takes a year only when exactly one film has the exact title, or exactly one such film has at least 20 votes. The 3D remakes make "newest wins" wrong: The Mask (1961/1994), House of Wax (1953/2005) and The Man Who Wasn't There (1983/2001) are each two real 3D films. Of 31 year-less Vision Pro names on 3dtorrents, 14 get a year and 17 are left alone.

### Fixed

- **Vision Pro names kept their device words in the title** ([#623](https://github.com/brunoga/pipeliner/pull/623)). "Dial M for Murder AVP mov" parsed as the title "Dial M for Murder AVP Mov"; the title now ends at `MV HEVC`, `Apple Vision Pro`, `Spatial`, `AVP`, `mov`, `mp4` or `3 D`, only for a release already read as MV-HEVC, so "AVP Alien vs Predator" keeps its title.
- **A disc the probe proved MVC still ranked as an unknown format** ([#624](https://github.com/brunoga/pipeliner/pull/624)). A release named only "3D BluRay" parses as Unspecified, so a `dedup` after the probe kept a Vision Pro copy over the Blu-ray 3D it was made from. A probed MVC view now raises the quality to BD3D, and an MV-HEVC view to MV-HEVC. The quality is never lowered, and a name that says 2D-to-3D conversion keeps it.

**Why 1.66.0**: new options and a new trigger kind. Nothing changes for a config that does not use them, except that a probed MVC disc whose name stated no format now ranks as BD3D.

## [1.65.0] - 2026-10-16

MV-HEVC -- the Apple Vision Pro's multiview HEVC, "spatial video" -- as a 3D format: recognised in release names, ranked, and verified by `probe` from a two-piece sample. The point is new films that never had a Blu-ray 3D, whose only full-resolution 3D is a streaming source.

### Added

- **MV-HEVC in release names** ([#620](https://github.com/brunoga/pipeliner/pull/620)). A new 3D format, ranked between Full and BD3D: nearly every MV-HEVC release is a Blu-ray 3D converted for the Vision Pro, so ranking it level would let a transcode replace its own source -- and for a film with no Blu-ray 3D it wins anyway. Detected from real 3dtorrents names: `MV HEVC` / `MV-HEVC` / `MV.HEVC`, `Apple Vision Pro` and `Spatial Video` count alone; `AVP` and `Spatial` only beside `mov` or `mp4`, because a third of Vision Pro releases are named only for device and container ("Dial M for Murder AVP mov") while `AVP` alone is also Alien vs. Predator. Layout `mv-hevc`; spec tokens `mvhevc`, `mv-hevc`, `spatial`. Stored as 6, appended.
- **`probe` reads MP4 and QuickTime, and MV-HEVC in them** ([#621](https://github.com/brunoga/pipeliner/pull/621)), through `github.com/brunoga/bdtools` v0.13.0, the successor of `github.com/brunoga/mvc`. `probe_3d_layout == "mv-hevc"` is the same word the name parser uses, so a rule can compare claim and container; `probe_kind` gains `mp4`.

### Fixed

- **`probe` read folder releases as disc images** ([#621](https://github.com/brunoga/pipeliner/pull/621)). The reader was chosen by the torrent's name, which a folder does not end in an extension, so a film packaged with an `.nfo` and a sample always failed. The probe now reads the torrent's largest file, chooses the reader by its extension, and fetches the pieces at that file's ends.
- **An unknown probe layout was recorded as 2D** ([#621](https://github.com/brunoga/pipeliner/pull/621)). It now reads as `other`.
- **The quality tester could contradict the `quality` filter** ([#620](https://github.com/brunoga/pipeliner/pull/620)). `Spec.Explain` compared Source, Audio and 3D format by stored integer while `Matches` compares rank; all three have values appended out of order, and the two disagreed on 119 spec/value combinations.

**Why 1.65.0**: a new 3D format and new probe capability. Existing specs keep their meaning, except that a range reaching above `3dfull` (for example `3dfull+` or `3d-half+`) now also admits MV-HEVC, which ranks there; an exact `3dfull` does not.

## [1.64.1] - 2026-10-16

Fixes to the swarm report added in 1.64.0, found by using it: the 13 releases the live 3d-mvc probes had refused were re-probed with it, and two of its numbers were wrong.

### Fixed

- **A probe counted its own connections as peers** ([#618](https://github.com/brunoga/pipeliner/pull/618)). Every dead swarm on the 3D tracker reported "1 peers, 2 connected, 0 unchoked", and all of it was us: the tracker lists the client that is asking, the client dials its own published address, and the library's handshake callback runs before it notices the peer ID is its own and drops the connection -- once in each direction. Those handshakes are now `conns_to_self`, so a tracker that lists only us reads as the empty swarm it is, not as peers refusing to send.
- **The tracker result was read through a data race** ([#618](https://github.com/brunoga/pipeliner/pull/618)). 1.64.0 parsed it from the client's status dump, which reads the library's announcer timer without the lock its own goroutine writes under. The probe now announces for itself with the library's tracker client: no status text, no race, and the report now carries the tracker's **seeder and leecher counts**, which the client never exposed. A `stopped` announce is sent when the probe ends, so the tracker stops handing out our address.

**Why 1.64.1**: fixes only, both in `probe`'s diagnostics. A probe's verdict is unchanged.

## [1.64.0] - 2026-10-16

`probe` could not be reached by any peer, and could not say why a probe failed. Since the 1.63.5 deploy, 10 of 17 live probes ended "no peer served any of the sample", and each of those is cached as a dead swarm for a week -- on the strength of a 30-second test from a host nobody could connect to.

### Added

- **`listen_port` on `probe`** ([#616](https://github.com/brunoga/pipeliner/pull/616)). The client listened on a random port inside the container, which the host never forwards, so only peers we could dial ever connected. A seeder behind NAT can only take part by dialling us, and to the probe it looked exactly like an empty swarm. A fixed port can be published (TCP and UDP, host port equal to container port, because the client announces its own number). Every probe node on the same port shares one reference-counted client: a config has a node per lane, two clients cannot bind one port, and on a reload the new config's nodes are built while the old ones still hold it.
- **A failed probe logs what the swarm did** ([#616](https://github.com/brunoga/pipeliner/pull/616)): the tracker's last answer (`N peers`, its error, or `never`), peers known, dialling, connected, still active and unchoked, and useful bytes received. A refused announce, an empty swarm and peers that would not send used to read identically. The tracker is shown by host only, because a private tracker's announce URL carries the passkey; a URL quoted inside an HTTP error is cut back to its host too. Successful probes log the same at debug level.
- **`pipeliner probe -listen-port` and `-no-peer-timeout`**, and the swarm report in its output, including for a failed probe ([#616](https://github.com/brunoga/pipeliner/pull/616)).

### Fixed

- **`probe` was never shut down, so every config reload leaked a torrent client and its scratch directory** ([#616](https://github.com/brunoga/pipeliner/pull/616)). The method was declared `Shutdown(ctx, tc) error`, which is a different method from `plugin.ShutdownPlugin`'s `Shutdown()`, so the executor never called it. With a random port the leak was a socket and a directory per reload; with a fixed one it would have held the port against the next config's client. A compile-time assertion now pins the interface.

**Why 1.64.0**: a new plugin option and new CLI flags. Nothing changes for a config that does not set `listen_port`, apart from the extra log fields and the reload leak being gone.

## [1.63.5] - 2026-10-14

### Fixed

- **The sample email layout said a show was "Automatically added" when it had not been** ([#614](https://github.com/brunoga/pipeliner/pull/614)). In `configs/email-report-layout.star` the premiere card's fallback, shown when no Follow link could be signed, read "Automatically added". That fallback fires because the server has no public URL or no action secret, not because anything followed the show, so it claimed an action nobody took -- and on an install that can sign links it never appeared at all, so a show the config *did* auto-follow still got an "Add to favorites" button. The fallback now shows nothing, and the sample's comment says that the link's target pipeline is an unchecked string: a config that renames or merges the pipeline the link names keeps rendering the button, and a click is only picked up by whatever pipeline next reads that queue. A config that auto-follows some premieres has to repeat that rule in the template to say so, because the auto-follow branch works on its own copy of each entry and the notify branch never sees its decision.

**Why 1.63.5**: one sample-config fix. No code change, nothing that affects how a pipeline runs, and no existing config changes unless it was copied from the sample.

## [1.63.4] - 2026-10-13

A visual-editor save of the live config, with nothing edited, deleted 47 comment lines and changed the credentials of one search node. This release makes a visual save write back exactly what it read: every comment, every variable reference, every variable name and the same graph. Saving three times in a row produces three byte-identical files.

### Fixed

- **A node could pick up its neighbour's references, comment, label and position** ([#612](https://github.com/brunoga/pipeliner/pull/612)). Node IDs come from one global counter, so deleting a node renumbers every node after it while the variable names in the file keep their numbers. The editor looked a node up by its own ID before using the ID-to-variable mapping, and in a run of same-plugin nodes that ID is the name of the *previous* node's variable. On the live config, a BD100 search with its own literal `api_key` and `url` was saved with the BD66 search's `JACKETT_API_KEY` and `JACKETT_URL`: a different key and a different host.
- **Comments above function calls were deleted on every visual save** ([#612](https://github.com/brunoga/pipeliner/pull/612)). The server never sent them and the editor created call cards with an empty comment.
- **A comment separated from the next statement by a blank line was deleted on every visual save** ([#612](https://github.com/brunoga/pipeliner/pull/612)). That removed every section header. A blank line now ends a comment block without discarding it; it comes back as an empty `#` line and is stable from then on.
- **A visual save renamed every node after its ID** ([#612](https://github.com/brunoga/pipeliner/pull/612)). `mvc_gate_a = process("condition", ...)` came back as `condition_154 = ...`, so every comment that mentioned a node by name went stale. The loader now reads each node's variable from the module globals after execution, which is exact, and that replaces the old pairing of nodes to assignments by source order, which misnamed nodes whenever a call was unassigned. `route()` variables are kept too.
- **The definitions block gained a blank line between every pair of definitions on every save** ([#612](https://github.com/brunoga/pipeliner/pull/612)).

**Why 1.63.4**: fixes only, all in how the visual editor writes a config back. No configuration changes, and nothing that affects how a pipeline runs.

## [1.63.3] - 2026-10-13

### Fixed

- **Save & Reload gave no sign it was working, and could be fired twice** ([#610](https://github.com/brunoga/pipeliner/pull/610)). A save is most of a restart -- the server parses the config, validates every graph, builds every plugin, writes the file and resets the scheduler before it answers -- which is seconds on a config of any size. The toolbar cleared its status line and waited in silence, so a save looked exactly like a click that had not registered, and the button stayed live. `POST /api/config` has no version check, so the natural second click raced the first on the same file. The pressed button now reads **Saving…** or **Validating…**, both buttons are disabled for the duration, and a call made while one is in flight is dropped rather than queued. The two reasons Save can be disabled -- a failed config load, and a request in flight -- now compose: finishing a request no longer risks re-enabling a Save that a failed load blocked, which is the guard that stops an empty editor overwriting the real config. And because `fetch()` has no timeout of its own, a request that never gets an answer is abandoned after two minutes, so a hung server cannot leave the toolbar permanently disabled.

**Why 1.63.3**: one fix to the config toolbar, nothing else. No configuration, no server change, and nothing that affects how a pipeline runs.

## [1.63.2] - 2026-10-13

### Fixed

- **Tidy layout drew cards on top of each other** ([#607](https://github.com/brunoga/pipeliner/pull/607)). A sub-node -- a `list` title source, a `search` backend, a `route()` port -- was placed at a fixed offset from its parent with no check that the space was free. The slot a `list` wants is the row *above* its parent, which in any pipeline with more than one track is already somebody else's row: the reported case had a `tvdb_favorites` card drawn over a `premiere` node. The old `listPad` reserved room above the whole pipeline, which helps exactly when the list's parent is in the top row and never otherwise. Nodes are now packed with a lane reserved for whatever hangs off them, and each sub-node row is checked against real rectangles before it is placed -- a row of two is 418px against a 260px column, so it reaches into the neighbouring columns and no column-local lane can express it. A `list` row with no room above its parent goes below it rather than on top of something.

- **Tidy layout bent edges that had no reason to bend** ([#607](https://github.com/brunoga/pipeliner/pull/607)). The barycentre pass ran once and looked only upstream, so a fan-out in one track pushed an unrelated track's node down a row and every edge after it ran diagonally. Ordering now alternates forward and backward passes -- which is what carries a late clearance requirement back up its own track -- each followed by a transpose, and the least-bent candidate wins. Two things were needed to make that converge: the score counts **bent edges before travel**, because total travel alone rates one unavoidable 240px drop at a fan-out exactly as good as two separate 120px kinks and so never trades the second shape for the first; and a move shifts a **whole straight-connected run** at once, because shifting one node onto its neighbour's row just moves the kink one edge along the chain, leaving the count unchanged, so every single-node move scores a tie and is rejected. Branching is still exempt: one leg of a fan-out keeps the parent's row and the others cannot, and a merge is left free to bend.

- **Undo stayed greyed out after a tidy** ([#607](https://github.com/brunoga/pipeliner/pull/607)). Two definitions of `tidyActivePipeline` existed; the second won, and it was the one missing `updateUndoButton()` and the status note. The file is loaded as a plain script, where a duplicate declaration is legal and silent -- `node --check` reads it as ESM and had been failing on it for as long as it was there.

- **`pipeliner check` passed configs the daemon would refuse to load** ([#609](https://github.com/brunoga/pipeliner/pull/609)). `config.Validate` -- what `check` and the visual editor's validate button run -- calls each plugin's `Validate`, never its `Factory`. `condition` and `route` compiled their boolean expressions only in the factory, so a rule like `probe_unreachable ==== true` printed `config OK` and was caught only by the reload it had been checked for. Every other plugin that parses a mini-language already re-does it in `Validate` (`quality` parses its spec in both), so these two were outliers rather than the start of a pattern, which is what bounds the fix to them. Rule parsing is now one function per plugin called by *both* paths, so they cannot drift apart again, and the tests assert that directly: a table of configs goes through both and any disagreement fails. Found while using a deliberately broken expression as a negative control for something else -- the control was supposed to fail the check and did not, and its only visible symptom was an ordering warning about an unrelated `dedup`, because an uncompilable expression makes the ordering pass give up on reading the node's decision fields. **No live install was at risk**: the daemon's reload path calls `BuildTasks` and refused these configs already. What was broken was the CI gate.

**Why 1.63.2**: four fixes, no new configuration and no change to how a pipeline runs. Three are the one layout function; the fourth makes `pipeliner check` strict about something it should always have been strict about, and the configs it now refuses are exactly the ones a reload already refused. Tidy gains two guarantees it did not have -- nothing overlaps, and an edge runs straight wherever the graph allows one to -- but it is the same button doing the same job, so a pipeline laid out by hand is untouched until you press it.

## [1.63.1] - 2026-10-13

### Fixed

- **A dry run records a probe success but not a failure** ([#605](https://github.com/brunoga/pipeliner/pull/605)). A recorded failure makes a `cache_only` gate refuse that release for a whole `cache_ttl`, so 1.63.0 let a *diagnostic* run suppress a release on the next **real** run for a week -- the same trap `discover` avoids by not stamping titles as "just searched" during a dry run. A success is kept either way, because the two outcomes differ in whether they can go stale and that is what decides it: a container that was read is a fact about immutable bytes, so recording it from a dry run can never be wrong, and dropping it would mean re-pulling 20-25 MiB for an answer already in hand. Caught before it did any harm -- `cache_probe` was still empty on the live install.

**Why 1.63.1**: one guard, no config or data changes. A dry run now leaves less behind than it did in 1.63.0, never more.

## [1.63.0] - 2026-10-13

Two rules in this repo pull in opposite directions, and a dry run of the live MVC harvest found the place they met. A probe costs 20-25 MiB and up to its full timeout, so it belongs below `limit`, where it runs on the few releases about to be downloaded -- measured per lane, moving it above `dedup` is 130 probes a night in one lane and 62 in the other, and ~190 private-tracker swarm joins, to fetch 3 discs. But a node that can refuse a release belongs above `dedup`, or the alternatives are already gone when the refusal lands. The ambiguous lane was losing that argument in the most expensive way available: the biggest release in the lane won `limit n=1` every night, burned the full two minutes without a peer serving its sample, was refused, and was forgotten -- so it was the biggest release again the next night. That lane delivered nothing for as long as it stayed the biggest, and would not have recovered on its own.

### Added

- **`probe` remembers what it learned** ([#603](https://github.com/brunoga/pipeliner/pull/603)). Every verdict is recorded in `cache_probe`, keyed by **lowercase info-hash** -- the content, not the release, so two indexers posting the same torrent share one verdict and so do two pipelines. The two outcomes get different lifetimes because they are different kinds of fact: a container that was read is a property of the bytes, and the info-hash pins the bytes, so that answer can never change and is kept for good; a probe that failed is a property of the swarm at a moment, so it expires after the new `cache_ttl` (default `168h`, which has to exceed the pipeline's own interval or the cache never helps).

  **`cache_only=True`** replays stored verdicts and never touches the network, which is what lets both ordering rules hold at once: the cheap replay above `dedup`, the measurement that costs megabytes below `limit`. A release nobody has probed comes out of a `cache_only` node with **no** `probe_*` fields at all, and an absent field compares false, so a gate refuses what is known bad and passes what is merely unknown. The refused release is refused again next run while its alternatives are still on the table, so the collapse picks the *next* one and the backlog drains.

  The whole result is stored and replayed through the same function a live probe uses, so a replayed entry and a freshly probed one cannot drift. That also keeps the two fields derived from the **entry** rather than the container correct for a release whose name differs from the one probed: `probe_upscale` compares the frame against the resolution the *name* claims, and `probe_bitrate_mbps` divides the *torrent's* size by the container's duration. Both are recomputed on replay, so one container cross-posted under an honest `1080p` name and a lying `2160p` one gets the right answer each time.

- **The ordering check knows a refusal a later run repeats before the collapse is not lost** ([#603](https://github.com/brunoga/pipeliner/pull/603)). The warning asserts the item is lost "for this run and every run after it", and the second half rests on a premise -- the same wave comes back and collapses to the same winner -- that a durably recorded refusal breaks. The pattern above now validates clean instead of warning forever, which matters because a warning nobody can act on is a warning people learn to skip.

  The test is evidence, not intent. Every field the lower refusal reads must be produced above the collapse by a plugin declaring `ReplaysPerReleaseVerdict`, and those nodes must sit on **every** path from a source into the collapse -- a gate on one branch of a merge leaves the other branch's releases exactly as lost as before. It deliberately does not check that the two rules agree, because nothing static could: they are different rules by design, one judging a fresh verdict and one replaying an old one. And a refusal whose decision is not written out in the config at all -- `content` deciding from a file list, `torrent_alive` from a scrape -- is never excused, since there is nothing a node above the collapse could have replayed.

### Fixed

- **A config-gated refusal is judged on the node's config** ([#602](https://github.com/brunoga/pipeliner/pull/602)). `probe` only rejects with `require=true`; without it, a release whose container could not be read keeps `probe_ok` false and is passed on. The descriptor declared `RefusalPerRelease` unconditionally, so the ordering check warned about probe nodes that cannot refuse anything -- on the live MVC config, **two of its four warnings named a rejection the configured node could never reach**, sitting next to two that were real. `Descriptor` gains an optional `RefusalFor` hook that narrows `Refusal` for one configured node; `Refusal` stays the documented ceiling, which is what a reader of the registry wants to see, and the check now asks `RefusalIn(cfg)`. `probe` is the only plugin needing it today -- the only one whose entire ability to refuse is an off-by-default boolean.

**Why 1.63.0**: two new `probe` config keys and a new bucket, no behaviour change for an unchanged config. An existing `probe` node starts recording verdicts and replaying them, which is a cost saving rather than a different answer: the replay is the same function on the same stored result. The one visible change is that `cache_probe` grows -- one small JSON record per torrent probed -- and that a `probe` without `require=true` no longer draws an ordering warning, because it never could refuse anything. Getting the benefit needs a config change: add a `probe cache_only=True` node and a `condition` above `dedup`. `configs/3d-mvc-harvest.star` is restructured to the shape and shows it.

## [1.62.1] - 2026-10-12

### Fixed

- **A sub-plugin dict no longer round-trips a duplicate `name`** ([#600](https://github.com/brunoga/pipeliner/pull/600)). Dragging nodes to tidy a pipeline and saving failed with `duplicate key: "name"`, and the failure is the **whole save**: a user who only moved nodes could not store the new positions at all. `search=[{…}]` and `list=[{…}]` carry their plugin in a `"name"` key which the editor models as `node.plugin` and never as config — the server strips it and so does the function-body parser, but the reference overlay did not. `configRefs` renders a dict literal key by key, so `search=[{"name": "jackett", "api_key": JACKETT_API_KEY}]` handed `"name"` back into the node's config and the serializer then wrote it twice, once from the plugin and once from the config. It triggers only for a dict containing at least one **variable reference**, which is why it looks rare and is not: every such dict in a real config passes an API key by name. `overlaySubConfig` now deletes `name` from the merged result, keeping the rest of the overlay so a reference still beats the resolved value and a save cannot inline a secret; `viaNodeToStar` also skips a config `name`, because the cost of a duplicate key is not a bad node but a lost save.

**Why 1.62.1**: one editor fix, no config or data changes. A dict written as `{"name": SOME_VAR}` now saves as the resolved plugin name, which is deliberate — `name` must resolve to a registered plugin, so de-referencing it beats failing the save.

## [1.62.0] - 2026-10-12

Pipelines keep state under their own name, and nothing moved it. Renaming one handed it an empty bucket -- which reads as "nothing has ever been downloaded" -- while the old name's records stayed on disk, reachable only from the database tab. On one live install that is 3140 records across 17 buckets, 1139 of them belonging to a single pipeline.

### Added

- **`pipeliner pipelines`: rename, adopt or forget a pipeline's own state** ([#598](https://github.com/brunoga/pipeliner/pull/598)). Four bucket families are namespaced by pipeline name: `seen:<name>` (a `seen` node with `local=True`), `movies:<name>` (`movies` with `local=True`), `discover:<name>` and `series_gaps:<name>`. `rename` carries them to a new name, `adopt` merges one pipeline's into another's -- which is what folding two pipelines into one needs -- and `forget` deletes the state of a pipeline that is gone. The same operations are on the API (`GET`/`POST`/`DELETE /api/pipelines/state…`), because the store takes an exclusive lock at open time and a CLI-only answer would mean stopping the daemon for every rename, while a rename is normally made in the visual editor with the daemon running.

  **Nothing happens automatically, and that is the design.** A config that lost `movies-3d-discover` and gained `movies-3d-all` is indistinguishable from one that deleted the first and created the second, so guessing would sometimes merge state meant to stay apart -- `movies local=True` exists precisely because the 3D harvest pipelines must *not* share a tracker. Instead a config save that orphans state returns a warning naming the records, which is the moment the rename happened and the person who did it is still looking, and the daemon logs one at startup. Orphaned state is **kept**, never deleted on a guess.

  Each bucket merges by what its records actually are, and reading the live records changed two of the four answers. `seen` is a union: keys are content fingerprints, so a key on both sides is the same release seen twice and only absence matters. `movies` keeps the better copy, because the record answers "what do I have" and keeping the worse one invites a downgrade or a re-grab of a film already owned. `discover` keeps the newer search, both being equally valid caches. And `series_gaps` is **not a set of records at all** -- one scan cursor plus a pending map -- so two of them have no union; a merged cursor would be a scan position neither pipeline was ever at, and the operation refuses until `--prefer source|dest` picks one. A generic "union the buckets" would have produced nonsense there without saying so.

  A move is planned in full before anything is written. It touches several buckets with no transaction to wrap them in, so a refusal at the third would otherwise leave the first two moved -- a half-renamed pipeline, worse than either outcome.

**Why 1.62.0**: new commands and endpoints, no behaviour change for an unchanged config. The new warning only fires where state is already orphaned, nothing moves or is deleted unless asked, and nothing persisted changes shape.

## [1.61.1] - 2026-10-12

### Fixed

- **`library` no longer indexes when there is nothing to look up** ([#596](https://github.com/brunoga/pipeliner/pull/596)). Found by measuring the first `run_on` push: the pushed film matched nothing, every node below `discover` received zero entries, and `library` still listed a 7850-item Plex library — **21.8 of the run's 24.1 seconds spent building an index to check nothing against**. The indexing call sat at the top of `Process` unconditionally, and nothing else there is per-run, so returning first is the whole fix; the index is cached with a `ttl`, so the next run that does have entries builds it then. This matters more now than it did: with `run_on` keeping a push to the pushed item, reaching this node empty is the common case rather than a rare one.

  The fix is **in the plugin rather than the executor**, which could have skipped `Process` for every node reached with no entries and fixed this everywhere at once. That would have been a correctness bug: `movies.Process` ends by emitting its settled releases, and a settle window exists precisely to hand a release over on a *later* run, so a central skip would strand held releases on any run whose feed came back empty. Whether a plugin has work that does not depend on its entries is something only the plugin knows. `library` is the only processor that does expensive setup before its entry loop.

**Why 1.61.1**: a cost fix with no behaviour change — the same entries are rejected or passed, and an unreachable server still keeps its previous index.

## [1.61.0] - 2026-10-12

A push that named one pipeline ran everything in it. Measured on `movies-3d-discover`, a request for a single film also pulled the whole Trakt watchlist and ran a search per title: `trakt_list out=988`, `discover out=883`, 2m09s in that one node and 2m44s for the run. The cost was the smaller half of it — downstream sits a `limit(n=4)`, so **the pushed film was competing with 44 unrelated candidates for four slots** and could lose to things nobody asked for.

### Added

- **A source can decline a trigger with `run_on`** ([#594](https://github.com/brunoga/pipeliner/pull/594)). A run now knows why it is happening, and a source node can say which reasons it serves:

  ```python
  feed = input("trakt_list", ..., run_on=["schedule", "manual"])
  hook = input("webhook", queue="3d-movies")        # no run_on: every trigger
  ```

  The information existed and was discarded: `POST /api/ingest?pipeline=X` knew the queue, the daemon knew whether a fire was a cron tick or a button press, and all of it was flattened to a task name before the executor saw it. The daemon's `explicit` flag — which already distinguished user intent, but only to decide trigger coalescing — now folds into a trigger value that travels to the plugin, so `TaskContext.Trigger` tells a plugin the same thing the config can filter on. The tokens are `schedule`, `manual`, `webhook`, `webhook:<queue>` for a pipeline with more than one webhook, `startup`, and `any`. **Omitting it means every trigger, so nothing changes until a config asks.** A declined source contributes no entries and the rest of the graph runs normally on what the others produced; the log says `node skipped: trigger not in run_on`, and a skipped node is recorded as such rather than as a node that ran and found nothing.

  Three decisions are worth stating because they are the ones that could have gone wrong. **`schedule` admits the startup fire** — a pipeline set to run at boot is running its schedule early, and the first cut of this warned about `startup` on an obviously sensible config, which was the semantics being wrong rather than the warning being noisy. **`run_on` on a processor is a config error**, not a quiet no-op: a gate that stopped applying depending on why the run happened would be a worse trap than the one this fixes. And the key **stays in the node's config** rather than being lifted into a graph field, because lifting it would have made a visual-editor save silently drop it — the same failure class as the centralized-config round-trip bug, now avoided by having the shared unknown-key check skip reserved node keys instead of asking every plugin to list them.

**Why 1.61.0**: one new config key, opt-in, with no behaviour change for a pipeline that does not use it. Nothing persisted changes shape and there is no migration. **Worth a look if you have a webhook alongside other inputs**: that is the shape this is for, and `run_on=["schedule", "manual"]` on the other sources is the whole edit.

## [1.60.3] - 2026-10-11

### Fixed

- **Full-resolution 3D is 1080p per eye** ([#592](https://github.com/brunoga/pipeliner/pull/592)). A 2160p full-SBS release cannot be what it says it is: Blu-ray 3D is the only stereoscopic disc format and it carries 1080p MVC, while 4K Blu-ray has no 3D mode at all — so nothing it could have been mastered from exists, and what it has been through is an upscale, which is already one of the markers that makes a release `3D-Conv`. The resolution states it without the name having to, so unlike the converter-group list this needs no maintenance as new groups appear. It is the structural rule behind the two preceding fixes: of the 135 3D films in the recent download log, 8 are 2160p, including the AXION3D release that started this. **SBS only**, and that asymmetry is geometric rather than cautious — a full-SBS frame is twice as *wide* as one eye, so 1080p per eye is 3840×1080 and "2160p" claims 4K per eye; a full-OU frame is twice as *tall*, so 1080p per eye is 1920×2160 and "2160p" on an over-under release is exactly the frame height of a legitimate encode, which demoting would punish. Measured on one catalogue sweep: of 18 full-3D releases claiming 2160p, 11 were SBS (every one an AI conversion or a 4K web source re-packed as 3D) and 7 were OU, three of them labelled `FULL OU 1920x2160p`, which states 1080p per eye outright. Resolutions below 1080p are untouched, since a 720p full-SBS encode is a real thing and a spec can set its own floor; `BD3D` and `Half` are untouched too, as a disc rip's resolution tag says nothing about its MVC streams and the MVC lanes admit `Half` on purpose.

**Why 1.60.3**: one classification fix, no config changes and no migration. A release already recorded in a tracker keeps the format it was stored with; only new parses are affected.

## [1.60.2] - 2026-10-11

### Fixed

- **`AI3D` and `M2SVid` are conversion markers too** ([#590](https://github.com/brunoga/pipeliner/pull/590)). Found by sweeping the 3D indexers' whole catalogue rather than their newest few hundred items: of 416 results in one run, 59 `woz3d` and 7 `axion3d` releases classified correctly, while 5 tagged `iFA AI3D` and 4 tagged `M2SVid` were parsing as **3D-Full**. Not theoretically, either — three of them had already matched watchlist films and were waiting in a settle window to be handed to the download client. Both tags say outright what they are, `AI3D` being AI 3D in two characters and a number and `M2SVid` the tool that did the conversion, so both join the named converters whoever released them; `AI 3D` and `AI-3D` match as well. `iFA` is deliberately not matched — it accompanies `AI3D` in every release seen, and three letters that generic is a false positive waiting to happen. A parser fix does not rescue a release already held, because the settle store sits inside the `movies` filter and downstream of the `quality` gate, so those records were cleared by hand.

**Why 1.60.2**: one classification fix, no config changes and no migration.

## [1.60.1] - 2026-10-11

### Fixed

- **An AI 2D-to-3D conversion is not a native 3D release** ([#588](https://github.com/brunoga/pipeliner/pull/588)). `How To Train Your Dragon 2010 3D FSBS 2160p AV1 60FPS DTS HD MA 7 1 AXION3D` parsed as **3D-Full** and was downloaded by a pipeline asking for `spec="3dfull"` — an AI conversion that does not even play correctly. Nothing in `3D FSBS` distinguishes a conversion from a native release, so the classification has to come from elsewhere, and that release carried two signals. `AXION3D` joins the named converter groups alongside `woz3d`, `owl3d` and `iw3` — a list, because such a release is otherwise indistinguishable from a native one. And a stated frame rate of **30 or more**, alongside a native 3D marker, now implies conversion on its own: Blu-ray 3D is 24p (23.976) per eye and the format has no higher mode, so a "3D 60FPS" release has been through frame interpolation whoever made it. The second needs no knowledge of the group, which is the point — the next converter to appear is caught without an edit. The frame-rate test is weak rather than strong, applying only when a native 3D marker is present, because a 60 fps 2D release is an ordinary thing and `Planet Earth II 2016 2160p 60FPS HDR` is not a 3D conversion. No config change: the 3D pipelines already ask for `3dfull`, and this makes the answer correct.

**Why 1.60.1**: one classification fix, no config changes and no migration. A release already in a tracker keeps the format it was recorded with; only new parses are affected.

## [1.60.0] - 2026-10-11

The starvation gate was rejecting good releases, and the reason turned out to be three things at once. Found by measuring a real encode against it: 7.12 GB over 108 minutes, 4K HEVC 10-bit Dolby Vision off a 72.5 Mbps disc, scoring VMAF 98.0 mean and 94.31 on the worst 1% of frames — refused by a 15 Mbps floor.

### Added

- **`probe` reports whether the frame backs the resolution the name claims** ([#586](https://github.com/brunoga/pipeliner/pull/586)). `2160p` in a release name is a claim; the coded frame is a fact, and `probe` already reads it from the sample it fetches. `probe_upscale` compares the two, so a 1920-wide file calling itself 4K is caught by evidence rather than inferred from its bitrate — which is what the `bitrate` floor was reaching for and cannot do, since a good 4K HEVC encode and a bad one sit at the same number. The comparison is on **width**, not height: height varies with the aspect ratio and width does not, so a 2160p scope film at 3840×1600 would read as an upscale on a height test. The thresholds (3400 / 1700 / 1100) sit well below each nominal width so a crop or a DCI 4096 frame passes while the tier below cannot — 1920 is far under what a 2160p claim needs. A side-by-side 3D frame is twice as wide as its claim and so clears the threshold rather than failing it; the test is for a frame too *small* for its claim. Explicit in both directions like `probe_is_3d`, and absent when either side is unknown.

### Changed

- **`video_bitrate_mbps` now means the video** ([#585](https://github.com/brunoga/pipeliner/pull/585)). It held the container figure — torrent size over runtime, audio included — which is not a statement about the video at all. On the encode above, the file is 8.79 Mbps and the video is 5.12, so **42% of the number the floor judged was audio** (TrueHD Atmos 7.1 plus an AC3 compatibility track). Two releases with pixel-identical video differed by around 3 Mbps purely on their audio choice, so the floor rewarded lossless audio and punished efficient audio. The field now subtracts an estimate of the audio, taken from the format the release name states, and the raw number moves to the honestly-named **`container_bitrate_mbps`**. Every value in the estimate table sits at the low end of its format's range, so the subtraction errs towards a larger video figure and a more lenient gate — the same principle as leaving entries with no size or runtime untouched; on the measured file it lands within 0.2 Mbps of the truth. **A `condition` rule comparing `video_bitrate_mbps` will see smaller values**, by the size of the audio track; `container_bitrate_mbps` holds the old number for anything that wants it.

- **Bitrate floors are H.264-equivalent and scale with the codec** ([#585](https://github.com/brunoga/pipeliner/pull/585)). A configured floor is now what a release would need as H.264; HEVC reaches the same picture at roughly 60% of that and AV1 at roughly 45%, so a 15 Mbps floor holds an HEVC release to 9.0 and an AV1 one to 6.8. A single number cannot serve three generations of codec — it either admits starved H.264 or refuses perfectly good HEVC, and the latter is what happened. In one live run a 15 Mbps floor for 2160p rejected HBO Max WEB-DLs at 7 and 10 Mbps: those are not encodes anyone chose the bitrate of, since **a WEB-DL is a copy of what the service sent**, so calling one starved is calling the service starved. A rejection names the arithmetic — `9.0 Mbps (15 Mbps scaled by 0.60 for H.265)` — so a floor that is not the configured number explains itself. Existing configs become more lenient for HEVC and AV1 releases without being edited, which is the intended direction; a pipeline that wants its old strictness back should raise its configured number.

- **`bitrate` prefers the container's own duration** ([#585](https://github.com/brunoga/pipeliner/pull/585)). Runtime comes from `probe_duration_sec` where a probe ran above the node, and from `video_runtime` otherwise. The two disagree for an extended cut, where a provider's runtime describes a different film from the one in the torrent. `Requires` is now `torrent_file_size` AND (`video_runtime` OR `probe_duration_sec`), so an entry with no enrichment runtime is still measurable.

### Documented

- **What a bitrate floor cannot tell you.** It catches a release that is *broken*, not one that is merely worse. A quality-targeted encode spends what each scene needs, so a good 4K HEVC encode of clean digital footage sits near 5 Mbps and scores VMAF 98 while a bad one sits at the same number. Sampling the file does not rescue it either: measured in 8-second windows across the encode above, the rate ranges 1.8–7.0 Mbps, and a starved encode of the same material looks much the same — both are quality-targeted, and only the result differs. The resolution claim is the part a probe can settle, which is what `probe_upscale` is for.

**Why 1.60.0**: one new probe field, one field that changes meaning, and a floor that now scales with the codec. No migration — nothing persisted changes shape. **Worth a look at your floors**: with the audio subtracted and the codec scaling applied, a 2160p floor of 15 now holds HEVC to 9.0 against a video-only figure, which still refuses a VMAF-98 encode at 5.3. A floor of 7 (4.2 effective for HEVC) admits everything legitimate in the run this was found in while still catching a 4K claim at 2 Mbps.

## [1.59.0] - 2026-10-09

A request for one film came home as a 90 GB disc image, past a filter configured to refuse exactly that. Three separate things had to be wrong for it to get through, and all three were.

### Added

- **A playable file beats a disc image of the same quality** ([#582](https://github.com/brunoga/pipeliner/pull/582)). A 4K disc image *is* the best material there is — a complete rip is promoted to the `Remux` source rung for that very reason — but it is not a file a player can open, and `pathfmt` files it into a library where it sits unplayable until someone converts it. `Quality` grows a `DiscImage` dimension, set from the markers that say so: ISO, BDMV, AVCHD, `BD25`/`BD50`/`BD66`/`BD100`, and "complete blu-ray" in either word order with a few words allowed in between — that last part being what `reCompleteDisc` misses in `Complete 4K UHD Blu Ray ISO File`, and why the release in question parsed as a plain BluRay. It sits **last** in `Better`, after audio, and is the only rung that is not about picture or sound: a 4K disc image still beats a 1080p encode, a disc at the BluRay rung still beats a WEB-DL file, and the only thing it decides is an otherwise exact tie — which until now fell to whatever order the indexer happened to return. A re-encode is a file however much its name borrows from a disc, and an SBS/OU layout exists only as a re-encode, so neither is claimed as one; the `Source` rung already applies both corrections for the same reason. `reCompleteDisc` itself is deliberately left alone: it decides the source rung, where a false positive promotes a release above every remux of the same film, while this decides a last-resort tie-break where the worst a false positive costs is the wrong one of two equal copies. Because `Better` is shared, an otherwise-identical playable release now also counts as an upgrade over a stored disc image in the `library` filter and the `movies`/`series` trackers — replacing an unplayable file with a playable one. The field is appended, so a record written before it existed reads as a non-disc.

### Fixed

- **`content` matched filenames case-sensitively** ([#580](https://github.com/brunoga/pipeliner/pull/580)). The pipeline that downloaded the disc image had `reject=["*.rar", "*.iso", "*.exe"]`, and the torrent holds exactly one file: `SUPERGIRL.ISO`. `path.Match` is case-sensitive, so the check ran, found nothing to object to, and logged nothing. Release groups shout extensions as often as not, which makes a case-sensitive glob over filenames a reject that works most of the time — worse than one that never works, because you believe it. Both sides are folded now, and the two-step match (filename component, then full path) is expressed once instead of inlined twice.

- **`dedup` ranked on resolution alone** ([#581](https://github.com/brunoga/pipeliner/pull/581)). `isBetter` read `quality.Parse(title).Resolution` and nothing else, so every other rung of the ladder was invisible to it: a BluRay tied a remux, a WEB-DL tied a BluRay, a plain copy tied an Atmos one. Ties fall through to seed count and then to the order the indexer returned — and that is how the disc image won, against a 2160p remux with the same 6 seeds, from a search that also offered 24 other releases. It now calls `quality.Better`, the comparator the `library` filter, the upgrade check, `settle` and the show-year migration already use, so "better" means one thing across the codebase; and it reads the typed `_quality` the pipeline gated on rather than re-parsing the title. Seed tier stays ahead of quality, as before and on purpose: a release with one seeder is a download that may never finish, and the best copy you cannot get is not the best copy. An audit of every other quality comparison found no further ad-hoc ones — `dedup` was the last.

**Why 1.59.0**: one new dimension in the quality ladder, two bug fixes, no config changes and no migration. The `DiscImage` field is appended and absent in existing records. Two `String()` outputs change, both for the better: a `BD50` release now renders as `… Disc`.

## [1.58.1] - 2026-10-09

A regression in 1.58.0, found on a live install within the hour and fixed here. **Upgrade straight past 1.58.0 if you use the Plex backend.**

### Fixed

- **Plex sends two guid keys and Go read them as one** ([#578](https://github.com/brunoga/pipeliner/pull/578)). Reading the movie listing's provider ids ([#576](https://github.com/brunoga/pipeliner/pull/576)) broke every Plex listing that carries them. Plex sends a lowercase `"guid"` — a `plex://` string — alongside the uppercase `"Guid"` list that `includeGuids=1` adds, and Go matches JSON keys *case-insensitively*, so the string was decoded into the list field and failed the whole section with `cannot unmarshal string into Go struct field .MediaContainer.Metadata.Guid`. The failure mode is quiet in the worst way: `ListItems` returns an error, which both `series_gaps` and `library` report as "media server unreachable", so the gap scan proposed nothing and the library gate fell back to an empty index — where it waves every duplicate through. Nothing crashes, and nothing says "Plex is fine, we just cannot read it". Found by running a backfill dry run after deploying 1.58.0 and seeing `series_gaps out=0` where the same run had produced 10 an hour earlier. The lowercase key now has a field of its own, declared and unused, so it stops being matched into the list; the show listing's struct gets the same guard, since it reads guids the same way and has only got away with it because Plex happens not to send the lowercase key on that endpoint.

**Why 1.58.1**: one regression fix, no config changes and no migration.

## [1.58.0] - 2026-10-09

One defect class, found by combing the codebase for it after hitting it twice in two days: **identity decided by a name where an id was available.** A title is not an identity — TheTVDB lists two series called *Tomb Raider*, there is a *Dune* from 1984 and one from 2021 — and in five places pipeliner compared names while an id sat unread on the entry.

### Added

- **A provider id travels with the item it identifies** ([#573](https://github.com/brunoga/pipeliner/pull/573), [#574](https://github.com/brunoga/pipeliner/pull/574), [#575](https://github.com/brunoga/pipeliner/pull/575), [#576](https://github.com/brunoga/pipeliner/pull/576)). `entry.TVDBID` becomes a family — `TVDBID`, `TMDBID`, `IMDBID`, `TraktID` — reading each namespace in trust order: an id pipeliner resolved itself (`tvdb_id`, `tmdb_id`), then a list provider's metadata (`trakt_*_id`), then the id an indexer shipped with the release (`jackett_*_id`), which is a claim about a file rather than an established identity. Every shape a field arrives in is read in one place: a string, a JSON number, a `float64` after a round trip through the store. `discover` now carries all of those namespaces onto the results it finds, not just TheTVDB. `mediaserver.Item` carries `MovieTMDBID`/`MovieIMDBID`, read from Plex's movie-listing guids and Jellyfin's `ProviderIds` — both already-fetched listings, so neither backend pays an extra request. The TMDb client gains `FindMovieByIMDB` (`/find`) and the Trakt client `LookupByID`, so an external id can be resolved instead of searched.

### Fixed

- **`dedup`: a shared name is not a shared item** ([#573](https://github.com/brunoga/pipeliner/pull/573)). The movie key was the lowercased title and nothing else, so `Dune` (1984) and `Dune` (2021) were one item: the older film was rejected as "a better copy" of the newer one, and a request for it came back with the wrong film. The `movies` filter keys its tracker by title **and year** and the movies tracker distinguishes years; `dedup` threw that away. The episode key is the series name with the year deliberately stripped — right for one show spelled two ways (`Brothers 2026 S01E01` / `Brothers S01E01`), wrong for two different shows sharing a name, and nothing else separated them. Both were reachable at the point where identity is least ambiguous: every `dedup` node in a shipped pipeline has a metainfo plugin upstream, so the entries arriving there already carried a resolved id the key discarded. Entries sharing a name key are now copies of one another only when nothing *proves* them different — ids that disagree, or release years more than one apart for a film. Absence never splits, and that is the load-bearing part: most releases publish no id and a metainfo plugin leaves an entry unenriched rather than guess, so a copy with an id beside a copy without is the normal case, and splitting there would download the same episode twice. "Same unless proven different" is a comparison between two entries rather than a property of one, so the single map key gave way to name groups holding clusters.

- **`metainfo_tmdb` ignored the id it was given** ([#574](https://github.com/brunoga/pipeliner/pull/574)). The fast path read `e.Fields["trakt_tmdb_id"].(int)`, so a plain `tmdb_id` was ignored, an indexer's id was ignored, and anything pushed at the ingest API — whose fields come straight off JSON, as `float64` — was ignored too, leaving the on-demand request flow, the one most likely to be handed an id by whoever asked for the film, taking the title search. And the search is the wrong tool for what it was left doing: it ranks by popularity and the year it gets is whatever a release name claimed, so it picks the wrong film for every title two films share. Resolution now goes TMDb id, then IMDb id through `/find` (cached, since neither id ever changes), then the search unchanged — and an id TMDb has no film for falls through rather than costing the entry its enrichment. Measured on a live install: **107 of 465** cached movie results carry a `jackett_imdb_id` that nothing used to read.

- **`metainfo_trakt` had no id path at all, and no year** ([#575](https://github.com/brunoga/pipeliner/pull/575)). It always searched Trakt for the parsed name, even when `trakt_list` upstream had already left `trakt_id`, `trakt_tmdb_id` and `trakt_tvdb_id` on the entry, and `pickItem` took no year: among results sharing a title it returned the first, which is Trakt's relevance ranking, so a release naming 1996 was enriched as the 2026 film. Resolution now tries `trakt_id`, IMDb, TMDb and TheTVDB in turn through Trakt's id search before the name, and when the name search is what runs the year breaks the tie it exists to break — exact title with a compatible year, then exact title, then any compatible year, then relevance. The year stays a preference rather than a filter because release names omit it often and get it wrong occasionally, and it is read from the parsed release name, since `video_year` is set by these same plugins and is not there yet on a raw release.

- **The `library` gate matched by title while the ids sat unread** ([#576](https://github.com/brunoga/pipeliner/pull/576)). It indexed media-server items by normalized show name and ignored `Item.ShowTVDBID`, which 1.57.0 put on every item. On a title mismatch the lookup missed — and a miss here means "not owned", so the gate quietly did not fire at all for those items. It fails open, so nothing was lost; it simply was not checking what it says it checks, and on one real library 33 of 323 shows carry a trailing `(YYYY)` the provider does not use. It was also an inconsistency inside a single pipeline: `series_gaps` has matched the library by id since 1.57.0, so the scan deciding *which episodes are missing* and the gate deciding *whether this release is already owned* were reading the same library through two different keys, with two different normalizers. Episodes are now indexed by the show's id + episode id and films by their TMDb and IMDb ids, alongside the name indexes. **An id proves a hit, never a miss:** anything the server published no id for falls through to the name, so a wrong id can only fail to find something rather than reject the wrong thing, and a server publishing no ids behaves exactly as it did. The filesystem backend has only filenames and always takes the name path.

**Why 1.58.0**: four behaviour fixes plus new identity plumbing across the media-server layer and two metadata clients. **No config changes and no migration.** Nothing persisted changes shape or meaning: `dedup` and the `library` index hold no state, the new metadata-cache keys (`imdb:tt…`, `shows:tvdb:…`) live beside the existing name-keyed ones in the same TTL'd buckets, and the series and movies trackers — the one place where a name genuinely *is* the key, deliberately and across spellings — are untouched. Pipelines with no id upstream of any of these nodes behave exactly as they did.

## [1.57.3] - 2026-10-09

A notification that arrived with no poster, and the reason adding one was not enough.

### Fixed

- **`metainfo_tvdb` enriches the series the entry names, not the one a search ranks first** ([#571](https://github.com/brunoga/pipeliner/pull/571)). The plugin resolved the series by searching for the parsed release name, ignored any `tvdb_id` the entry already carried, and then overwrote it with whatever the search picked. A string is not always enough to identify a show: `Tomb Raider` names two different series on TheTVDB, so the search picks one by relevance and `pickSeries`' exact-title preference cannot break the tie because both titles are exactly that; and a title whose punctuation defeats the search engine returns nothing at all, `Tomb Raider: The Legend of Lara Croft` yielding zero results against the short name's seven. The result is not a thin notification but a confident one about the wrong show, carrying its poster, its link and its episode titles — and, since `metainfo_tvdb` sits upstream of `pathfmt` in the shipped pipelines, its name in the library path. `series_gaps` computed the gap for a specific series and `discover` carries that identity onto the release it found ([#569](https://github.com/brunoga/pipeliner/pull/569)), so the id is there to be used, and resolution now prefers it. No request is spent proving it — the extended record is what the fields are built from in any case, so fetching it both confirms the id and warms the cache, making the id path strictly cheaper than the search it replaces. Where there is no id, or TheTVDB does not answer for it, the name search runs exactly as before, including the deliberate "leave it unenriched rather than guess" fallback.

**Why 1.57.3**: one bug fix, no new config keys and no config edits required. Every pipeline with no id upstream of `metainfo_tvdb` behaves exactly as it did. A patch bump per SemVer.

## [1.57.2] - 2026-10-08

The identity a backfill already knew, carried the rest of the way.

### Fixed

- **A show is matched by its id before its title** ([#569](https://github.com/brunoga/pipeliner/pull/569)). `series`' `matchShow` compared normalized titles, and titles are not unique: TheTVDB lists both the 2026 *Tomb Raider* and the *Tomb Raider* anime under exactly that name. A release parsing to the bare `Tomb Raider` was attributed to whichever of the two the show list happened to return first — the 2026 series, which has not aired an episode — so an episode of one could be tracked under the other, and the real show kept looking as if it were still missing it. The id to settle it was already known at both ends and discarded in the middle: `series_gaps` stamps `tvdb_id` on every gap it emits, and `tvdb_favorites`, `library_shows` and `trakt_list` publish one per show, but `discover` returns brand new entries from the search backends and dropped the query's identity along the way, while `ResolveDynamicList` built a `TitleEntry` of title and year and dropped it on the list side. Both now carry it — `discover` stamps the query's id on each result it found for it, before the cross-query URL dedup and before the results are cached, leaving a result the backend identified itself alone — and `matchShow` checks the id against the list before any title comparison. A *mismatching* id deliberately does not rule a show out: an id is only as trustworthy as whatever supplied it, and `metainfo_tvdb` resolves one from the release name by search, which can land on the wrong series. The id only ever adds an answer the titles could not give, so a pipeline with no id upstream behaves exactly as before. `entry.TVDBID` reads the field in each shape it arrives in — string from the TheTVDB-backed plugins, JSON number from Trakt, `float64` after a store round-trip — and treats a non-positive id as absent.

**Why 1.57.2**: one bug fix, no new config keys and no config edits required. The id is picked up automatically wherever something upstream already publishes one, and matching falls back to the previous title comparison everywhere else. A patch bump per SemVer.

## [1.57.1] - 2026-10-08

Two defects found chasing a single missing episode, each of which quietly cost the backfill most of what it should have found.

### Fixed

- **A series looked up by id did not know its own id** ([#567](https://github.com/brunoga/pipeliner/pull/567)). `Series.ID` reads the JSON key `tvdb_id`, which `/v4/search` returns and `/v4/series/{id}` does not — that endpoint returns `id`, as a number — so `GetSeriesByID` handed back a series with an empty id. `internal/tvdb/resolver.go` already patched that up locally; no other caller did. `tvdb_favorites` is one of them, and it declares `tvdb_id` in `Produces` while shipping it blank on every entry, so `series_gaps` never resolved a favourite by id and always fell back to a TheTVDB name search — making 1.57.0's id-based library matching unreachable from the favourites source. The fallback is not harmless: TheTVDB's search returns *no* results for `Tomb Raider: The Legend of Lara Croft`, because the colon defeats it, so the show was skipped outright; and had it searched the short name instead, the first hit for `Tomb Raider` is a different and as-yet-unreleased series. Filling the id in the client fixes every caller at once.

- **`match_titles` parsed a series query as a film** ([#567](https://github.com/brunoga/pipeliner/pull/567)). `matchesQuery` ran `movies.Parse` with a ±1 year window on both sides, so it compared `Show S01E01` to a release name carrying an episode title and tags. It therefore discarded any release whose name includes the episode title — which is most WEB-DL releases — along with any query whose punctuation survived one parse and not the other. Measured on a live run proposing ten gaps: **one episode found before, nine after**. A series query now goes through `series.Parse` and is matched on show *and* episode, with show identity via `series.Show` so a release naming the premiere year (`Brothers 2026`) still matches a query that does not (`Brothers`), and a double release spanning the episode asked for counts as that episode. Movie queries keep the path they had. Worth noting what the old code was not doing: it refused a wrong episode only incidentally, because the episode tag landed inside the parsed title — the check is explicit now.

**Why 1.57.1**: two bug fixes, no new config keys and no config edits required. `match_titles` keeps its meaning and gets more accurate on series queries; everything else is internal. A patch bump per SemVer.

## [1.57.0] - 2026-10-08

Two silent data losses, both found by using the thing: a library lookup that missed a show it owned, and a visual save that dropped a definition it should have kept.

### Added

- **The media-server library is matched by TheTVDB id, not by title** ([#564](https://github.com/brunoga/pipeliner/pull/564)). A show was found in the library index by normalized title alone, and a title is not stable identity: TheTVDB renames series, and a server may disambiguate a remake with a year the provider does not use. A library holding `Brothers (2026)` — Plex's own agent added that year, as its `brothers-2026-1` slug records — against a provider calling the same series `Brothers` normalizes to `brothers 2026` and `brothers`, which do not match. The miss is silent and wrong in both directions: with `seasons="from_first_owned"` the show finds no season floor and contributes nothing, which is indistinguishable from legitimately owning none of it, and with `seasons="all"` every episode already owned looks missing and the whole run is proposed for download. Nor is it rare — on the install it was found on, 33 of 323 library shows carry a trailing `(YYYY)`, 11 of them shows the user follows, and ten of those eleven worked only because TheTVDB happened to spell the year too. `Item.ShowTVDBID` now carries the id of the **show** an episode belongs to, deliberately not the episode's own, which Plex also publishes and which does not identify the series: Plex reads it from each library's show listing and joins on `grandparentRatingKey`, Jellyfin from its series listing joined on `SeriesId`, one extra request per library and against shows rather than episodes. `OwnedEpisodes.Resolve` prefers that id and falls back to the name, so a server publishing no ids behaves exactly as before — an id is an improvement on the title, never a precondition, and a failed id fetch never fails a listing. `series_gaps` keeps the two key spaces apart, the tracker name for pipeliner's own state and the resolved key for the server's index, and `library_shows` passes the id on as `tvdb_id`.

### Fixed

- **A visual save dropped top-level definitions written below the first construct** ([#563](https://github.com/brunoga/pipeliner/pull/563)). Tidying all pipelines in the visual editor and saving failed with `config: <input>:833:65: undefined: MVC_INBOX`. `extractPreamble` captured only the lines before the **first** `def`, node assignment or `pipeline()` call, so a definition written further down — next to the pipeline it belongs to, eight pipelines into the file — was discarded while every use of it survived. The parse error is the good outcome: the save was rejected and nothing was lost, where a definition referenced nowhere else would have vanished without a word. [#362](https://github.com/brunoga/pipeliner/pull/362) fixed this class for the header block; this extends it to anywhere in the file. The whole file is now walked as top-level statements, keeping in source order every statement the visual model does not itself re-emit. Classifying all of them is the part that matters, since hoisting a node into the preamble would be worse than the bug being fixed: a construct is a `def`, a `pipeline()` call, a call to `input`/`process`/`output`/`merge`/`route`, or a call to a function the file defines — bare or assigned, because the shipped configs use every one of those shapes. `env()` is deliberately excluded, since `X = env("X")` is itself a definition. Statements span brackets and triple-quoted strings, and an indented block body belongs to the statement above it.

- **An over-large database bucket limit returned less data, not more** ([#562](https://github.com/brunoga/pipeliner/pull/562)). `apiDBGetBucket` accepted `limit` only when `n > 0 && n <= 500`; a larger value failed the guard and left the limit at its default of 20. Measured against a live bucket: `limit=400` returned all 784 rows while `limit=1000` returned 47, so asking for more returned fewer, and a caller not inspecting `has_more` could not tell the short page from the end of the data. Found the hard way, by reading a tracker bucket with `limit=2000` and taking 47 of 784 rows for the whole thing. Out-of-range input is now clamped to the maximum, which is what a caller passing a big number is asking for; zero, negatives and garbage still fall back to the default. The bounds become named constants whose comment records the other thing that misleads here: for the `series` bucket the limit and `total` count **shows**, not rows, because that view groups episodes by show.

### Changed

- **The backfill sample says which show list to use** ([#565](https://github.com/brunoga/pipeliner/pull/565)). `configs/series-backfill-plex.star` pairs `library_shows` with `seasons="from_first_owned"`, which is right only when everything in the library is there because someone wanted it — and wrong in a setup the shipped configs themselves encourage. A premiere grabber downloads `S01E01` of shows matching a genre rule without anyone asking for the series, leaving the library holding a single unwatched episode that `from_first_owned` reads as licence to fetch the whole run. The two questions are separate and the docs now say so: upstream decides which shows are in scope, `backend` decides which episodes of them are missing. Measured on one real library, 321 shows and 2754 candidate gaps from `library_shows` against 109 favourites and 703 gaps.

**Why 1.57.0**: one new identity-matching capability in the media-server layer, two bug fixes and a documentation correction. No config key changes meaning and no existing config needs editing — library matching by id is automatic where a server publishes ids and falls back to the previous behaviour where it does not. A minor bump per SemVer.

## [1.56.0] - 2026-10-08

A backfill that asks the library rather than the download log, and a `tracker` command that reads its own flags.

### Added

- **`library_shows`, a source emitting the shows your media server holds** ([#560](https://github.com/brunoga/pipeliner/pull/560)). The list of shows to consider used to come from `series_tracker`, which names only the shows pipeliner has download records for — so every show ripped or acquired some other way was invisible, and a backfill could not actually answer "fill in the shows I have". One entry per show now comes straight from Plex or Jellyfin, carrying `title` as the server spells it, `series_name` normalized to the key `series_gaps` looks up by, and `series_episode_count`. The URL is the synthetic `pipeliner://series/<name>` shape `series_tracker` already uses, so the two dedup against each other when merged. Config mirrors the other media-server readers — `backend`, `url`, `token`, `sections`, `exclude_sections` — and omitting `url` and `token` selects Plex account mode. Usable inside `list=` as well as as a DAG source. An unreachable server is an error rather than an empty list, because emitting nothing is indistinguishable from an empty library and a downstream backfill would then do nothing while the run reported success.

- **`series_gaps` can diff against the library instead of the tracker** ([#559](https://github.com/brunoga/pipeliner/pull/559)). `backend="plex"` (or `jellyfin`) makes the media server the authority on what you already have. That differs from the tracker in both directions: an episode acquired outside pipeliner stops being proposed, and an episode you *delete* becomes a gap again. The shared series tracker is deliberately **not** consulted in that mode — a record there says pipeliner grabbed the episode once, which is not the claim "it is on disk now", so consulting it would leave a deleted episode permanently unreachable: absent from the library, present in the tracker, never proposed again. That is the exact case library truth exists to catch, and a test fails if the tracker check comes back. What the tracker was usefully providing is replaced by a per-task **pending set**: an episode asked for within `retry_cooldown` (default 48h) is skipped, so the hours between a grab and the server indexing it do not spend a slot of `max_per_run` or an indexer query on every run. Unlike a tracker record it expires, so a failed download or a removed file comes back. It is pruned as it is read, and dry runs read without writing. An unreachable server proposes nothing rather than treating an empty index as an empty library.

- **`seasons`, deciding how much of a show's run is in scope** ([#559](https://github.com/brunoga/pipeliner/pull/559)). `all` is the default and keeps existing behaviour, since altering it would silently redefine what every current config backfills. `from_first_owned` is "finish what I started": it anchors on the earliest season holding an episode and works forward, including later seasons holding none of it. Holding only S02E01 leaves season 1 alone as evidently not wanted, wants the rest of season 2, and wants season 3 in full; holding nothing wants nothing, which is what stops a whole-library download of shows never watched. It requires `backend`, and `pipeliner check` says so rather than waiting for the first run — answering a disk question from the tracker would be wrong for exactly the shows the option is for. `configs/series-backfill-plex.star` is the worked example.

- **`tracker` can reach a pipeline's own movie tracker** ([#558](https://github.com/brunoga/pipeliner/pull/558)). A `movies` node with `local=true` tracks into `movies:<task>` rather than the shared `movies` bucket, and the CLI hardcoded the shared one — so a film tracked by a local pipeline could not be marked or forgotten from the command line at all. On this install that is every film in `3d-mvc-harvest` and `3d-mvc-ondemand`. `--pipeline <name>` now selects that bucket for `mark-movie` and `forget-movie`, and both success and failure name the bucket they acted on, since the two trackers are otherwise indistinguishable in the output. Forgetting also says where the record actually is: searching the shared tracker for something a pipeline owns used to dead-end at "no such record", which reads as *nothing to do* when the truth is *wrong bucket*, so the error now lists the buckets holding that key and the flag that would reach them.

### Fixed

- **`tracker` ignored every flag written after the title** ([#557](https://github.com/brunoga/pipeliner/pull/557)). Go's flag package stops parsing at the first non-flag argument, so `tracker forget-movie "bolt" --year 2008 --3d --config /config/config.star` silently discarded all three flags — and the command's own usage text documented exactly that order. It printed `forgot bolt (0)`, success for a key no record can have, and because `--config` went missing with the rest it fell back to `config.star` in the working directory, created a fresh store at `/app/pipeliner.db` and ran all six migrations against it; the real tracker was never opened, so the record it claimed to forget was still there. Three changes, because any one alone leaves a trap: `flagsFirst` reorders arguments so flags work on either side, asking the `FlagSet` whether a flag is boolean to decide if it consumes the next argument and honouring `-name=value` and `--`; `--year` is now required and must be positive, since a movie record is keyed by year and year 0 names nothing; and forgetting a non-existent record exits 1 instead of printing `forgot`, because reporting success made a typo read exactly like a completed job.

- **The MVC harvest said which way the probe failed** ([#555](https://github.com/brunoga/pipeliner/pull/555)). The ambiguous lane requires the probe to vouch — nothing claimed MVC, so silence is not permission — but every way of *not* getting a vouch shared one catch-all reject reading "there is no evidence it is a disc". That reads as a verdict about the release, and usually was not one: measured live, the same `Superman [2025]` was refused on every run while the probe never read it, because the swarm served nothing or the fetch timed out. Three ordered rules now tell those apart, and the order is what makes them distinguishable at all since `probe_unreachable` implies `probe_ok == false`: a swarm that served nothing means a release whose full download would not have gone any better, a probe that did not finish means nothing is known rather than known to be wrong, and only the last rule is a real verdict about the container.

- **The MVC harvest refuses HEVC releases by name** ([#556](https://github.com/brunoga/pipeliner/pull/556)). MVC is Annex H of H.264/AVC, so a Blu-ray 3D MVC disc is always AVC and an `H.265` tag *proves* a release cannot be source material — re-encoding to HEVC is precisely what destroys the MVC structure. The name alone settles it, so it belongs in the cheap name-only gates where `metainfo_file` has already parsed the codec and nothing has touched the network. These were reaching the probe, the most expensive node in the pipeline, which runs on exactly one ambiguous release per run: that slot was going to a 4K x265 `Superman [2025]` every night, burning the full two-minute timeout on a file that could never qualify. Measured on a live dry run, 166 releases are refused at the name gate with `accepted=3` identical before and after — the 166 came out of the rejected bucket, not the accepted one — and the freed slot went to a real Blu-ray candidate.

**Why 1.56.0**: a new source plugin, two new `series_gaps` options, and a new `tracker` flag. Existing configs are unaffected — `seasons` defaults to the behaviour they already have, and reading the library is opt-in via `backend`. A minor bump per SemVer.

## [1.55.3] - 2026-10-08

A validator that complained about the idiom the previous release had just prescribed.

### Fixed

- **The validator warned about an accept rule that matches everything** ([#553](https://github.com/brunoga/pipeliner/pull/553)). The accept-only `condition` warning is sound in general, and worth keeping: such a node leaves every non-matching entry in state Undecided, `PassThrough` forwards them unchanged, and the filter therefore does nothing at all for most of what reaches it — silently. It misfires in exactly one case, when the accept expression is a tautology. Then there are no non-matching entries, and the advice reduces to adding a reject branch to a rule that already matches everything. That case is not hypothetical: `condition(accept="true")` is the idiom 1.55.2 introduced for "the entry reaching this node is itself the decision", which a sink needs because it only ever sees Accepted entries, so the validator was complaining about precisely the shape the fix had prescribed — in the shipped sample and in the live follow-link pipeline both. `Expr.AlwaysTrue` now reports whether an expression is a literal constant holding for every entry, coerced the way `Eval` coerces it, so `true`, `TRUE`, `(true)` and a non-zero number all qualify. It is deliberately narrow: only a literal at the root counts, so `1 == 1` still warns. The asymmetry is the whole design — a false negative leaves an advisory warning in place, while a false positive would suppress a real one, and proving general tautologies is not something this parser should attempt. Measured across all 41 sample configs: exactly one warning disappears, the one on `configs/notification-action-link.star`, and every other config's warning output is byte-identical.

- **The premiere email tense fix had no test that could fail** ([#552](https://github.com/brunoga/pipeliner/pull/552)). 1.55.2 corrected an email reading `Aired October 8, 2026` for a date two days out, and that fix was config-only — so nothing in the suite covered it. The reason it shipped at all is structural: `pipeliner check` parses notification templates but never executes them, so a template whose text is simply untrue validates cleanly. Coverage now exists at the only level where it can, rendering the fragments and asserting the text — `Airs` against a future date and `Aired` against a past one, and the heading across one upcoming, one aired, two aired, and the mixed case where one entry has aired and another has not. Also corrects a sentence in the 1.55.2 notes, which claimed warning output across the sample configs was byte-identical before and after [#549](https://github.com/brunoga/pipeliner/pull/549): that holds for the certainty-model change in isolation, but not for the pull request as a whole, since the accept node added to the sample drew one advisory warning — the very false positive #553 then removed. Measured: 0 before, 1 after.

**Why 1.55.3**: one validator false positive removed and the test coverage that was missing. No config key or field changes meaning, no plugin behaviour changes, and nothing an existing config has to be edited for. A patch bump per SemVer.

## [1.55.2] - 2026-10-08

### Fixed

- **The follow-this-series link never reached its sink** ([#549](https://github.com/brunoga/pipeliner/pull/549)). Clicking "⭐ Follow this series" in a premiere email queued the item and triggered the pipeline, which then did nothing: `tvdb_favorites_add ... in=0 bypassed=1`, and a run reporting success with `undecided=1`. A sink only ever sees Accepted entries — the framework's rule, so filters decide and sinks execute — and nothing in `webhook → require → tvdb_favorites_add` accepts, since a webhook source emits Undecided and `require` is a gate rather than a verdict. This is the shape of the shipped sample, `configs/notification-action-link.star`, so every copy of that example had the same hole and failed silently. The click is the decision and now says so, with `condition(accept="true")` carrying a reason that also lands on the entry. The model behind it is corrected too: an accept rule routes entries into Accepted whether or not it promotes a field, but `promoteAccepted` returned early on an empty promote list and skipped marking Accepted populated, so the validator believed `condition(accept="true")` populated nothing. Warning output across all 41 sample configs is byte-identical before and after for that model change in isolation. The new node itself does add one advisory warning to the sample: as of this release the validator could not tell that `accept="true"` is a tautology leaving nothing Undecided, so it advised adding a reject rule to a rule that already matched everything.

- **The premiere email claimed past tense for a future date** ([#550](https://github.com/brunoga/pipeliner/pull/550)). A premiere card for an episode airing the next day was headed `Aired October 8, 2026`, and the subject line read `1 premiere airing soon`. Both strings were fixed text: `Aired` was hard-coded as the row label, and `airing soon` was hard-coded in the heading. Each was right for the case it was written for and silently wrong for the other, and they could disagree within one message — the premieres pipeline runs the morning of or before broadcast, so a card routinely carried a future date under a past-tense label, while a late run announced `airing soon` for something already shown. Both now read the date they are describing: the label is `Airs` while `series_episode_air_date` is in the future and `Aired` once it has passed, and the heading says `airing soon` only when at least one entry is still upcoming, otherwise `just aired`. The episode card gets the same label, since a grab can land before the broadcast. No new template function — `after` and `now` were already in the shared FuncMap. Worth noting what would not have caught this: `pipeliner check` parses notification templates but never executes them, so a template whose text is simply untrue validates cleanly.

- **A flaky swarm test** ([#548](https://github.com/brunoga/pipeliner/pull/548)). `TestFetchDoesNotGiveUpWhileProgressing` failed on main after exactly 60.02 seconds — its context deadline — having passed on its pull request and again on the next commit. It drives a real in-process swarm to prove that `NoPeerTimeout` does not fire while bytes are arriving, but failed on *any* error, which conflates that claim with "this runner never got the two peers talking". The outcomes are now told apart: `ErrNoPeers` fails, a context deadline skips, anything else fails.

**Why 1.55.2**: one behaviour fix in the certainty model, two sample-config fixes and one test fix. No config key or field changes meaning. A patch bump per SemVer.

## [1.55.1] - 2026-10-08

### Fixed

- **A copy a node dropped no longer votes accepted** ([#546](https://github.com/brunoga/pipeliner/pull/546)). The counter fix in 1.55.0 did not work: the next run still reported 497 accepted against 3 downloads. That fix excluded the pre-fan-out originals, which was a real problem but not this one. The copies actually voting are the ones each `route_selector` drops — `route` fans every entry out to one selector per port, and a selector keeps only the entries for its port, silently and deliberately, because rejecting the rest would mark a release rejected on three branches when one of them took it. Those dropped copies stop there still holding whatever state they had upstream, and the `movies` filter had accepted them, so an entry refused by its own lane still had Accepted copies parked on the other selectors' edges. `limit` does the same for a different reason: it drops everything past its cap and refuses none of it (measured on a live run — zero rejections logged, 104 entries dropped). Rather than special-casing either plugin, the rule is now general: a copy a node received and neither emitted nor refused is a dead end, ranked **Undecided** by the counter. Not excluded, because the release did enter the pipeline and the buckets must still add up to the total — and Undecided is the honest answer, since a cap is not a verdict. Sinks are exempt: they consume rather than forward, so receiving without emitting is their normal behaviour. The strongest-state rule is untouched and still right for the case it was written for; what changed is only which copies get a vote.

**Why 1.55.1**: one counting fix. No entry's behaviour changes — nothing new is downloaded or skipped. A patch bump per SemVer.

## [1.55.0] - 2026-10-07

Identity. A release that failed should still be recognisable on the next run, and a run that downloaded three things should say three.

### Added

- **A stable identity ladder** ([#543](https://github.com/brunoga/pipeliner/pull/543)). The obvious identifier for a release is its URL, and for an indexer it is the worst possible one: Jackett re-encrypts its proxy download links on every search. That was already known and already half-fixed — the failed-grab store records the info hash as well as the URL, after a dead torrent was re-downloaded nine times. But that only works where an indexer supplies a hash: yts and showrss do on 100% of results, while 3dtorrents supplies none at all, so entries from it had nothing durable to be recognised by and the loop survived there. The missing rung is an identifier that is stable but not global, and Jackett publishes one on every result that pipeliner was discarding: the GUID, a permalink on the tracker, byte-identical across searches where the download link is not. `Entry.StableKeys` now returns identity strongest first — the info hash (global: the same torrent on any tracker), then `source|source_id` (stable within its source), with the URL deliberately absent. The two rungs are kept apart rather than collapsed into one field because their scope differs, and conflating them would break what works: the info hash is what lets the Jackett source merge the same release found via several indexers and keep the best-seeded copy. New field **`source_id`**, populated by `jackett` (the GUID), `rss` (the feed GUID, including opaque `urn:uuid` forms), `filesystem` (the path) and `bluray_releases` (the release id) — nothing new is fetched for any of them. The failed store records every rung and looks them up in order; `seen` indexes every durable key as a secondary index, checked *in addition to* the fingerprint so existing records keep matching and this can only block more; and grab records carry them so `mark_failed` has something durable to write at the moment of the grab. Nothing breaks: every new parameter is variadic or additive, the URL remains a last-resort fallback so older records still resolve, and `seen` keeps its historical `infohash:` key spelling, since renaming it would silently un-see every record already on disk.

- **`condition` rules take a `reason`** ([#542](https://github.com/brunoga/pipeliner/pull/542)). A fired rule recorded its own expression, which usually reads well — `condition: probe_ok == true and probe_3d_layout != "mvc"` says what happened — and stops saying anything the moment a rule is a catch-all. A lane ending in `{"reject": "true"}` logged `condition: true`, which names neither the entry's problem nor the author's intent. An optional `reason` replaces that text; on an `accept` rule it becomes the `AcceptReason`, so it reaches notification templates as `{{.AcceptReason}}` and a config can explain why something *was* taken, not only why it was dropped. Without a reason the expression is still used, so nothing existing changes.

### Fixed

- **The result counter counted what a fan-out duplicated** ([#544](https://github.com/brunoga/pipeliner/pull/544)). A harvest run that grabbed 3 releases reported 493 accepted, while the download sink said `out=3` in the same log. On fan-out every branch gets clones and the originals are deliberately kept, because the commit phase reads them and handing a branch the originals would let its rejections flip a producer's own copy. But an original's state is a snapshot from before the branches ran, and the counter takes the strongest state across an entry's copies — so an entry accepted *upstream* of a fan-out and then rejected by *every* branch still held Accepted and won its group. The arithmetic was exact: the route's ports were 252 + 153 + 88 = 493. Those originals are now marked superseded and skipped by the counter while remaining available to the commit phase. The strongest-state rule itself is unchanged and still right — a genuine fan-out where one branch downloads and another rejects still counts as accepted — so what changed is only which copies get a vote. Counting only: no entry's behaviour changes.

**Why 1.55.0**: one new field and one new config key, both additive, plus a counting fix. No existing config changes meaning, no stored record is re-keyed, and `seen`'s on-disk key spelling is deliberately preserved. A minor bump per SemVer.

## [1.54.2] - 2026-10-07

### Fixed

- **An episode is no longer enriched as a different show** ([#539](https://github.com/brunoga/pipeliner/pull/539)). `Brothers 2026 S01E03 Little Woody ...` was annotated as *Big Brother (2023)* — wrong name, overview, network and poster in the notification, while the download itself was correct, because the `series` filter matches the configured show list and never consults TVDB. Three things compounded. `series.Parse` yields the series name `Brothers 2026`, and searching TVDB for that returns `Big Brother (2023)` first with the actual 2026 `Brothers` third, while searching without the year returns the right show first — so `searchSeries` returning the full-name results whenever they were non-empty discarded the better answer. `pickSeries` then compared result names against the *unstripped* name, which no show is called, so the exact comparison could never match a release that names its premiere year. And the fallback took `results[0]` with no floor at all. The release's year is now used to disambiguate rather than only to search, which is what it is good for (`Brothers` alone is three different shows, 1984, 2014 and 2026); the comparison is tried against the year-stripped name as well; both result sets are merged in order so every candidate either query found is judged; and when nothing plausibly matches, the entry is left **unenriched with a warning** rather than given a confident wrong answer. The floor is whole-word containment in either direction, so `Breaking` still settles on *Breaking Bad: The Movie* and `Brothers` still matches *The Brothers Sun*, while `Brothers` can never match *Big Brother* — no edit-distance tolerance, for the reason `match.Fuzzy` already documents. `metainfo_tmdb` already did the equivalent for films; this brings the series path up to that standard.

### Changed

- **The MVC harvest's speculative lane spends its probe on a plausible disc** ([#540](https://github.com/brunoga/pipeliner/pull/540)). Sampled across the 3D feed by what each name states, the median release whose layout is *unspecified* is 8 GB — far too small to be a disc — so the lane's single nightly probe was usually spent on something that could not possibly be the thing it is looking for. Nothing under ~20 GB is a 1080p MVC disc (the smallest observed is a BD25 at 24.8 GB), so a size floor above the network gates now rejects those, saving the `.torrent` fetch and the tracker scrape as well as the probe. It deliberately does not *assert*: full side-by-side reaches 45.3 GB and sits inside the MVC range almost entirely, so a 40 GB 3D file is not necessarily a disc, and skipping the probe for large releases would be the same mistake as reading layout off a name with a different proxy. Size says what a release is not; only the container says what it is. The lane docstring is also corrected — it claimed the split existed for the probe-failure asymmetry, which is one row of a truth table a single lane could express; what actually needs separate lanes is the budget and the sort key, since one `limit` node means one of each and the ~107 asserted candidates would otherwise crowd out the ~56 ambiguous ones every night.

**Why 1.54.2**: one fix and one sample-config refinement. No config key, field or plugin interface changes. The one visible behaviour change is that an episode whose show cannot be identified is now left unenriched instead of enriched with the top search hit — which is the point of the fix, but means some notifications that previously showed rich wrong metadata will now show only what the release name parsed to. A patch bump per SemVer.

## [1.54.1] - 2026-10-07

### Fixed

- **`metainfo_magnet` clients no longer share a scratch directory** ([#537](https://github.com/brunoga/pipeliner/pull/537)). Every node built a torrent client with `DataDir = os.TempDir()`, so all of them opened the same piece-completion database at `/tmp/.torrent.bolt.db`. The first won the lock and the rest logged `couldn't open piece completion db in "/tmp": timeout` at every daemon start — three such nodes in a config meant two warnings each time, a bolt file in the shared temp root that nothing owned, and clients quietly falling back to in-memory completion anyway, so the file was doing nothing but being contended for. Each client now gets its own `os.MkdirTemp` directory, and `Shutdown` removes it rather than leaving one behind per config reload. The completion is explicitly in-memory, which is what it should always have been: piece completion carries state between runs, and this client resolves metadata and downloads no pieces at all.

**Why 1.54.1**: one fix to a startup warning and a scratch-directory leak. No config key, field or plugin behaviour changes. A patch bump per SemVer.

## [1.54.0] - 2026-10-07

A release name can be wrong in two directions. The one everybody notices is a name claiming more than the release is, and `probe` already caught that. This release is mostly about the other one — a name claiming *less*, which nobody notices, because the release is refused and never looked at again.

### Added

- **`pipeliner probe`** ([#532](https://github.com/brunoga/pipeliner/pull/532)) reads one release's container from two pieces of its torrent, outside a pipeline. `quality` reports what a release *says* it is; this reports what it *is*. It runs the processor's own code path and prints the `probe_*` fields exactly as the processor stamps them, so what you see is what a `condition` rule would see, followed by what the sample cost — on a private tracker those bytes count against a ratio and each probe is an announce. Takes a `.torrent` URL or a local file; `-json` for scripting. Exit code is 0 when the probe ran and **2 when it could not**, because an unreachable swarm is not a verdict on the release and conflating "could not tell" with "not what it claimed" is the mistake the tool exists to prevent.

- **`Format3DUnspecified`: a bare `3D` states no layout** ([#533](https://github.com/brunoga/pipeliner/pull/533)). A name carrying `3D` and no SBS/OU/MVC marker fell into the same branch as an explicit `HSBS` and became `Format3DHalf` — an inference from silence, and the worst-placed one available, since the release is then refused by any `bd3d` or `3dfull` gate and never reconsidered. Searching the indexer for *Pacific Rim: Uprising* returns ten releases: that gate refused nine and admitted two, and **both it admitted had zero seeders**. Among the nine was `Pacific Rim Uprising 2018 3D BluRay 1080p AVC Atmos TrueHD7 1 MTeam` — 49 GB, 14 seeders — which `pipeliner probe` shows is a genuine MVC disc, the only live release of the ten, for 10.1 MiB and 6.4 seconds. The new value **ranks with Half**, so "nobody said" can neither win nor lose an upgrade against "they said half", and it is appended rather than inserted because `Format3D` is persisted in every tracker record *and* is the first dimension compared between two 3D releases. Marker precedence is handled structurally rather than by rank, because rank cannot do both jobs: the scan takes the best *explicit* marker and falls back to Unspecified only when there was none, which also makes it order-independent — `IMAX 3D FSBS` is Full because FSBS said so, whichever token comes first. The existing disc promotions are unaffected: they are gated on rank above Conv, so `3D COMPLETE BLURAY` and a bare-3D remux still become BD3D on the disc evidence in their names.

- **`video_3d_layout`** ([#533](https://github.com/brunoga/pipeliner/pull/533)) — the layout the *name* states: `mvc`, `full`, `half`, `conv`, or `unspecified`. It shares `probe_3d_layout`'s vocabulary, so a rule can compare what a name claims against what the disc reports, and `route()` has something legible to split on.

- **`probe` gives up on a dead swarm, and can probe several at once** ([#534](https://github.com/brunoga/pipeliner/pull/534)). A live run spent 6m0.2s of a 6m7.2s node inside `probe`, all of it waiting: three entries each burning the full two-minute budget without receiving a byte, while a probe against a healthy swarm in the same session finished in 6.4 seconds. That case is common rather than rare, because a tracker scrape reports seeders that may be long gone — `torrent_alive` passed all three on a scrape claiming two seeds each. `no_peer_timeout` (default `30s`) ends a probe once nothing has connected **and** nothing has arrived; both conditions deliberately, so a slow but connected swarm keeps its full budget. Such an entry now carries **`probe_unreachable`**, which says something narrower and more actionable than `probe_ok` false: the full download would not have gone any better either — a liveness verdict no scrape can give. `parallel` (default `1`) probes several entries at once; the default stays serial because a *successful* probe pulls 20–25 MiB and several at once is the burst a private tracker notices, but a *failed* probe transfers nothing, so serialising buys nothing in exactly the case that is slowest.

### Changed

- **Pushing an item no longer needs two names** ([#531](https://github.com/brunoga/pipeliner/pull/531)). The queue was never independent information — it is the `queue` config of the pipeline's `webhook` source — so `POST /api/ingest?pipeline=<name>` is now enough and the response reports which queue it used. `/api/ingest/<queue>` still works for pushers that only know a queue. Requiring both only created a second thing to get wrong, and getting it wrong looked like success: a queue the named pipeline does not drain queued the items where nothing would read them while still reporting them queued and the pipeline triggered, and a pipeline that is not the one with the webhook queued them correctly and then ran nothing — which an on-demand pipeline has no schedule to catch later. The pair is now checked rather than trusted, and a pipeline with two or more webhook sources is left legal but must name its queue, with the config validator warning about it at load time. Two paths stay deliberately permissive, because strictness there would break working setups rather than catch mistakes: a push naming only an undrained queue is still accepted but returns a `warning` field, and a push arriving before the first task list is loaded is taken as given. `examples/request-movie` is renamed **`examples/enqueue`** — it never only sent movies, and what it does is enqueue a title to a pipeline.

- **`configs/3d-mvc-harvest.star` splits on how much the name told us** ([#535](https://github.com/brunoga/pipeliner/pull/535)). `route()` on `video_3d_layout` gives three lanes that differ in exactly one thing: what an empty probe means. In `asserted` the name claimed MVC, so the probe may only **veto** — an unreachable swarm leaves the claim standing, because losing a release for want of two pieces is worse than trusting the name, which is all the pipeline did before. In `ambiguous` nothing claimed MVC, so the probe must **vouch**; silence is not permission. `frame` rejects explicitly stated half and full side-by-side, which an ordinary decoder plays and which is therefore not source material — named as a port rather than left to fall off them, since unmatched entries log a warning each. The quality gate ahead of the route loosens from `bd3d` to `3d-half+` so unstated layouts reach it at all. Budgets are per lane — 3 a night asserted, 1 ambiguous — because the second is speculative and must not eat the night's downloads, and that lane sorts by size as *triage rather than a verdict*: a 1080p half-SBS encode is 14–18 GB and a full disc about 45, so size picks what is worth one probe and the probe says what it is. A final `dedup` after the join keeps one copy of a film that appeared in both lanes.

**Why 1.54.0**: four new capabilities and one reinterpretation, all additive. `Format3DUnspecified` is appended and ranks with Half, so no tracker record changes meaning; the ingest endpoint keeps its old form working; `parallel` and `no_peer_timeout` default to the previous behaviour or to a bound that only fires where there was provably nothing to wait for. The one behaviour change users will see is that a bare `3D` no longer satisfies a `3d-half` spec by accident — it is now `unspecified`, which `bd3d` and `3dfull` refuse until a probe says otherwise. A minor bump per SemVer.

## [1.53.0] - 2026-10-06

A release name borrows freely from the disc it came from, and the source ladder was taking it at its word.

### Added

- **A re-encode ranks below the disc it was made from** ([#528](https://github.com/brunoga/pipeliner/pull/528)). `COMPLETE BLURAY ... FULL-SBS RE-ENCODE` read as a plain `BluRay` and won comparisons it should have lost; `RE-ENCODE` means a lossy second pass over material that was already encoded, which is not the disc. `SourceReEncode` takes its ladder position from a new `sourceRank` map — below `BluRay`, above the web tiers, since the material underneath still came off a disc. The value is **appended** to the enumeration rather than inserted where it belongs, because `Source` is persisted in every tracker record, grab record and download-log entry and an upgrade decision compares a stored value against a freshly parsed one: inserting a rung mid-ladder would have renumbered `BluRay` and `Remux` and made every disc rip already on disk read one rung low, which is exactly the 1.49.0 regression and its ~450 bogus re-downloads. `Better` and the spec bounds compare through `rank()` and never the raw value, an unrecognised value ranks as unknown so it cannot win by accident, and a test pins every stored number. This direction cannot cause a download: it only ever lowers a fresh candidate's rank, so no stored record can be beaten by something that did not already beat it. It also closes a 3D gap — the demotion runs before the Format3D rules, which promote a `COMPLETE BLURAY` or a bare-3D remux to BD3D on the reasoning that neither re-encodes, so a re-encode carrying no side-by-side marker was still being claimed as an MVC disc even after 1.50.1 closed the SBS case. A bare `ENCODE` is deliberately not matched, since every BluRay rip is an encode, and an explicit `UNTOUCHED` blocks the demotion so a release describing what it did and did not re-compress keeps the disc tier.

### Changed

- **A complete, untouched disc sits on the remux rung** ([#528](https://github.com/brunoga/pipeliner/pull/528)). A complete disc rip *is* the disc, and so is a stream copied off it untouched: both are lossless, where `SourceBluRay` is the tier for a lossy encode *made from* a disc. Reading a complete rip as `BluRay` understated it and lost it to any remux of the same film, so `COMPLETE BLURAY` (the tokens adjacent, either order, and the BD25/50/66/100 spellings) and `UNTOUCHED` now promote to `SourceRemux` — the same streams at the same losslessness, the disc merely also carrying the menus and extras a remux drops. Three things bound it: it runs after the demotion, so a `COMPLETE BLURAY ... RE-ENCODE` is no longer at the disc tier by the time this is reached and is not promoted; a frame-compatible marker blocks it, because an SBS/OU layout exists only as a re-encode; and the two label words must still be adjacent, so a film whose own title contains the word — *A Complete Unknown* — is untouched by it. The BD3D inference is unaffected, since a promoted release satisfies the remux rule instead of the complete-disc one. **This direction can cause downloads, and they are genuine upgrades rather than spurious ones:** lossless really does beat lossy, and 257 of 636 records in the shared movie tracker plus 7 of 17 in `movies:3d-mvc-harvest` sit at the BluRay tier, so any of those films with a complete-disc release available now reads as an upgrade. No migration can soften it — `Quality` stores six enum dimensions and no release name, and the download log keeps only the normalised title, so nothing on disk can be re-parsed into the new tier. Frame-compatible markers were considered as a demotion trigger too and left alone: `Source` is compared before `Codec`, so demoting side-by-side releases would block legitimate codec and audio upgrades between two of them, while Format3D already decides SBS against a real MVC disc.

**Why 1.53.0**: one new source rung, appended so no stored record changes meaning, and two parsing rules that reinterpret release names the ladder was reading wrongly. No config key changes and no spec string means anything different — `bluray+` still accepts a BluRay rip and now rejects a re-encode, which is the point. A minor bump per SemVer.

## [1.52.0] - 2026-10-06

A release name is not evidence, and until now every gate in a pipeline took it at its word. `probe` reads the container instead — from a sample of the torrent, before the torrent is downloaded.

### Added

- **The `probe` processor** ([#526](https://github.com/brunoga/pipeliner/pull/526)) reports what a release's own container says about itself, read from two pieces of its torrent. `COMPLETE BLURAY FULL-SBS` is a side-by-side re-encode rather than the MVC disc it claims, `2160p` is sometimes a 6 Mbps upscale, and `DDP Atmos` is lossy where `TrueHD` is not — the container states the truth, and the part of it that does so is small and predictably placed. A Blu-ray image keeps its UDF directory at the front and its BDMV metadata — playlists, clip info — at the **end**, with the interleaved stream filling everything between; a Matroska file names its tracks in its first kilobytes. So the plugin fetches the torrent's first and last piece, hands them to the pure-Go container readers in [brunoga/mvc](https://github.com/brunoga/mvc), and stamps what came back. Measured against a live 40.56 GiB disc on the real tracker: **2 pieces, 27.2 MiB, 0.066% of the torrent, 9.2 seconds** — yielding the exact runtime, the MVC dependent view, the base-view eye, 1920x1080 H.264, TrueHD 7.1 at 8391 kbps and five subtitle tracks. It reports rather than decides, so one node serves a pipeline hunting MVC discs and one hunting 2D films equally: `probe_is_3d` is explicit in both directions, false meaning the container states it is 2D, and a `condition` rule downstream does the deciding. Fifteen `probe_*` fields are set, all `MayProduce` — a probe can fail and a container can decline to state a thing, and leaving a field unset rather than zero lets a condition tell "it says 0" from "it did not say". The cost is stated rather than hidden: one piece is the smallest range BitTorrent can serve and these torrents use 16-32 MiB pieces, so on a private tracker those bytes count against a ratio and each probe is an announce. Entries are therefore probed one at a time rather than bursting at several swarms, `probe_pieces` and `probe_bytes` record what was spent, nothing reaches the download client, and the sample lives in a temporary directory removed at shutdown. A release whose probe could not run keeps `probe_ok` false and is otherwise untouched, because an unreachable swarm is not evidence of anything; `require=True` rejects those instead.

- **`internal/torrentpeek`**, the reader `probe` rests on ([#526](https://github.com/brunoga/pipeliner/pull/526)). It serves only pieces that have been fetched and **fails, naming the offset**, for anything else — never zeros, which a parser can mistake for a real structure, and never blocking on the network. That error is what lets the fetch loop work: the prober reports the first byte it could not read, the loop turns it into a piece index, fetches that piece and retries, capped by `max_pieces` (default 6). Not belt and braces — a disc with hundreds of playlists, which Disney titles routinely have, spills its metadata past the last 16 MiB piece, so assuming two pieces fails on real discs. Of ten discs measured, nine needed two pieces and one needed three; with 32 MiB pieces all ten needed two. A **parse** failure is final and is not retried, since fetching more of an image will not improve bytes that are already present.

### Changed

- **`configs/3d-mvc-harvest.star` asks the disc instead of trusting the name** ([#526](https://github.com/brunoga/pipeliner/pull/526)). A `probe` node sits after `torrent_alive` — last of the gates, because it is the only one that costs bandwidth, and after that filter in particular because a probe needs a seeder and it has already established there is one — followed by a `condition` that rejects anything whose playlist does not carry an MVC dependent view. The guard is written `probe_ok == true and probe_3d_layout != "mvc"` so a release whose probe could not run is left for the next run rather than discarded.

**Why 1.52.0**: one new processor and one new internal package, both additive. No existing config key changes meaning and no pipeline behaves differently until a `probe` node is added to it. A minor bump per SemVer.

## [1.51.0] - 2026-10-06

A pipeline that collects source material rather than library copies can now keep its own download history, which is what lets the 3D harvest take every MVC disc it finds without blocking the pipelines that want a playable copy.

### Added

- **`local=True` on the `movies` filter** ([#524](https://github.com/brunoga/pipeliner/pull/524)) tracks a pipeline's downloads in its own bucket, `movies:<task>`, instead of the shared movie tracker. Sharing is the right default — pipelines that feed one library should all know what the others downloaded — but it is wrong for a pipeline collecting something that is not a library copy. The 3D harvest pipelines fetch MVC Blu-ray discs as *source material* to convert locally into side-by-side, and their records land under the same `(title, year, 3D)` key the side-by-side pipelines use. BD3D outranks every frame-compatible format, so harvesting a film's disc made a later full-SBS release read as a downgrade and the pipeline that wanted a playable copy never got one — for every title the harvest touched, which is what made harvesting broadly impossible. The bucket is resolved from the task name at run time, exactly as the `seen` filter already does, so one node definition used by two tasks keeps two histories. Three things follow the bucket so the isolation is real: the torrent sinks stamp it on their grab record, so `mark_failed` rolls back the tracker that actually holds the record (an empty value means the shared tracker, which is where every record lived before the field existed); the `retry_cooldown` hold is keyed by it, so a dead grab in one pipeline no longer holds the title in another; and the database tab classifies `movies:<task>` as a tracker. The Plex reconcile tool and `pipeliner tracker mark-movie`/`forget-movie` still read the shared bucket only, which is correct for a harvest pipeline — its records describe staged disc images, not library items, so reconciling them against a movie library would report every one as missing. Since the library pipelines no longer see what a local pipeline collected, gate them on disk truth with the [`library`](https://github.com/brunoga/pipeliner/tree/main/plugins/processor/filter/library) filter instead, which also catches the converted output once it lands.

### Changed

- **`configs/3d-mvc-harvest.star` sweeps the indexer instead of only hunting watchlist titles** ([#524](https://github.com/brunoga/pipeliner/pull/524)). The sample previously found releases only for titles the watchlist supplied, because `discover` searches by title; the `movies` node was never list-filtered. It now merges five passive `jackett` feed inputs — `MVC`, `BD25`, `BD50`, `BD66`, `BD100` — alongside the watchlist branch. One input per token because Torznab has no OR operator: `MVC|BD50` returns nothing and `MVC OR BD50` ANDs the terms including the literal "OR", and each query is capped at 100 results by the indexer whatever `limit` says. The two kinds of branch answer different questions, so both are kept — the watchlist branch hunts named titles and can reach a release that scrolled out of the feed long ago, the feed branches sweep for whatever is new. `MVC` is the broad net, since a native disc rip is often named "3D Bluray MVC" with no BDxx token; it is also by far the noisiest, because most things tagged MVC are 2D-to-3D conversions, but those parse as 3D-Conv and the existing `spec="bd3d"` gate drops them, so the cost is feed slots rather than downloads.

**Why 1.51.0**: one new config key and a rewritten sample. Nothing existing changes meaning — `local` defaults to false, so every pipeline keeps the shared tracker until told otherwise, and the grab-record and cooldown-key changes treat an absent value as the shared tracker. A minor bump per SemVer.

## [1.50.1] - 2026-10-06

A regression in 1.49.0 re-downloaded films and episodes that were already in the library, and the mechanism that was supposed to keep side-by-side encodes out of the MVC pipeline had two holes.

### Fixed

- **1.49.0 renumbered a persisted enum and re-downloaded the library** ([#522](https://github.com/brunoga/pipeliner/pull/522)). Adding the DD+ Atmos rung inserted it *between* DTS and TrueHD, which renumbered TrueHD 5→6 and Atmos 6→7. `Audio` is persisted as an integer in every tracker record, grab record and download-log entry, and an upgrade decision compares a stored value against a freshly parsed one — so the insertion silently redefined every record already on disk. A record written for a "Dolby Atmos" release held 6; after the change a fresh parse of the same release yields 7, so it read as a quality upgrade and the film was downloaded again. 269 of 634 movie records and 182 of 766 episode records were primed for exactly that, and the first scheduled runs after the deploy logged 29 such accepts, grabbing six films — three of them Blu-ray 3D discs totalling around 120 GB. Stored records also displayed wrong, since the name table is indexed by the same value: an old Atmos rendered as "TrueHD". The records' own `prev` field, added in the same release, is what made the cause legible — The Lion King held `Audio=7` with `prev Audio=6`, the same release both times. New audio formats now go on the **end** of the enumeration whatever their quality, with a separate rank deciding where each sits in the ladder; comparisons go through that rank and never through the raw value, and an unrecognised value (a record from a newer build) ranks as unknown rather than as its integer so it cannot win by accident. The DD+ Atmos semantics from 1.49.0 are unchanged — only the encoding is. A test pins every stored value so this cannot recur without a deliberate migration. Records written during the 1.49.0/1.50.0 window carry the interim numbering and are not corrected automatically: nothing on a record says which numbering it used, so a blanket migration would corrupt the ~450 correct records to repair a dozen.
- **`COMPLETE BluRay` promoted side-by-side encodes to BD3D** ([#522](https://github.com/brunoga/pipeliner/pull/522)), which routed them into the MVC-only pipeline and hid them from the pipelines that wanted them. Two causes. The rule was missing the frame-compatible guard that the remux rule immediately below it carries and documents as load-bearing, for exactly this reason: an explicit SBS/OU marker says the release packs both views into one frame, which *is* a re-encode, so it cannot also be the disc's MVC stream — `3D COMPLETE BLURAY FULL-SBS` claimed an MVC disc for a release any decoder can play. And the label was matched as a bare `COMPLETE` anywhere in the name, so a film whose own title contains the word was promoted on the strength of its title; *A Complete Unknown 2024 3D FSBS BluRay* read as BD3D. The two label words must now be adjacent, which is how the scene writes it, in either order and including the BD25/50/66/100 spellings. Real disc rips are unaffected, and an explicit BD3D/MVC marker never depended on this rule.

**Why 1.50.1**: two fixes, no new options and no config key changed. The audio encoding change restores the comparison semantics 1.49.0 was supposed to have, and the BD3D change narrows an inference that was firing on releases it was never meant to cover — both corrections rather than reinterpretations. A patch bump per SemVer.

## [1.50.0] - 2026-10-05

The episode half of 1.49.0. The series tracker has the same shape as the movies one, so two of the five re-download causes applied to it unchanged — and looking at them turned up that the key-stability bug is live for episodes too, where it does more damage.

### Added

- **`series` holds an episode after a failed grab** ([#520](https://github.com/brunoga/pipeliner/pull/520)) for `retry_cooldown`, default `6h`, matching the `movies` key added in 1.49.0. Un-tracking a dead grab so a *different* release can be tried is right; doing it on every scheduled run burns through the indexer's whole listing for that episode in a few hours, downloading and deleting data each time. The hold is keyed by `(show, episode)`, so holding one episode never holds its neighbours, and the rejection is per-run and uncommitted so the episode is simply re-evaluated next run. `0` restores the old behaviour.

### Changed

- **Un-tracking a failed episode grab is a rollback, not a delete** ([#520](https://github.com/brunoga/pipeliner/pull/520)), the counterpart of the movies change in 1.49.0. The series tracker keeps one record per episode and each download overwrites it, so deleting the record also erased the memory of whatever was downloaded before — and the next run re-downloaded with no quality floor to compare against, able to land something worse than the copy on disk. Each download now carries the record it replaced, and a failed grab restores it; the record is deleted only when that grab is the only one on record, and left alone when it describes a *later* download. A double episode is stored as three records — the combined id plus one per part — so the rollback moves all three together, deciding on the combined one: rolling back only that would leave the episode half-tracked, with the part records still claiming a download that was undone.

### Fixed

- **The series tracker was keyed on an episode the decision never used** ([#520](https://github.com/brunoga/pipeliner/pull/520)). The record is written in the commit phase, which runs after every sink — and `metainfo_tvdb` re-parses the release name and overwrites `series_episode_id`, `series_season` and `series_episode` with whatever its own parse yields, while sitting *downstream* of both the `series` and `premiere` filters in a normal pipeline. Reading those fields at commit keyed the record to a different episode than the decision was about, and the damage is two-sided — worse than the movies version of the same bug: the episode actually grabbed stays untracked and is downloaded again on the next run, *and* a record appears against an episode nobody grabbed, which then blocks that episode from ever being fetched. A double episode is the easy way in (the filter decides on `S01E01E02`, a single-episode re-parse commits `S01E01`), but any disagreement between the two parses does it. The episode id and the numbers the part-marking needs are now stamped on the entry beside the already-stamped show name and read back on commit, so the write and the read always agree.

### Removed

- `mvc2sbs` and its `internal/mvc` library, the Blu-ray 3D conversion tool, have moved to their own repository, [brunoga/mvc](https://github.com/brunoga/mvc), as `mvctools` — where they decode with that repository's pure-Go MVC decoder instead of an external edge264. The sample configs and the `exec` sink docs now point at `mvctools` and the `ghcr.io/brunoga/mvctools` image; the pipeliner release no longer ships a second binary or a second Docker image.

**Why 1.50.0**: one new config key and two fixes, plus a tool leaving the repository. Nothing in the server changes meaning — `retry_cooldown` defaults to a non-zero hold, which is a behaviour change in the sense that an episode whose grab just failed now waits, but that is the defect being fixed rather than a reinterpretation of anything configured. The removal is of a separate binary that was never part of the pipeliner daemon, so no pipeline or config loses a capability. A minor bump per SemVer.

## [1.49.0] - 2026-10-05

Movies that were already in the library were being downloaded again, and not as upgrades. There was no single cause — five independent ones were found, each sufficient on its own, and the paths that cause a re-download were all silent about it.

### Added

- **`library` can be scoped to named server libraries** ([#517](https://github.com/brunoga/pipeliner/pull/517)) with `sections=[…]` or `exclude_sections=[…]`. The index keys movies on title and year with no record of which library an item came from, so every movie library on a server was pooled into one answer. That is wrong as soon as a server holds more than one: with `Movies` and `3D Movies` both present, a film owned *only* in 3D made the filter reject a 2D release of it. Matching is case-insensitive, the two keys are mutually exclusive, and both require a `plex` or `jellyfin` backend — the filesystem backend already selects content through `paths`, so a section filter there would do nothing and is now a config error. Plex already walked its sections and only had to carry the name through; the Jellyfin client issued one flat recursive sweep with no way to attribute an item, so it now lists the server's libraries and queries each one. A server that will not answer that leaves the name empty, and the filter then warns and indexes everything, because matching nothing would wave every duplicate through and there is no safe way to guess.
- **`movies` holds a title after a failed grab** ([#517](https://github.com/brunoga/pipeliner/pull/517)) for `retry_cooldown`, default `6h`. Un-tracking a dead grab so a *different* release can be tried is right; doing it on every scheduled run is not. A film whose releases are all dead burned through the indexer's whole listing for that title at the pipeline's own cadence — seven grabs in seven consecutive hourly runs, each downloading and then deleting its data. `mark_failed` records the un-track and the filter rejects the title while the window runs; the rejection is per-run and uncommitted, so the title is simply re-evaluated next run. `0` restores the old behaviour.

### Changed

- **Atmos is ranked by its carrier, not by the word** ([#517](https://github.com/brunoga/pipeliner/pull/517)). Atmos is an object layer, not a codec: it rides either on lossy Dolby Digital Plus (E-AC-3 with JOC, typically 384–768 kbps over a 5.1 core) or on lossless TrueHD. There was a single Atmos rung above TrueHD and the `atmos` pattern was tested first, so anything merely naming Atmos outranked TrueHD — putting a lossy DD+ Atmos 5.1 track above a lossless TrueHD 7.1 one. That is the cause behind the case that prompted all of this: a 19 GB `DDP Atmos 5 1` encode read as an upgrade over the 29.5 GB `TrueHD 7 1` copy already in the library, at identical resolution, source, codec and colour range, and replaced it. `DD+ Atmos` now has its own rung between DTS and TrueHD; a release naming the lossy carrier is graded there, one naming TrueHD in either token order keeps the top rank, and a bare `Atmos` also keeps the top rank because the UHD BluRay releases spelled that way are virtually always TrueHD Atmos. **Two consequences:** an exact spec of `atmos` no longer matches a DD+ Atmos release — `ddp-atmos+` is the floor form, and `ddp-atmos`, `dd-atmos`, `eac3-atmos` and `truehd-atmos` are the new spec tokens — and tracker records written before this store the old grading, so the first comparison against one may differ from what it would be today.
- **Un-tracking a failed movie grab is a rollback, not a delete** ([#517](https://github.com/brunoga/pipeliner/pull/517)). The movies tracker holds one record per film and each download overwrites it, so deleting the record also erased the memory of whatever was downloaded before — and the next run re-downloaded with no quality floor to compare against, frequently landing something worse than the copy on disk. Seen as Dolby Vision re-grabbed as HDR10, and HDR10 re-grabbed as SDR. Each download now carries the record it replaced, and a failed grab restores it; the record is deleted only when that grab is the only one on record, and left alone when it describes a *later* download than the one that died. Staleness is judged on the quality now stored on the grab record at add time.
- **Every path that un-tracks content says so** ([#517](https://github.com/brunoga/pipeliner/pull/517)). `POST /api/tools/plex/forget` requires `apply: true`; without it the call is a dry run that reports exactly which records would go, so asking what would be forgotten no longer forgets it. Each deletion is logged with the record it removed, as are the DB browser's entry delete, bucket clear and series-show delete when they touch a tracker bucket, and `pipeliner tracker forget-*` prints a record's quality and download date before dropping it. This was not cosmetic: seventeen films were found grabbed, logged, and holding no tracker record, and a record deleted without a trace is indistinguishable from one that was never written.

### Fixed

- **The movies tracker was keyed on a year the decision never used** ([#517](https://github.com/brunoga/pipeliner/pull/517)). The record is written in the commit phase, which runs after every sink — and the external-metadata plugins overwrite `video_year` with the year of whichever title they matched, while normally sitting *downstream* of the `movies` filter. Re-reading `video_year` there stored the record under a key no later run would look up: a release of *Aladdin 2019* enriched against the 1992 animated film was recorded as `aladdin|1992`, so every subsequent run saw an untracked film and downloaded it again, forever. Three such records existed in production. The year and 3D flag used for the upgrade decision are now stamped on the entry beside the already-stamped matched title and read back on commit, so the write and the read always agree. Grab records take the same key, which also fixes failed-grab recovery un-tracking nothing.
- **A torrent that already completed is never a failed grab** ([#517](https://github.com/brunoga/pipeliner/pull/517)). The guard existed but sat after the errored branch, so a finished torrent that later errored was still classified dead — and both janitor sinks then did damage: `torrent_control` with `remove_with_data` deleted the finished download, and `mark_failed` un-tracked a film already in the library, which re-downloaded it on the next run. A complete torrent errors for reasons that say nothing about the download: `move_completed_path` moved the files out from under the client, the tracker went away, seeding hit an I/O error. The check now runs first. An errored torrent that never finished is still a failed grab.

**Why 1.49.0**: two new config keys and five fixes, no removals and nothing renamed. The audio-ladder change does alter what existing configs mean — an exact `atmos` spec stops matching DD+ Atmos, and quality comparisons involving such releases change outcome — which is the one thing here that is not backwards compatible in effect. It is a correction of a mis-ranking rather than a redesign, no config fails to load because of it, and the tokens for the new rung are additive, so a minor bump per SemVer with the consequence called out above rather than a major one.

## [1.48.0] - 2026-10-04

`mvc2sbs` can carry the disc's own video out untouched, keep fewer tracks, and no longer turns away a layout it can perfectly well produce.

### Added

- **`--remux` copies the disc's MVC video with no re-encoding** ([#515](https://github.com/brunoga/pipeliner/pull/515)). The video passes through bit for bit and only the filtered-out tracks are lost, so on a player that decodes MVC this is the option with no generation loss at all. It is the demux description without the demux — the same track references pointed at an output file — so one tsMuxeR pass does it with nothing decoded, stacked, encoded or written in between. The output is an MPEG-2 transport stream, since MVC has no home in Matroska that players agree on; a `.mkv` is refused by name rather than produced and found unplayable, and so are the settings that describe the convert path, because a copy of the disc's video cannot honour a rescale or an eye swap. Measured on a real disc rather than estimated: a 31.3 GiB image with eight audio and ten subtitle tracks remuxes to 24.21 GiB keeping one English TrueHD and three subtitles, against 9.09 GiB for the side-by-side HEVC conversion of the same disc. The MVC video is most of a 3D Blu-ray, so this is for quality, not for space — the obvious assumption is the wrong way round, and the README says so.
- **`--keep-fallback` keeps the lossy core embedded in a lossless track** ([#515](https://github.com/brunoga/pipeliner/pull/515)) — the AC-3 inside TrueHD, the DTS inside DTS-HD — instead of dropping it, tagged with the same language as the track it accompanies. The tagging is the point: an unidentified track beside the one a player was told about is the defect that path exists to avoid, and that applies to a core kept on purpose as much as to one kept by accident.
- **The output declares its stereo layout** ([#514](https://github.com/brunoga/pipeliner/pull/514)) in the Matroska `StereoMode` element, so a player need not infer 3D from the filename or be told by hand. This decides whether the resolution a conversion spends hours preserving reaches the screen: full per-eye resolution needs HDMI frame packing, which carries two complete 1920x1080 frames, and the side-by-side HDMI format cannot — it squeezes both eyes into one 1920x1080 frame, so each eye is 960 columns stretched back out whatever the file held. Kodi and CoreELEC read the flag and can then emit frame-packed 3D, making a full-SBS file a 1:1 pixel map to the panel. The eye order is a constant rather than a setting, because the decoder emits base-view-left and a disc marking its base view as the right eye is corrected before the mux, or refused.

### Changed

- **Half-SBS and the eye swap now work with software encoding** ([#515](https://github.com/brunoga/pipeliner/pull/515)). Both are filters on the stacked frame and neither x264 nor x265 can filter, so asking for one with `--encoder software` used to be refused. The refusal was unnecessary: ffmpeg builds the same encoder libraries, so filtered software encoding runs through `libx264` or `libx265`, with `--crf` and `--preset` passed straight to them. Unfiltered software encoding still drives the standalone binary — fewer moving parts, and it works on a machine that has x264 but no ffmpeg. `--check` follows the same rule, and because having ffmpeg is not having libx265, that path now gets the same one-frame trial encode the hardware encoders already did.

### Fixed

- **A conversion asked for one audio track produced two** ([#512](https://github.com/brunoga/pipeliner/pull/512), released in 1.47.1 and listed here for completeness).

**Why 1.48.0**: a new output mode and two new options, plus a layout that used to be refused and now works. Nothing existing changes meaning — a conversion with no new flags behaves as it did, save for the stereo flag it should always have carried. A minor bump per SemVer.

## [1.47.1] - 2026-10-03

### Fixed

- **A conversion asked for one audio track produced two** ([#512](https://github.com/brunoga/pipeliner/pull/512)): the one it was told about, and an AC-3 track with no language at all. A Blu-ray TrueHD stream carries an embedded AC-3 core for players that cannot decode TrueHD, and tsMuxeR writes the pair as a single file — named `.ac3+thd` — which mkvmerge then presents as two tracks. Passing it through whole put a track in the output that the disc never listed and the probe never promised, and tagging only the first track left that one unidentified beside its companion. DTS-HD carries a plain DTS core the same way. Each demuxed file is now identified before the mux and only the track the disc listed is kept, so the output holds one track per disc track and the probe's count matches the file. The primary is matched on codec rather than position, because the two tools spell codecs differently — tsMuxeR says `TRUE-HD` where mkvmerge says `TrueHD Atmos` — and the primary is not promised to come first: the file observed on a real disc is physically AC-3 then TrueHD while mkvmerge reports TrueHD first. An unrecognised codec falls back to the first track, a single-track file is passed exactly as before, and a failure to identify leaves the file whole rather than failing the conversion. Dropped cores are reported, so a track leaving the output is never silent.

**Why 1.47.1**: one fix to what lands in the output, no new options and no behaviour change for a source whose tracks demux one-to-one — a patch bump per SemVer.

## [1.47.0] - 2026-10-03

`mvc2sbs` can carry fewer tracks, pick the best one on its own, and say which it picked.

### Added

- **Track filters on `mvc2sbs`** ([#510](https://github.com/brunoga/pipeliner/pull/510)): `--audio-lang`, `--audio-codec`, `--subs-lang` and `--subs-codec` narrow which tracks reach the output. This matters more than it sounds, because lossless audio dominates a well-compressed conversion. Measured on a real disc out of this toolchain: a 12.8 GiB output whose video was 2.5 GiB and whose single TrueHD Atmos 7.1 track was 6.6 GiB, more than twice the picture. Keeping one audio track and one subtitle saves around 30% of the file at no cost to the picture. Language and codec are both required when both are given, so the pair names one track rather than the union of two sets. Codecs match as a case-insensitive substring of the stream ID and the human type together, because a disc's spelling varies and nobody should have to know whether tsMuxeR said `A_DTS` or `DTS-HD Master Audio`. The language `und` matches a track the disc left untagged, which is how an untagged commentary is selected and why an English filter does not sweep untagged tracks in. A filter matching nothing is an error, reported with what the disc does have before any work is done: carrying every track on would defeat the request, and dropping all audio would yield a film nobody can watch, discovered hours later. Filtering happens before the demux, so a narrowed selection also means fewer tracks to extract and less scratch space.
- **`--audio-best`** ([#510](https://github.com/brunoga/pipeliner/pull/510)) keeps the highest-quality track of those matching, which is what is wanted when the pipeline meets discs nobody has looked at and so cannot name a codec for. It composes with the language filter, so it means the best *English* track rather than the best track if it happens to be English. The ranking is lossless first, then channels, then bitrate, then the disc's own order: channels outrank bitrate because a 7.1 track is what a 7.1 system is for and a fatter 5.1 mix cannot supply the two channels it lacks, and the fall-back to track order makes the choice deterministic. The chosen track is logged, since the decision is made on the operator's behalf.
- **`--name-audio-codec`** ([#510](https://github.com/brunoga/pipeliner/pull/510)) appends the kept codec to the output name, so a TrueHD rip can be told from a DTS one later. It renames after the conversion rather than deciding up front, because the codec is not known until the source has been probed and probing a disc image twice to settle a filename would cost as much as the conversion's first stage.
- **`--list`** ([#510](https://github.com/brunoga/pipeliner/pull/510)) prints a source's tracks, with the track number, kind, language, codec and info, so the filters can be chosen without guessing. For a disc image it reads the image, since tsMuxeR cannot describe a source without a playlist extracted first; the flag help and the README both say to pass `--temp`.
- **Language aliases for the codes discs actually use** ([#510](https://github.com/brunoga/pipeliner/pull/510)). A Blu-ray cannot say Brazilian Portuguese in ISO-639-2 — there is only `por` — so authoring tools emit `por`, or the non-standard `pob` or `ptb`, and asking for `pt-br` meant knowing which. Every spelling now resolves to the same set, as do the bibliographic and terminological pairs sources disagree about (`fra`/`fre`, `deu`/`ger`, `zho`/`chi`). A code with no alias entry still matches itself.

### Fixed

- **`mvc2sbs` output had no track languages at all** ([#510](https://github.com/brunoga/pipeliner/pull/510)), so a player faced with six audio tracks had no way to tell which was English. The information was never missing: tsMuxeR reports it, the parser kept it on the track, and the demux meta asked for it. It was dropped at the last step, where the list of demuxed files kept only paths and discarded the tracks they came from, so `mkvmerge` ran with no `--language` flags. Each input is now tagged. A track the disc gave no language for is passed untagged rather than guessed at: an absent tag already means undetermined in Matroska, and claiming a language the disc never stated would be worse than saying nothing.
- **The README claimed languages were preserved** ([#510](https://github.com/brunoga/pipeliner/pull/510)). They were not, until the above; the sentence now describes what actually happens.

**Why 1.47.0**: new flags and a fix to what lands in the output, all additive — a conversion with no filters behaves as before, save that its tracks are now correctly tagged. A minor bump per SemVer.

## [1.46.1] - 2026-10-03

### Fixed

- **`mvc2sbs` reported `dev` for every go-installed copy** ([#508](https://github.com/brunoga/pipeliner/pull/508)), leaving no way to tell what was running. A release build was never affected — `Dockerfile.mvc2sbs` passes `-ldflags="-X main.version=${VERSION}"`, so the published image has always been right — but `go install .../cmd/mvc2sbs@v1.46.0` passes no ldflags, and unlike `pipeliner` it had no fallback to the module version the Go toolchain embeds. Both binaries now resolve their version through one place, so a `go install` of a tagged version reports that tag. A plain `go build` from a working tree reports what the toolchain derives from VCS, such as `v1.46.0+dirty`, which says more than a placeholder; only when there is no version to derive — `-buildvcs=false`, or a build outside a repository — does the placeholder stand.

**Why 1.46.1**: one user-visible fix to what a binary prints, with no behaviour change and nothing added or removed — a patch bump per SemVer.

## [1.46.0] - 2026-10-02

The filesystem source can hold a delivery back until it has finished arriving, which is what makes it usable as a watch folder.

### Added

- **`stable_for` on `filesystem`** ([#506](https://github.com/brunoga/pipeliner/pull/506)), which withholds a delivery until its contents have been observed unchanged for that long. A watch folder was already expressible — the source emits an entry per file, `seen` drops the ones already handled, and because `seen` commits only after the sinks confirm, a file whose processing failed is retried rather than lost — but nothing stopped a file being handed downstream while it was still being written. That is only partly self-correcting: a tool that fails on a truncated input fails the entry and the file is retried, but a truncated disc image whose playlist still parses can convert to a corrupt file, exit zero and be recorded as done, and even the failing case can burn hours first.

  Settling is decided by comparing observations rather than by reading clocks. Each scan fingerprints every **item** over the path, size and modification time of every file beneath it, and an item is emitted once two scans have seen the same fingerprint at least `stable_for` apart. The unit is the item — the top-level child of the watched directory — not the file, because that is the unit things arrive in: a download client, a torrent and an rsync each produce one directory or one file per release. A disc delivered as a BDMV tree therefore settles as a whole, which is what makes matching one small file inside it safe. `mask` decides what is emitted and plays no part in deciding what has settled, so an unmasked file arriving still counts as its item changing.

  Timestamps are not trusted on their own, and that is the point: `rsync -t` restores the source's modification time and `rsync -a` implies it, so a file that arrived seconds ago can carry a timestamp days old. An age-based test would call a half-arrived disc settled the moment it was first seen. Comparing contents does not care — a change has to hide from both the size and the timestamp, for every file in the item, to go unnoticed. The costs are one scan interval of latency, since nothing settles on first sight, and one small database row per item in flight, pruned as items leave. Snapshots are scoped per pipeline and per watched root. Without `stable_for` the walk behaves exactly as before and needs no database.
- **`dirname` and `basename` template functions** ([#506](https://github.com/brunoga/pipeliner/pull/506)). The filesystem source emits files, never directories, and there was previously no way to reach a directory from config at all. A disc delivered as a tree is matched by `index.bdmv` — the one file every disc has exactly one of — and `{{dirname .file_location}}` yields the BDMV directory `mvc2sbs` accepts.

### Fixed

- **The `mvc2sbs` package comment still said an ISO had to be mounted first** ([#506](https://github.com/brunoga/pipeliner/pull/506)), untrue since 1.44.0 and contradicted by the tool's own `--input` flag help.

### Documentation

- **Why the template-function examples are not all written alike** ([#506](https://github.com/brunoga/pipeliner/pull/506)). The functions are the same everywhere but the data is not: a pattern (`pathfmt`, `exec`, `print`, `set`) sees one entry's fields flat, while a notify body sees the report and reaches fields through `.Entries`. The two spellings also do not mix — a pattern containing `{{` is compiled as a Go template in full, so a `{field}` brace left in the same string stays literal text, which fails silently. Both are now stated and tested.
- **Using `filesystem` as a watch folder**, in its README and the user guide: the schedule-plus-`seen` mechanism, how `stable_for` decides, the directory-tree recipe, the cost of a scan, and the staging-and-rename alternative that needs no settling window at all. `configs/convert-3d-mvc.star` moves from a nightly schedule to `5m` and gains `stable_for="2m"`.

**Why 1.46.0**: a new config key and two new template functions, all additive. A `filesystem` node without `stable_for` scans exactly as it did before, so nothing existing changes meaning — a minor bump per SemVer.

## [1.45.0] - 2026-10-02

A 3D conversion can be HEVC now, and two sets of tracker records left behind by earlier fixes are repaired.

### Added

- **`mvc2sbs --codec h265`** ([#504](https://github.com/brunoga/pipeliner/pull/504)). A full-SBS frame is double width — 3840x1080 from a 1080p disc — which is exactly where HEVC's larger coding units pay off, so the file is materially smaller at the same quality. H.264 stays the default: it plays on anything, and a client forced to transcode a frame that wide is worse off than one direct-playing H.264. The codec is a separate axis from the encoder and every encoder produces either — software encoding runs x264 or x265 to match, and the hardware backends are handed `hevc_vaapi` / `hevc_nvenc` / `hevc_videotoolbox` in place of the `h264_*` ones. Three things had to follow the codec rather than be assumed, each of which would otherwise have failed late in a multi-hour run: the program the encode is driven through (the runner resolved the binary and the plan built the arguments from separate switches, so an HEVC run would have invoked x264 with x265's flags), the raw stream's extension (mkvmerge identifies an elementary stream by extension, so HEVC written to `stacked.264` is rejected at the mux), and the one-frame selection probe (a GPU generation can carry an H.264 encoder and no HEVC one, so `--codec h265` can fall back to x265 on a machine where `--codec h264` picks NVENC). `CRF` is deliberately left alone across codecs: x265 at a given CRF is roughly a step higher quality, and larger, than x264 at the same number, so the same value yields a better-looking file rather than a smaller one. The image carries both x264 and x265, since the codec is chosen per run.
- **The series genre in the episode emails** ([#502](https://github.com/brunoga/pipeliner/pull/502)). The premiere and episode cards listed the network and the language but not the genre, which is the thing that says at a glance whether a newly discovered show is worth keeping. `metainfo_tvdb` already supplies it, so nothing new is fetched. `video_genres` is `MayProduce` — set only for a show TheTVDB matched — so the row is guarded and disappears rather than leaving an empty line.

### Fixed

- **One show could hold two sets of tracker records** ([#503](https://github.com/brunoga/pipeliner/pull/503)). The series tracker key carries the premiere year when a release or metadata provider names one, and releases are inconsistent about it (`Brothers 2026 S01E01` vs `Brothers S01E01 2026`; TheTVDB adds and drops the `(2026)` suffix as it disambiguates). Before `series.Resolve`, each spelling got its own key, so a tracked show looked new under the other spelling and was downloaded twice. `Resolve` spans the spellings now, but the split records remained: the show was listed twice under **Database → Series**, every lookup paid a key scan to paper over the split, and one episode could hold two records describing two different files. A migration collapses each pair onto the year-carrying key — the one `Resolve` already prefers, so new records keep landing where the merged ones live. On collision it keeps the better quality rather than the more recent record, because the duplicate keys made the second grab take whatever the feed offered, which was frequently a downgrade. Groups whose names differ by more than the year (`the office 2001` and `the office 2005`) are different shows and are left alone.
- **A premiere whose download died stayed counted as downloaded forever** ([#503](https://github.com/brunoga/pipeliner/pull/503)). A grab record is how `mark_failed` walks back from a dead torrent to the release that produced it, and its series name and episode ID are what let it un-track the episode so another release is tried. The `premiere` filter did not stamp the resolved tracker key onto its entries, so every episode it grabbed produced a record that could be marked failed but not un-tracked — and those are exactly the downloads old enough to have stalled. The filter stamps it as of 1.43.0; a migration now recovers it for the records already written, by cutting each release title at the episode marker and matching it against the episodes the tracker holds. Matching through the tracker rather than composing a key guarantees the name written is one `Forget` can actually delete; a grab matching no tracked episode is left alone, since there is nothing to un-track.

### Changed

- **`mvc2sbs --encoder x264` is now `--encoder software`** ([#504](https://github.com/brunoga/pipeliner/pull/504)), since the setting drives x265 too. `x264` is still accepted, so existing invocations keep working.

**Why 1.45.0**: a new output codec for `mvc2sbs`, a new row in the episode emails, and two data migrations that repair records earlier fixes left behind. The encoder rename keeps its old spelling working, so nothing existing changes meaning — a minor bump per SemVer.

## [1.44.0] - 2026-10-02

A disc image needs no mounting, and mvc2sbs picks the title off the disc itself.

### Added

- **`mvc2sbs` reads a Blu-ray disc image directly** ([#498](https://github.com/brunoga/pipeliner/pull/498)). Mounting one needs root, which rules it out for an unattended conversion, so `--input` now takes a `.iso` and reads it in place: a Blu-ray is a UDF 2.50 filesystem and `golift.io/udf` handles it in pure Go, with no Cgo, on every platform this ships for. Only what a conversion needs comes out of the image — the playlists, the clip metadata and the SSIF streams. The base-view `BDMV/STREAM/*.m2ts` is skipped: on the disc it shares extents with the matching SSIF, so copying both would write the base view twice, and tsMuxeR reads a playlist perfectly well without it, which is what makes skipping it safe rather than merely frugal. `BACKUP`, `AUXDATA`, `CERTIFICATE`, `JAR`, `BDJO` and `META` are skipped outright.
- **It picks the title itself** ([#498](https://github.com/brunoga/pipeliner/pull/498)). `--input` also takes a BDMV directory, because the same question arises for both: which of the disc's playlists is the film. A disc holds one per title — the feature, its trailers, the menus, and often several near-duplicates of the feature — so picking by filename or number gets a trailer as often as the film. Each is probed and the longest 3D one wins, length being the signal that works since a feature is tens of times longer than anything else there. The eye order comes from the disc too: tsMuxeR reports whether the base view is the left or the right eye and the stacking compensates on its own, with `--swap-lr` overriding only when given explicitly rather than merely defaulting to false.
- **`configs/3d-mvc-harvest.star`** ([#498](https://github.com/brunoga/pipeliner/pull/498), [#499](https://github.com/brunoga/pipeliner/pull/499)), which collects MVC source material for conversion elsewhere. It is the mirror of a library pipeline: `spec="bd3d"` takes exactly the tier `spec="3dfull"` rejects, and it keeps `.iso` releases rather than rejecting them, since an MVC image is now directly convertible. A `limit` after `dedup` takes a few a night — a dry run against a 989-title watchlist accepted 65 releases, which for disc images is roughly two terabytes.
- **A release publishes the `mvc2sbs` image** ([#500](https://github.com/brunoga/pipeliner/pull/500)) at `ghcr.io/brunoga/mvc2sbs`, for amd64 and arm64. Its README and the sample config already told people to run it; nothing built it, so both were describing an artifact that did not exist.

### Fixed

- **`--input` said it accepted things tsMuxeR cannot read** ([#497](https://github.com/brunoga/pipeliner/pull/497)). The flag claimed a `.iso` or a BDMV directory at a point when neither worked: tsMuxeR's input containers are TS/M2TS/MTS, VOB/MPG/EVO, MKV, MOV/MP4 and MPLS, and an ISO is an output format for it rather than an input. Anyone following the old text would have had the tool fail on the first thing they tried. Both forms work now, for different reasons, and the README has a table of what to point at.
- **A disc with a single playlist converted nothing** ([#498](https://github.com/brunoga/pipeliner/pull/498)). Candidate titles were compared on duration alone, so the first one was never selected; and the duration parser dropped the fractional seconds, which made a short source indistinguishable from one of unknown length. A source that does not exist is also now reported before any tool is resolved.

**Why 1.44.0**: new input forms, automatic title and eye-order selection, a new sample config and a new published image. Nothing is removed and no existing invocation changes meaning, so a minor bump per SemVer.

## [1.43.0] - 2026-10-02

The 3D conversion tool actually converts, and two tracker bugs that were quietly losing shows are fixed.

### Added

- **`mvc2sbs` converts a Blu-ray 3D rip into a side-by-side file** ([#494](https://github.com/brunoga/pipeliner/pull/494)). MVC stores the second eye as a dependent view of an AVC base view and very few players decode it — Plex does not, and neither does libavcodec — so a 3D rip sits in a library unwatchable despite carrying a full image per eye. The tool shipped with planning and toolchain detection in 1.42.0 but could not run a conversion, because tsMuxeR needs a meta file naming the exact playlist and track numbers and those come from parsing its own listing of a source, which could not be written honestly without a disc to check it against. tsMuxeR muxes as well as demuxes, which removes the obstacle: muxing a pair of MVC elementary streams produces a real 3D source to develop and test against, so the listing parser, the meta file, the demuxed filenames and the stream plumbing are all verified against a round trip. The views are identified by stream ID rather than by order or track number, since a disc is not obliged to list them in any order and taking the wrong one as the base gives a stream that cannot decode at all. Audio and subtitles keep their source order; a track the demux failed to produce is reported and skipped, because that costs a language rather than the film. A source that is not 3D is refused by name, as are two MVC tracks, an MVC track with no base view, and an elementary stream handed in where a container was expected — each before the demux rather than hours into it. `configs/convert-3d-mvc.star` drives it from a staging directory, with `seen` last so a failed conversion is retried rather than recorded as done.

### Fixed

- **A show spelled two ways became two shows, so episodes downloaded twice and a renamed favorite stopped matching** ([#488](https://github.com/brunoga/pipeliner/pull/488)). The premiere and series filters keyed a show by its normalized name exactly as spelled, and the year is spelled inconsistently: releases write `Brothers 2026 S01E01`, `Brothers S01E01 2026` or `Brothers S01E01`, and TheTVDB adds and drops a `(2026)` suffix as it disambiguates names. Each spelling became its own show, so *Brothers (2026)* S01E01 was downloaded twice and every later release was rejected as "show not in list" once TheTVDB renamed the favorite. Five episodes were tracked twice this way in production. A show is now identified by name **and** year, so the spellings resolve to one key. Not a regression — the name extraction dates from May.
- **A premiere whose download died was never offered again** ([#489](https://github.com/brunoga/pipeliner/pull/489)). When the janitor purges a dead torrent, `mark_failed` un-tracks the episode under the series-tracker key the grab record carries. The premiere filter kept its key in a private field, so a premiere's grab record had no series name and there was nothing to forget: the episode counted as downloaded forever. It now stamps the shared field, which — with the fix above resolving both filters to the same key — means the two agree.

### Changed

- **`bd3d2sbs` is now `mvc2sbs`** ([#493](https://github.com/brunoga/pipeliner/pull/493)). The name was borrowed from the project this started out following, and after the decoder was driven directly nothing of that design remained, so it claimed a lineage the code does not have. The documentation stands on its own now. Its image also moves to Alpine, the same base as the server image, taking it from 610 MB to 189 MB on amd64 and 165 MB on arm64.
- **The toolchain is four tools, and builds for arm64** ([#492](https://github.com/brunoga/pipeliner/pull/492)). `ffprobe` was declared required and never run, so `--check` could fail a machine over a tool the conversion does not touch; it and two other unused pieces are gone. The image was described as amd64-only because upstream publishes one x86_64 Linux tsMuxeR binary, but that is a packaging gap rather than a portability one — its CLI needs no Qt and builds in about a minute — so the image builds it and now runs on Apple Silicon and a Raspberry Pi as well.
- **Dependencies bumped** ([#495](https://github.com/brunoga/pipeliner/pull/495)), notably `modernc.org/sqlite` v1.56.0 to v1.60.1, which carries upstream SQLite's own fix for a journal-rollback data-corruption bug. Supersedes a dependabot PR that had gone 57 commits stale.

**Why 1.43.0**: a tool that could not run a conversion now can, and a sample config is added. Two tracker fixes change which episodes are offered — for the better, but a show tracked under two spellings resolves to one key, so an episode recorded twice may be offered once more under the merged key. Additive otherwise, so a minor bump per SemVer.

## [1.42.1] - 2026-10-02

### Changed

- **`bd3d2sbs` decodes MVC directly, dropping VapourSynth entirely** ([#490](https://github.com/brunoga/pipeliner/pull/490)). edge264's `-O` decodes both MVC views and writes them side by side as Y4M on stdout, which is the whole of what VapourSynth and the mvc-source plugin were doing — so the frameserver, Python, Cython, meson, zimg and the plugin all drop out, and four source builds become one small C program. The one piece neither remaining tool provides is the join between them: tsMuxeR's documentation is explicit that it *always splits* a combined AVC/MVC track into a base `.264` and a dependent `.mvc`, while the decoder wants one stream. That is implemented here, streaming into the decoder's stdin so a multi-gigabyte pair is never copied a third time, and verified by decoding an interleaved pair and a real combined stream and comparing the output byte for byte. Three of bd3d2sbs's four builds turned out to be avoidable on inspection: upstream tsMuxeR's own release binaries demux MVC for all three platforms (the fork it vendors adds GUI, translation and changelog commits, none touching MVC, and upstream is an ancestor of it), and the VapourSynth R65 pin was a build-system artifact — bd3d2sbs's own script prefers a system install and states the real requirement is API4, i.e. R63+, confirmed working on R80. Two further corrections came out of testing: the eye swap and the half-SBS squeeze are filters on the stacked frame, so they now need an ffmpeg encoder and are refused with `x264` up front rather than producing a file quietly missing them; and automatic encoder selection runs a one-frame trial encode, because a stock ffmpeg advertises `h264_nvenc` on a machine with no NVIDIA card and discovering that at the encode step would waste the hours already spent decoding.

### Added

- **`Dockerfile.bd3d2sbs`** ([#490](https://github.com/brunoga/pipeliner/pull/490)), an amd64 image carrying the whole conversion toolchain (~620 MB), verified converting a real MVC stream end to end inside the container. It is deliberately separate from the server image: tsMuxeR ships only an x86_64 Linux build while that image is built for amd64, arm64 and arm/v7, and a conversion is hours of work needing device passthrough. The first attempt at bundling it is why VapourSynth was dropped rather than packaged — it does not build on Debian trixie, whose Cython rejects a flag R80 passes, and it is packaged on neither Alpine, Debian nor Ubuntu.

**Why 1.42.1**: changes the external dependencies of a tool whose conversion runner is still unimplemented, so nothing that worked before behaves differently. A patch bump per SemVer.

## [1.42.0] - 2026-09-28

Makes the `exec` sink usable for the thing it is most often pointed at — a media path — and adds a converter for Blu-ray 3D sources that ordinary players cannot decode.

### Added

- **`bd3d2sbs`, a platform-aware MVC to side-by-side converter** ([#486](https://github.com/brunoga/pipeliner/pull/486)). MVC keeps the second eye as a dependent view of an AVC base view, and very few players decode it — Plex does not — so a Blu-ray 3D rip sits in a library unwatchable despite carrying a full image per eye. Side-by-side puts both eyes in one frame any H.264 decoder handles. A Go rewrite of [bd3d2sbs](https://github.com/Michal-Szczepaniak/bd3d2sbs), itself a shell port of the Windows tool BD3D2MK3D, with the platform differences made explicit so one binary reasons correctly on Linux, macOS and Windows; it ships for all seven targets the project already builds. `--check` reports which external tools are present, what each missing one is for and where to start, exiting non-zero so it works as a preflight. `--dry-run` assembles the four stages — demux, stack, encode, mux — generating the VapourSynth script and every argv, with the decode streaming Y4M into the encoder rather than spooling hundreds of gigabytes of raw frames, and refuses an impossible combination such as VAAPI on macOS up front rather than hours into a run. **Running the conversion is deliberately not implemented**: tsMuxeR needs a meta file naming the exact playlist and track numbers, which come from parsing its own listing of the source, and that cannot be written honestly without the tool and a real MVC source to check against.

### Changed

- **The `exec` sink takes arguments with spaces, and its failures are real** ([#485](https://github.com/brunoga/pipeliner/pull/485)). Arguments were split with whitespace, so `convert /media/Life of Pi (2012)/x.mkv` arrived as six of them, and quoting did not help because quotes were passed through as literal characters — there was no way for a config to express it at all. Splitting now honours single quotes, double quotes and backslash escapes, and a new `args` list gives exactly one argv element per entry where quoting is awkward; unterminated quotes fail the entry rather than executing a wrong split. Separately, a non-zero exit was only logged: the entry stayed accepted, so the commit phase recorded it as delivered and an upstream tracker marked the item done and never retried it — precisely what the commit phase exists to prevent. Failures now fail the entry, with `ignore_errors=True` to opt out, and one entry failing still never aborts the sink. There is still no shell on any platform, deliberately: the rendered string carries release titles straight from an indexer, and running argv directly is also what makes the sink portable, since there is no `sh` on Windows. The tests used `touch`, `false` and `sleep` and so only ran on Unix; they now drive the test binary as a helper process and run on Linux, macOS and Windows alike.

**Why 1.42.0**: a new shipped binary and a new `exec` option, both additive. A command that exits non-zero now fails its entry, which is a behaviour change for a config that was quietly ignoring failures — `ignore_errors=True` restores the old handling. A minor bump per SemVer.

## [1.41.2] - 2026-09-28

### Fixed

- **A 3D remux with no layout marker read as half-resolution** ([#483](https://github.com/brunoga/pipeliner/pull/483)). A remux repackages the disc's streams without re-encoding, and every frame-compatible layout — SBS or OU, half or full — only exists as a re-encode, because fitting two views into one frame *is* an encode. So a remux carrying a bare `3D` and nothing more specific is an MVC disc rip, and `BD3D` is what that means. A bare `3D` otherwise defaults to half, and MVC remuxes are routinely named with nothing more specific: `Life of Pi 2012 1080p 3D Blu ray Remux AVC DTS-HD MA 7.1` was reported as "the real thing" being rejected as half. The error ran in the direction that matters, because MVC needs a dedicated decoder while every frame-compatible layout plays on an ordinary one — so a config selecting half-resolution 3D would have accepted a file it could not play. An explicit layout marker always wins over the inference: promoting `1080p 3D FSBS Remux` to `BD3D` would misfile a playable release as an unplayable one. Nothing changes about what a `3dfull` spec accepts — a bare token is an exact match and `BD3D` already outranked `Full` — only that the rejection reason stops claiming a release is half-resolution when it is not.

**Why 1.41.2**: a parsing correction. The set of releases a given spec accepts is unchanged, so a patch bump per SemVer.

## [1.41.1] - 2026-09-28

### Fixed

- **The log view could render the newest line twice, and forward paging was failing silently** ([#481](https://github.com/brunoga/pipeliner/pull/481)). The view treats a line's position and a paging cursor as the same value — it feeds the `pos` a response carries straight back as the cursor for the next page, or compares it against the last live position — but `LinePos` marshalled as an object (`{"file":0,"end":123}`) while every cursor field marshalled as a `"0:123"` string. Two things followed, both quiet. The client's position parser only accepts the string form, so the comparison that stops the broadcaster's in-memory ring from replaying lines the tail had already rendered returned false for everything, and a line could appear twice; it was visible under a narrow day/pipeline/node filter because only then does a single ring event match, while unfiltered the duplicates were scattered through a fast-moving tail. And a position stringified into a cursor became `"[object Object]"`, which the server rejects with 400, so forward paging and the live gap bridge failed on every request — the bridge swallows fetch errors by design, so neither surfaced. Positions now marshal and unmarshal as the same string used for cursors, which removes the class rather than patching either caller.

**Why 1.41.1**: a bug fix with no API or behaviour change beyond the log view working as intended. A patch bump per SemVer.

## [1.41.0] - 2026-09-28

Makes an ordering rule that was only written down into something the validator enforces.

### Added

- **`pipeliner check` and the visual editor warn when a node that can refuse an individual release runs after `dedup`** ([#479](https://github.com/brunoga/pipeliner/pull/479)). `dedup` keeps one release per item and discards the rest, choosing on quality tags because that is all it has, so anything able to refuse a specific release has to run above it. Placed below, the alternatives are already gone when the refusal lands: the item is lost for that run and, since the same wave comes back next run and collapses to the same winner, for every run after it. The rule has been documented since 1.39.0 in the `movies` and `series` READMEs, `configs/settle-window.star` and the user guide, with an integration test asserting both directions — and was still broken in five of six dedup-bearing pipelines in a real config. The case that surfaced it: a film matched eighteen releases, `dedup` kept the best-tagged one, `content` rejected it as a RAR archive, and the alternatives already discarded included one explicitly tagged NORAR. Nothing in the logs said so; the film was simply never downloaded. `Descriptor` gains `Refusal` (`none` / `per-release` / `per-item`) and `Collapses`. Only a per-release refusal warns — `seen` ("already downloaded") and `limit` ("enough items this run") would refuse the alternatives for the same reason, so their position is immaterial. A refusal on an optional fan-out branch does not warn either: when a sibling branch still reaches a sink, refusing costs that branch rather than the item. Both exclusions come from real false positives and both are tested. The zero value is deliberately invalid and a registry test fails on it, so a new processor cannot silently opt out — it caught four test fixtures the first time it ran.

### Changed

- **The "vetoing gates" wording is gone** ([#479](https://github.com/brunoga/pipeliner/pull/479)). Introduced with the settle window in 1.39.0, it collided with `settle.Veto` — removed in 1.39.1 — and so named a feature that no longer exists. The docs now say what they mean: nodes that can refuse a release. No `veto` remains outside historical changelog entries.

**Why 1.41.0**: adds a validation warning and two `Descriptor` fields. Existing configs keep working and nothing is removed, but a pipeline with a misordered `dedup` will start reporting a warning it did not before, so a minor bump per SemVer.

## [1.40.0] - 2026-09-28

Exports the quality package so other tools can rank releases the way pipeliner does.

### Changed

- **`internal/quality` is now `quality`, a public package** ([#477](https://github.com/brunoga/pipeliner/pull/477)). Quality parsing and the comparison ladder — 3D, resolution, source, codec, colour range, audio, compared lexicographically — were reachable only from inside the module. Anything else that wanted to say "this release is better than that one" had to reimplement it, and a reimplementation drifts: a companion dedup script for the media library had its own weighted-sum scoring, which ranked releases differently from the pipeline that downloaded them, so a file pipeliner considered an upgrade could be the one the script deleted. Importing `github.com/brunoga/pipeliner/quality` now gives the same parser and the same ordering, and a divergence becomes a compile error rather than a silent disagreement. No behaviour changes: the move is mechanical, across 35 files in 15 packages, with the API unchanged.

**Why 1.40.0**: a package moves from `internal/` to the module's public surface. Nothing is removed and no behaviour changes, but the exported API grows, so a minor bump per SemVer.

## [1.39.1] - 2026-09-28

### Fixed

- **Removed the settle veto, which could never fire** ([#475](https://github.com/brunoga/pipeliner/pull/475)). Added in 1.37.2 to drop a release the window had picked once a downstream node refused it, it never ran once in the log history. The executor only hands `Commit` the entries that reached a sink — its own comment says so — and a candidate refused by `bitrate` or a language `condition` never gets that far, so `persist` never saw it and the veto was unreachable. The unit test passed because it called `persist` directly, which proved the function worked but not that anything calls it. Nothing replaces it: now that the window hands the whole wave to the pipeline and `dedup` runs after the gates, the gates thin the wave and `dedup` takes a survivor on the same run, so convergence comes from the ordering rather than from pruning the record. Records still carrying a `vetoed` array load fine; the field is ignored and dropped on the next write.

**Why 1.39.1**: removes a mechanism that never executed, with no behaviour change for anything that was working. A patch bump per SemVer.

## [1.39.0] - 2026-09-28

The settle window now keeps the whole wave and lets the pipeline choose, instead of picking a winner it was not yet equipped to pick.

### Changed

- **The settle window records every release it sees and releases them all when the window closes** ([#473](https://github.com/brunoga/pipeliner/pull/473)). It used to keep a single running best, chosen on quality tags — the only signal available where the window lives, because the nodes that can actually refuse a release run later: `bitrate` needs a runtime from enrichment, a language `condition` needs metadata. A refused winner therefore had to be re-chosen one settle window at a time. Now the pipeline's own gates thin the wave and `dedup` picks the best survivor in a single pass. **This requires `dedup` to run after the vetoing gates** — it collapses a wave to one release per item and also chooses on quality tags alone, so a gate placed after it finds the alternatives already discarded and the item is lost for that run and every run after. `tests/integration/order_test.go` asserts both directions; the requirement is documented in both plugin READMEs, the user guide, and a new `configs/settle-window.star`. Records written with the old single `best` field fold into the wave on first touch, so existing windows keep working without a store migration. `bitrate` remains a separate plugin from `quality` for the same reason it cannot move earlier: `quality` matches on the release name and runs on the raw feed, `bitrate` needs `video_runtime` from enrichment.

### Fixed

- **A settle window could download a worse release than the one it had chosen** ([#472](https://github.com/brunoga/pipeliner/pull/472)). The winner was revived only when it was not already in the batch, and the test for that was wrong in both of its forms. Comparing the recorded URL never matched, because indexers re-encrypt download links on every search, so the winner was revived even while sitting in the feed and the stale duplicate competed with the live entry. Comparing the settle key overshot: the key identifies the item rather than the release, so any sibling of the same film suppressed revival — a window could spend six hours establishing that the 2160p Atmos release was best and then, once it had scrolled out of the shallow feed while a 1080p sibling had not, download the 1080p. Both are settled by comparing release names, the only stable handle a release has.

**Why 1.39.0**: a behaviour change in how the settle window chooses, with a new ordering requirement for configs that use it. Additive with nothing removed and existing records migrating in place, so a minor bump per SemVer. Configs using `settle` should move `dedup` below their vetoing gates to get the benefit.

## [1.38.0] - 2026-09-27

Makes the log on disk actually navigable, and fixes a progress bar that read 50% for everything.

### Added

- **The log view filters by day, pipeline and node** ([#470](https://github.com/brunoga/pipeliner/pull/470)). Three selectors beside the search box, combining with each other and with the free text, so a question like "what did `movies_5` do on the 26th when it said *settling*" is four clicks and a word. Nine days and a quarter of a million lines are retained, and until now reaching a specific point in them meant knowing an exact string or scrolling back 200 lines at a time — about 1250 loads to reach the oldest entry. The filter grammar gains `date:`, `task:` and `node:` terms, which the selectors emit and which can also be typed. These match the *shape* of a log line rather than loose text, which is the point: as a substring, `task=movies` also selects `task=movies-3d` and `task=movies-ondemand`, so `task:` and `node:` match the whole value, and `date:` is anchored to the line's own leading timestamp. A `key:value` term whose key is not one of the three stays a substring, so a query holding a bare time or a URL keeps working. Option lists come from a new `/api/logs/meta`: the retained day range, read from the first and last line rather than by scanning, plus the pipelines and nodes in the config. The node list follows the pipeline selection, and a node the new pipeline does not contain is dropped rather than left to combine two conditions that can never both hold.

### Fixed

- **The janitor report's progress bar showed 50% for every purged torrent** ([#469](https://github.com/brunoga/pipeliner/pull/469)). The bar is the torrent's download progress, and its filled cell carried `width="0%"` whenever nothing had transferred. A zero percentage width is ignored as though no width had been set, and the row then splits evenly between the two cells — so a torrent that downloaded nothing drew a half-full bar. Since the janitor exists to purge torrents that never got going, that was every entry. Measured in a browser: 3%, 62% and 100% were all correct and only the zero case was wrong. The filled cell is now omitted entirely below 0.5%, leaving the grey track at full width.

**Why 1.38.0**: a new capability in the log view with a new endpoint behind it, plus a display fix. Additive with nothing removed, so a minor bump per SemVer.

## [1.37.2] - 2026-09-27

Fixes a settle-window defect that stopped movies downloading.

### Fixed

- **The settle window learns when its winner cannot be downloaded, and keys revival by item rather than URL** ([#467](https://github.com/brunoga/pipeliner/pull/467)). Three days after enabling `settle`, one install went from ~5 distinct movies a day to 2, then 0, while the entries reaching the filter stayed flat at ~2050/day. Two causes, and both made the outcome depend on where a pipeline's vetoing filters happened to sit. First, revival deduped against the batch by URL — but indexers re-encrypt their download links on every search, so the URL recorded hours earlier never matched and the "still advertised, use the normal path" branch never fired. Revival therefore always ran, injecting a stale duplicate that competed with the live entry at `dedup` and, on identical quality tags, could win and then be fetched from a URL that no longer resolved. Revival is now keyed by the settle key, which is derived from the title. Second, nothing told the window its winner was unusable: the winner is chosen from quality tags alone, is only replaced by higher quality, and the window is only ended by a completed download — so a release a later node always refuses was locked in permanently and, via the first bug, crowded out the runner-up that would have worked. A revived winner that comes back rejected is now **vetoed**: dropped as the winner, never promoted again, and the runner-up takes its place. Vetoes match on release name for the same rotation reason. On the affected install this was Ant-Man holding a 6.7 GB 2160p encode `bitrate` refused as starved, and a Japanese film the language `condition` refused 38 times, each re-offered hourly. Both plugin READMEs and the user guide now state that vetoing filters can sit before or after the filter holding the window &mdash; placement changes only how soon a dud is discovered.

**Why 1.37.2**: a defect fix, additive state on an existing record (`vetoed`), no interface change. A patch bump per SemVer. Existing settle records keep working; a winner already recorded is vetoed the first time a downstream node rejects it.

## [1.37.1] - 2026-09-26

Documentation for an ordering trap around `limit` that is invisible until it starves a pipeline.

### Fixed

- **Documented that rejecting filters must sit above a `limit` cap** ([#465](https://github.com/brunoga/pipeliner/pull/465)). `limit` applies its cap to whatever is accepted at that point in the graph, so a rejecting filter placed downstream spends slots on entries that will never reach the sink. The plugin itself is safe — `InputStates: accepted` means rejected and undecided entries never reach it — which makes the pipeline-level hazard easy to miss. The case that bites is a `seen` filter after the cap: with `retry_failed=True` it rejects blocklisted releases, and because `mark_failed` deliberately un-tracks the episode or movie when it blocklists one, those releases are invisible to the `movies`/`series` filter upstream and sail through to the cap. Nothing removes them, so they take the same slots on every run, and with a small `n` a few of them starve the pipeline to zero downloads indefinitely. The `limit` README and the user guide now explain the placement rule, the reason `seen` can be moved above the cap at all (it defaults to `accepted+undecided`, so it acts before anything is accepted), and the constraint on how far up it can go (after whatever sets `torrent_info_hash`, since indexer URLs rotate and the hash is what matches). `limit`'s accepted-only `InputStates` is also now recorded in its README.

**Why 1.37.1**: documentation only, no code changed. A patch bump per SemVer. The user guide is embedded in the binary and served by the web UI, so the note reaches the running install on upgrade.

## [1.37.0] - 2026-09-26

Closes a validation blind spot: nothing checked notification templates. `pipeliner check` never built a plugin, so a template that would not compile passed validation, and one that compiled but failed on a real entry was caught nowhere at all — it arrived as a missing email.

### Added

- **`pipeliner check --render-notifications`** ([#462](https://github.com/brunoga/pipeliner/pull/462)). Builds every plugin against a throwaway in-memory database, which surfaces template compile errors, then renders each notification against synthetic entries, which surfaces execution errors. Every node renders twice, driven by the DAG's own field analysis: once with every reachable field present, and once with only the fields the DAG guarantees. The second pass is the interesting one — a template reading a `MayProduce` field without a `{{with}}` guard works whenever enrichment succeeded and breaks on exactly the entries where it did not. Synthetic values follow each field's declared type (`_quality` is a real `quality.Quality`), because a check that handed every field a string would be blind to the type mistakes it exists to find. Plugins opt in through the new `plugin.TemplateChecker` mix-in.

### Changed

- **The web editor's Validate button and dry-run save check templates too** ([#463](https://github.com/brunoga/pipeliner/pull/463)). This is the path every config change actually travels, and it shared the same blind spot. The two failures are graded differently: a template that will not compile is an **error**, since the reload rejects it anyway — and when a run is in flight that reload is queued, so its failure would otherwise surface nowhere. A template that compiles but fails to render is a **warning**: nearly always a real defect, but it rests on the DAG's field model being complete, and a false positive must not block a save in the editor the config is written in. The CLI treats both as errors, which is what a CI gate wants. Rendering is skipped while structural errors stand.
- **Notification reports can share one layout** ([#460](https://github.com/brunoga/pipeliner/pull/460)). `configs/email-report-layout.star` defines the page, header, card, stat table and footer once as top-level fragments and composes each report from them, so only the middle of a card differs per pipeline. A rich HTML body runs well over a kilobyte, and four download pipelines otherwise end up with four copies that drift — and because each copy carries the same anchor text, an edit aimed at one can land in another. The example also documents the three traps: compose by concatenation (`%` collides with `printf` verbs and CSS widths, `.format()` treats `{{` as an escape), bind `{{$e := .}}` per card (inside `{{with}}` the dot is rebound and `$` is the top-level data, not the entry), and never use a `def` helper for string assembly.

### Fixed

- **Three links to the `notify` sink in the user guide pointed at an anchor that does not exist** ([#461](https://github.com/brunoga/pipeliner/pull/461)). They were the only dangling internal links among the guide's 210.

**Why 1.37.0**: a new CLI flag, a new optional plugin interface, and validation that now reports problems it previously missed. Additive with nothing removed, so a minor bump per SemVer. Note that a config with a broken notification template, which previously saved and failed later, will now be rejected at save.

## [1.36.0] - 2026-09-26

Makes the janitor explain itself. The emails it sends were a wall of text that said a torrent had been purged but not why, largely because pipeliner was reading a fraction of what the download clients report.

### Added

- **`torrent_session` exposes size, transfer, peer and tracker fields** ([#458](https://github.com/brunoga/pipeliner/pull/458)). Transmission, qBittorrent and Deluge all report far more per torrent than pipeliner read. The source now also emits `torrent_file_size`, `torrent_downloaded`, `torrent_uploaded`, `torrent_download_rate`, `torrent_upload_rate`, `torrent_connected_seeds` and `torrent_connected_peers`, plus `torrent_eta`, `torrent_label`, `torrent_tracker_host` and `torrent_completed_at` where the backend supplies them. The connection counts are deliberately not called `torrent_seeds`: that name is the swarm figure `rss` and `jackett` take from an indexer, and a live connection count is a different measurement. Size reuses the existing `torrent_file_size` rather than adding a synonym. The optional fields are absent rather than zero when a backend cannot answer, so a template can tell "no estimate" from "finishing now"; each client's sentinel (Transmission `-1`/`-2`, qBittorrent `8640000`, Deluge `0`) is normalized away. This makes `torrent_connected_seeds == 0` available as a condition rule, catching a dead swarm without waiting out `stall_timeout`.
- **`filesize`, `rate`, `sumfield`, `duration` and `ago` template helpers** ([#457](https://github.com/brunoga/pipeliner/pull/457), [#458](https://github.com/brunoga/pipeliner/pull/458)). `15.4 GB`, `1.2 MB/s`, a total across entries, `8d 15h` and `2d 1h ago`. Raw seconds and Unix timestamps were never readable in a notification, and every template was formatting them by hand or not at all.

### Changed

- **The torrent janitor sends an HTML report** ([#457](https://github.com/brunoga/pipeliner/pull/457), [#458](https://github.com/brunoga/pipeliner/pull/458)). `configs/torrent-janitor.star` replaces its one-line-per-torrent body with a header carrying the disk reclaimed across the batch, then a card per torrent: state pill, failure reason, progress bar, downloaded-of-total, live seed and peer counts, ratio, seed time, timestamps, tracker, and the info hash and data directory. Inline styles and table layout only, which is what mail clients render. The body lives in a top-level variable so it stays readable and the visual editor keeps it as a reference instead of flattening the markup onto the node. Pushover remains documented as a drop-in swap, where plain text suits the medium better.

### Fixed

- **Failed-grab records written before 1.35.2 are backfilled with their info hash** ([#456](https://github.com/brunoga/pipeliner/pull/456)). 1.35.2 started keying `seen_failed` by info hash, but existing records had only a URL key — and since Jackett re-encrypts its download links on every search, those releases would still have come back under a fresh URL and been grabbed one more time each. A store migration recovers the hash from the record itself, from the magnet URI, or from the `metainfo_torrent` cache, then writes the hash-keyed record alongside the URL one. On the database this was built against, 34 URL-keyed records turned out to be 6 distinct releases, each re-downloaded and purged up to seven times. Records whose hash cannot be recovered are left untouched.

**Why 1.36.0**: new fields, new template helpers and a reworked notification body. Additive with no interface removed, so a minor bump per SemVer.

## [1.35.2] - 2026-09-26

Stops dead torrents being re-downloaded indefinitely.

### Fixed

- **Failed grabs and seen releases are identified by torrent info hash** ([#454](https://github.com/brunoga/pipeliner/pull/454)). Four seedless 3D releases had been downloaded six to nine times each — grabbed, purged by the janitor for having no seeds, re-found and grabbed again, one of them every two days for a fortnight. Jackett re-encrypts its download links on every search, so the URL a failed grab was recorded under never appears again; the blocklist could not match it, and because `mark_failed` deliberately un-tracks the content so a better release can replace it, the dead torrent looked new every time. Failures are now recorded under both the info hash and the URL, and `seen` looks them up by hash first. `seen` also keeps a secondary info-hash index beside its fingerprint, since the default fingerprint is the URL and inherits the same instability — checked in addition to the fingerprint, never instead, so existing records keep matching and the change can only block more.

**Why 1.35.2**: a defect fix with no interface change. A patch bump per SemVer.

## [1.35.1] - 2026-09-25

An urgent fix for the settle window introduced in 1.33.0.

### Fixed

- **Settle windows no longer leak between pipelines** ([#452](https://github.com/brunoga/pipeliner/pull/452)). A 3D movies pipeline downloaded a plainly 2D release that its own quality filter had rejected four times as not matching `3dfull`. A 2D pipeline had recorded that release as a settle winner, and because the settle bucket was shared across pipelines, the 3D pipeline's sweep found the other pipeline's pending record and revived it. Revival injects the recorded winner straight into the caller's filter, skipping every upstream node — correct for the pipeline that recorded it, since the release passed those gates at record time, and exactly wrong for any other. Unlike a download record, which is deliberately shared because a file on disk is downloaded no matter which pipeline fetched it, a settle window is one pipeline's pending intent: keys are now scoped by task name and a window can only release into the pipeline that opened it.

**Why 1.35.1**: a defect fix with no interface change. A patch bump per SemVer.

## [1.35.0] - 2026-09-24

One-click actions from notification emails.

### Added

- **Signed action links in notifications** ([#450](https://github.com/brunoga/pipeliner/pull/450)). A notification can now carry a button that acts on the item — "⭐ Follow this series", adding it to TheTVDB favourites without leaving the email to visit the site and log in. A mail client can only issue a GET with no custom headers, reaching neither the ingest endpoint's bearer token nor a browser session, so the new `signedaction` template helper mints a link carrying its own HMAC-SHA256 signature over the whole payload: a link that leaks can perform only the single action it was minted for, and cannot be edited into a different request. Clicking opens a confirmation page rather than acting, because mail providers and security scanners routinely prefetch links; confirming pushes the item onto an ingest queue and triggers a pipeline, so the action itself stays ordinary config. Enabled by `PIPELINER_PUBLIC_URL` and `PIPELINER_INGEST_TOKEN` (which doubles as the signing secret); with either unset the helper renders an empty string so templates stay valid. Worked example: `configs/notification-action-link.star`.

**Why 1.35.0**: a new template helper, endpoint and example config, all additive. A minor bump per SemVer.

## [1.34.0] - 2026-09-24

Settling is now measurable.

### Added

- **Settle provenance on downloads and failures** ([#447](https://github.com/brunoga/pipeliner/pull/447)). Settling trades immediacy for quality, and the risk it takes is that the winner goes stale while waiting — an expired URL, a swarm that died during the window. Releases let through a settle window now carry a `settled` field, and those rebuilt from the recorded winner after leaving the feed also carry `settled_revived`. Both marks flow into the durable failure log and the download history — successes included, so the settled failure rate has a denominator rather than being an absolute count — and appear as a badge in the dashboard failures strip and Tools → Failure log, amber for revived since that path carries the most risk.

**Why 1.34.0**: additive fields and log columns. A minor bump per SemVer.

## [1.33.1] - 2026-09-24

A correctness fix for the settle window introduced in 1.33.0.

### Fixed

- **The settle window now records the best release of a wave** ([#445](https://github.com/brunoga/pipeliner/pull/445)). Settling held candidates during the window and then relied on them still being advertised when it elapsed — but indexers return only their newest ~50 items regardless of the requested limit, about five hours' worth on a busy one. A window longer than that would see the whole wave scroll out of the feed with nothing left to accept, so the title downloaded nothing at all until some unrelated release appeared. Each candidate is now compared against the incumbent as it arrives and only the winner is kept, together with enough of the entry to rebuild it; when the window elapses the winner is downloaded whether or not it is still being advertised. The duplicated per-plugin trackers are unified into one internal package.

**Why 1.33.1**: a defect fix for a feature shipped in 1.33.0, with no interface change. A patch bump per SemVer.

## [1.33.0] - 2026-09-23

Release waves now yield a single download of the best version.

### Added

- **`settle` option on `movies` and `series`** ([#442](https://github.com/brunoga/pipeliner/pull/442)). Releases for a title arrive in waves — 1080p, then 2160p, then an HDR pass, then an Atmos remux, often within hours — and grabbing on sight downloaded every rung of that ladder. Delaying each release by a fixed age does not help: it shifts every rung later by the same amount and you still download all of them. `settle` anchors the delay to the title instead: the first download-worthy release starts a timer, every candidate is held until it elapses, and they then all become eligible in the same run so `dedup` picks one best copy. A download clears the timer so the next wave settles independently. Unset keeps the existing grab-on-sight behaviour; when set, nothing is downloaded until the window elapses.
- **`hoursago()` and `minutesago()` expression functions** ([#441](https://github.com/brunoga/pipeliner/pull/441)), and `daysago`/`weeksago` now honour fractions instead of truncating to whole units.

### Changed

- **Colour range now outranks audio when comparing releases** ([#443](https://github.com/brunoga/pipeliner/pull/443)). A 2160p BluRay Atmos SDR release previously displaced a 2160p BluRay DTS Dolby Vision one; HDR and Dolby Vision change every frame of the picture, while an audio track is one of several a release may carry. Only the two lowest-priority dimensions swap — a 1080p release still never displaces a 2160p one. The full comparison ladder is now documented in the guide.

### Fixed

- **Feed dates are parseable in conditions** ([#441](https://github.com/brunoga/pipeliner/pull/441)). RSS `pubDate` and Torznab `publishdate` arrive as RFC1123Z (`Wed, 23 Sep 2026 15:56:34 -0400`), but the expression engine accepted only ISO-ish layouts — so every `condition` rule comparing `published_date` to a date silently failed to parse and could never match.

**Why 1.33.0**: additive options and expression functions, plus a deliberate change to upgrade comparison semantics. A minor bump per SemVer.

## [1.32.0] - 2026-09-20

The slowest pipeline stage now caches its results.

### Added

- **`metainfo_magnet` caches resolved DHT metadata by info hash** ([#439](https://github.com/brunoga/pipeliner/pull/439)). DHT resolution is typically the slowest stage in a pipeline — measured at 15.4 seconds of a 22.8-second on-demand movie request, resolving eight candidates — and it re-ran from scratch every time, including for candidates an earlier request had already resolved. Resolved name, size, file count and file paths are now cached by info hash (`cache_ttl`, default 720h, visible in the Database tab). An info hash cryptographically commits to exactly this metadata, so a cached entry can never be stale; the TTL only bounds how long unused entries linger. Keying by hash rather than URL shares one entry across magnet URIs that differ only in trackers or display name, and a hit skips the DHT client entirely.

**Why 1.32.0**: an additive plugin option and a new persistent cache bucket. A minor bump per SemVer.

## [1.31.0] - 2026-09-20

The dashboard's collapsible sections now share one look.

### Changed

- **Live Log and Recent failures share a collapsible-section header** ([#437](https://github.com/brunoga/pipeliner/pull/437)). The two were styled independently and looked nothing alike, most obviously when collapsed: the log used the uppercase section heading but dropped the accent bar every other heading has and kept its whole controls row visible with the console hidden, while the failures strip used a larger sentence-case label inside its own bordered box. Both now render the same header — chevron, uppercase title, optional trailing meta, standard accent bar (red for failures, so severity still reads at a glance) — and collapse to a single line carrying one live fact each: the failure count, or the log connection status. The log's search and Clear controls now hide along with the console they act on.

**Why 1.31.0**: a visible interface change rather than a defect fix. A minor bump per SemVer.

## [1.30.2] - 2026-09-20

A dashboard card-header layout fix.

### Fixed

- **Pipeline names no longer wrap mid-word (or one character per line)** ([#435](https://github.com/brunoga/pipeliner/pull/435)). The card header packed the name, the schedule chip and the Runs affordance into a single row, leaving the name about 95px: multi-word names wrapped mid-word, and the push-fed chip introduced in 1.30.0 — carrying both the badge and the next-run datetime, and neither wrapping nor shrinking — squeezed a long name down to one character per line and stretched the whole card row. The name now has a full-width row of its own with the chip and Runs beneath it, the push-fed chip drops the datetime that the Next run row already shows (it moved to the tooltip), and long names break only where they must.

**Why 1.30.2**: a UI bug fix. A patch bump per SemVer.

## [1.30.1] - 2026-09-20

A fix for the visual editor silently re-inlining secrets.

### Fixed

- **Visual editor no longer re-inlines resolved secrets** ([#433](https://github.com/brunoga/pipeliner/pull/433)). The config loader numbers nodes with its own counter, independently of the variable each node is assigned to in the source; everything recovered by scanning raw text — config references, comments, labels, layout positions — is keyed by that source variable name and was looked up by node ID. The two coincide only in a config the editor itself just wrote, so the moment a node was added or removed by hand, every lookup missed: on a real config all 24 reference-bearing nodes resolved to nothing, and the next visual save rewrote the SMTP password, download-client password, and every API key as plaintext literals. Source assignments and DAG nodes are now paired per plugin in creation order, so references (and comments, labels, positions) survive renumbering. Expanding a user function also applies the reference overlay it previously skipped.

**Why 1.30.1**: a bug fix with no interface change. A patch bump per SemVer.

## [1.30.0] - 2026-09-19

Push-fed pipelines become predictable: coalesced triggers, side-effect-free dry runs, and honest dashboard cards.

### Added

- **Trigger coalescing** ([#431](https://github.com/brunoga/pipeliner/pull/431)). An explicit trigger (API, UI Run, ingest `?pipeline=`) arriving while the task was already running was silently dropped — two quick on-demand pushes stranded the second item in its queue with nothing scheduled to drain it. Explicit triggers now coalesce into one follow-up run fired when the current run finishes, and a pending dry-run is upgraded when a real trigger arrives. Scheduled cron fires keep their skip-if-running semantics.
- **Push-fed queue visibility** ([#431](https://github.com/brunoga/pipeliner/pull/431)). Task cards for webhook-fed pipelines show a ⚡ push-fed chip (instead of the misleading "manual") with a live count of pushed items waiting; the Run/Dry tooltips explain drain-vs-peek semantics.

### Fixed

- **Dry runs no longer consume the push queue** ([#430](https://github.com/brunoga/pipeliner/pull/430)). The webhook source drained its ingest queue even in dry-run mode, eating staged items. Dry runs now peek, enabling the staged workflow: push without `?pipeline=`, dry-run to watch the item flow, then Run for real.

### Changed

- **On-demand ordering documented** ([#429](https://github.com/brunoga/pipeliner/pull/429)). The example config explains why chains gating on fetched metadata must resolve it before `dedup` — a dead-swarm winner otherwise wins every deterministic search run forever.

**Why 1.30.0**: scheduler behavior addition plus dashboard features and a webhook fix. A minor bump per SemVer.

## [1.29.3] - 2026-09-19

Fixes the on-demand fuzzy-junk download, and the request client learns a config file.

### Added

- **`discover` `match_titles` option** ([#427](https://github.com/brunoga/pipeliner/pull/427)). An on-demand request for "Mystery Men" downloaded "Wake Up Dead Man: A Knives Out Mystery" and "The Wrong Man": indexer full-text search returns anything containing the query words, and the on-demand pattern's accept-all movies filter admits every well-formed movie. With `match_titles=True`, results are kept only when their parsed title matches the queried title (normalized equality, years within ±1 when both known) — applied to fresh searches before caching and to cached replays. The `ondemand-request.star` example enables it with an explanation.
- **`request-movie` reads `~/.config/pipeliner/client.conf`** ([#426](https://github.com/brunoga/pipeliner/pull/426)). One config file (`url = …` / `token = …`) instead of per-invocation flags or environment; precedence stays flags → environment → client.conf → the legacy token file.

**Why 1.29.3**: a targeted fix for the on-demand junk-download plus an example-client refinement. A patch bump per SemVer.

## [1.29.2] - 2026-09-19

A ready-made client and example config for remote automation.

### Added

- **`examples/request-movie` client and `configs/ondemand-request.star`** ([#424](https://github.com/brunoga/pipeliner/pull/424)). A small Go client that pushes a movie title to an on-demand pipeline from anywhere — `go run ./examples/request-movie "Heat 1995"` — with the ingest token resolved from the `-token` flag, `$PIPELINER_INGEST_TOKEN`, or `~/.config/pipeliner/ingest-token`. The matching sample config is the first remote-automation example: a `webhook` queue draining into a Jackett search and the usual gates, with the movies filter in accept-all mode — the request is the list, downloads still tracked. Indexed in `configs/README.md` under a new Remote automation section; the user guide's webhook section links both.

**Why 1.29.2**: examples and documentation only; the served user guide changes. A patch bump per SemVer.

## [1.29.1] - 2026-09-19

Dashboard decluttering, and a fix that makes push-ingest actually reachable.

### Added

- **Collapsible failures strip and Live Log** ([#421](https://github.com/brunoga/pipeliner/pull/421)). Both dashboard sections collapse from their headers — the failures strip down to a one-line count, the Live Log hiding its console — and each choice persists per browser, so a dismissed section stays dismissed while new failures still surface as a count.

### Fixed

- **`POST /api/ingest/{queue}` was unreachable** ([#422](https://github.com/brunoga/pipeliner/pull/422)). The push-ingest endpoint was registered on the unauthenticated mux, but the top-level dispatcher never routed `/api/ingest/` traffic there — every push fell through to session auth and died with a 401, end to end. Existing tests mounted the handler directly and never exercised the real routing tree; the mux construction is now extracted so a routing-level test drives the actual dispatch. With the fix, the documented webhook flow (ingest token + `?pipeline=` immediate trigger) works — enabling on-demand pipelines like "push a movie title, get the movie".

**Why 1.29.1**: a UI refinement plus a reachability fix for an existing endpoint. A patch bump per SemVer.

## [1.29.0] - 2026-09-17

Pre-download quality machinery: a bitrate gate, release-window fields, and converter-tag awareness.

### Added

- **`bitrate` filter** ([#419](https://github.com/brunoga/pipeliner/pull/419)). Gates entries on implied bitrate — torrent size divided by runtime, both known before downloading — the one quality signal a release name cannot fake (the motivating case: a "2160p" 3D conversion at 12.8 Mbps with no CAM/TS marker in its name). Stamps `video_bitrate_mbps` on every entry for `condition` rules and templates; optional per-resolution floors reject starved encodes directly; absent data never rejects.
- **Release-window fields** ([#419](https://github.com/brunoga/pipeliner/pull/419)). `metainfo_tmdb` now sets `movie_digital_release` and `movie_physical_release` (earliest, US-preferred) so `condition` rules can gate on how a release can possibly have been sourced — e.g. hold 3D conversions until the disc exists.
- **Converter-tag vocabulary** ([#419](https://github.com/brunoga/pipeliner/pull/419)). `woz3d`, `owl3d`, and `iw3` (fan AI 2D→3D converter tags) are now strong conversion markers, so such releases parse at the Conv tier and native 3D outranks them in dedup and upgrade decisions.

**Why 1.29.0**: a new plugin, new fields, and parser vocabulary — all additive. A minor bump per SemVer.

## [1.28.0] - 2026-09-17

Deep-scan refinements: instant cache invalidation on file replacement, and a library_quality field.

### Added

- **`library_quality` field** ([#417](https://github.com/brunoga/pipeliner/pull/417)). Entries that matched a media-library copy — passed as an upgrade or rejected — now carry the copy's quality string (e.g. `2160p H.265 Atmos Dolby Vision`), so a notify template can render `upgrading over: {{index .Fields "library_quality"}}` and the run inspector shows the comparison.

### Fixed

- **HDR cache invalidates instantly when a file is replaced** ([#417](https://github.com/brunoga/pipeliner/pull/417)). Plex keeps the same item id when the file underneath is replaced — exactly the quality-upgrade case — so the deep-scan cache could grade an upgraded file by its old color range for up to the 30-day TTL, inconsistently with the listing-fresh resolution/codec. The cache key now includes the item's `updatedAt`: a replacement misses the cache and rescans that one item on the next index build.

**Why 1.28.0**: an additive field plus a cache-correctness fix. A minor bump per SemVer.

## [1.27.0] - 2026-09-17

HDR and Dolby Vision grading for the library filter.

### Added

- **`library` filter `deep_scan` option: HDR/Dolby Vision detection** ([#415](https://github.com/brunoga/pipeliner/pull/415)). Plex exposes HDR metadata only in per-item stream detail, so listings-based grading could not see it. With `deep_scan=True` the Plex backend resolves each copy's color range (Dolby Vision via `DOVIPresent`, HDR10 via `smpte2084`, HLG, SDR) through per-item detail calls — 8 in parallel, remembered in a persistent cache so only never-seen items ever cost a request; the account mode forwards the scan to every owned server. Jellyfin needs no deep scan (its listings carry the video range, now mapped into the same vocabulary). The payoff: a Dolby Vision release upgrades a known-SDR copy at equal resolution, an HDR10 release cannot displace a known-DV copy, and without deep scan the range stays unknown and never false-upgrades.

**Why 1.27.0**: an additive filter option and a new persistent cache bucket. A minor bump per SemVer.

## [1.26.0] - 2026-09-16

An API token for automation, and quality-aware library comparison.

### Added

- **API token for automation** ([#412](https://github.com/brunoga/pipeliner/pull/412)). The UI allows a single active session — every login kicks all others — so a scripted `/login` silently kicked the person using the UI (the cause of a "page stopped rendering" report). Set `PIPELINER_API_TOKEN` in the daemon environment and scripts can call the whole API with `Authorization: Bearer <token>` instead: no session created, none invalidated. Unset disables bearer auth.
- **`library` filter grades server copies by codec and audio** ([#413](https://github.com/brunoga/pipeliner/pull/413)). Plex/Jellyfin listings expose video codec, audio codec, and the audio profile (which names Atmos); the server-backed index now grades copies through the same quality vocabulary release names use, so a TrueHD-Atmos release passes as an upgrade over a plain copy at equal resolution. Upgrades are judged only on dimensions the library copy actually knows — a release merely naming a source (BluRay/WEB) or HDR never false-upgrades entries whose source/HDR are unknown (a latent hazard that also affected sparsely-named files on the filesystem backend).

**Why 1.26.0**: two additive features. A minor bump per SemVer.

## [1.25.1] - 2026-09-16

A connectivity fix for Plex servers unreachable by direct connection.

### Fixed

- **Plex account mode falls back to the Plex relay** ([#410](https://github.com/brunoga/pipeliner/pull/410)). A server whose port-forward only answers from inside its LAN (commonly a Windows Firewall rule scoped to the local subnet) was reported unreachable from the daemon host even though the Plex web app — running inside the LAN — reaches it fine. Server discovery now also requests Plex's relay connections; direct connections are still preferred, with the bandwidth-capped relay used only when everything direct failed, which is exactly when it is the only way through.

**Why 1.25.1**: a connectivity patch for the account mode shipped in 1.25.0. A patch bump per SemVer.

## [1.25.0] - 2026-09-16

One Plex sign-in for everything, Trakt-style.

### Changed

- **Plex sign-in moves to Settings and is shared by every Plex integration** ([#408](https://github.com/brunoga/pipeliner/pull/408)). The Sign-in-with-Plex flow now lives under **Settings → Plex Account** (beside Trakt Authorization) with a signed-in indicator, and the saved account token becomes a shared credential: the `library` filter and `library_refresh` sink gain an **account mode** — `backend="plex"` with no `url`/`token` spans every server you own, discovered via plex.tv — and the Tools Plex reconcile uses the same account (manual token paste remains as an override). The token is read per operation, so signing in after daemon start takes effect without a restart, and existing sign-ins carry over unchanged.

**Why 1.25.0**: additive account mode on two plugins plus the Settings-tab integration. A minor bump per SemVer.

## [1.24.0] - 2026-09-16

Sign in with Plex — no more hunting for tokens.

### Added

- **Sign in with Plex** ([#406](https://github.com/brunoga/pipeliner/pull/406)). The Plex reconcile tool no longer requires digging a token out of browser localStorage or a View XML URL: click *Sign in with Plex*, approve pipeliner in the plex.tv tab that opens, and the account token is fetched and saved automatically. This is the PIN "link" flow real Plex apps use — no password is entered in pipeliner and two-factor auth works unchanged. Pasting a token manually remains available as a fallback.

**Why 1.24.0**: an additive authentication feature. A minor bump per SemVer.

## [1.23.0] - 2026-09-15

The last piece of the discover-scale performance work: stop re-downloading immutable torrent files.

### Added

- **`metainfo_torrent` persistent metadata cache** ([#404](https://github.com/brunoga/pipeliner/pull/404)). Torrent files are immutable, yet every run re-downloaded every `.torrent` it saw — ~2000 fetches from the indexer per discover run, which strained jackett and the private tracker (and was the likely cause of the `504 Gateway Time-out` errors Deluge hit fetching its own adds through the same exhausted proxy). Parsed metadata is now cached by entry URL (`cache_ttl`, default 7 days), so re-runs skip the download for URLs seen before and only genuinely new releases are ever fetched. Visible in the Database tab as "Torrent Metadata Cache".

**Why 1.23.0**: an additive plugin option and a new persistent cache bucket. A minor bump per SemVer.

## [1.22.2] - 2026-09-15

A coverage fix for the batched scraping shipped in 1.22.1.

### Fixed

- **Full seed-verification coverage on single-hash-only trackers** ([#402](https://github.com/brunoga/pipeliner/pull/402)). The production run that validated 1.22.1's batching (2m13s, down from 21m30s) also revealed that some private trackers honor only one `info_hash` per scrape request and silently ignore the rest — only 78 of 1928 hashes were actually verified, with everything else falling back to unverified feed counts. When a multi-hash batch returns at most one answer, the tracker is now treated as single-hash-only and its unanswered hashes are re-scraped individually, eight in parallel — the same request count as the old serial path at a fraction of the wall-clock. Trackers that batch properly are unaffected.

**Why 1.22.2**: a correctness patch for the 1.22.1 scraping change. A patch bump per SemVer.

## [1.22.1] - 2026-09-15

A performance release: seed verification at discover scale in seconds, not hours.

### Changed

- **Tracker scrapes are batched and parallel; `.torrent` fetches are concurrent** ([#400](https://github.com/brunoga/pipeliner/pull/400)). A discover-scale run (1928 entries) spent 7m26s in `metainfo_torrent` and 11m44s in `torrent_alive`, both processing entries one at a time — one HTTP fetch or one tracker scrape (with a 15-second failure timeout) each. Both the UDP tracker protocol and the HTTP scrape convention natively support many info hashes per request, so `torrent_alive` now groups entries by tracker and sends up to ~70 hashes per request, distinct trackers in parallel — ~2000 scrapes become ~30 requests. `scrape_timeout` now bounds each tracker request rather than each entry. `metainfo_torrent` downloads `.torrent` files with bounded parallelism (new `concurrency` key, default 4, max 32). Per-entry semantics — feed fast path, `verify`, fallbacks — are unchanged.

**Why 1.22.1**: a performance patch (plus one additive tuning key) for the seed-verification path shipped in 1.22.0. A patch bump per SemVer.

## [1.22.0] - 2026-09-15

A hardening-and-tooling release: seed-count verification, a Plex reconcile tool, config history with rollback, database backups, upgrade windows, and better failure visibility — plus several metadata-selection fixes.

### Added

- **`torrent_alive` `verify` option** ([#391](https://github.com/brunoga/pipeliner/pull/391)). Indexer-reported seed counts can be stale or phantom — a rare release claiming two long-gone seeders passed `min_seeds`, got added to the client, and sat at 0% until the janitor purged it. `verify=True` forces a live tracker scrape even when the feed provides a count; the scrape result wins, with the feed count only as a fallback when scraping is impossible. Pair with `metainfo_torrent` upstream so `.torrent` entries have a hash to scrape. Also fixes the docs, which called the plugin `torrentalive` (the registered name is `torrent_alive`) and listed only one of its four config keys.
- **Plex reconcile tool** ([#392](https://github.com/brunoga/pipeliner/pull/392)). New Tools-tab tool that compares the movies download tracker against your actual Plex libraries and lists titles marked as downloaded that are absent from Plex — the ones silently blocked from re-download. Paste a Plex account token once (remembered): servers are discovered via plex.tv (no URLs needed), connections probed in parallel, and all movie libraries read. 3D tracker entries only match libraries named "3D", matching is forgiving ("&" ≡ "and", subtitle prefixes, ±1-year drift), and selected rows can be forgotten in bulk so the titles retry. If any owned server is unreachable the reconcile aborts rather than mislabeling its whole library as missing.
- **Config version history with two-click rollback** ([#397](https://github.com/brunoga/pipeliner/pull/397)). Every successful save snapshots the config it replaces (last 20 kept); a History button in the config toolbar loads any version into the text editor for review, and Save & Reload applies it. A rollback snapshots the config it replaces, so it is itself undoable.
- **Database backup download** ([#396](https://github.com/brunoga/pipeliner/pull/396)). A 💾 button at the bottom of the Database sidebar streams a consistent snapshot of the whole store (trackers, caches, download log) taken live via `VACUUM INTO` — no daemon stop, no WAL-copy races.
- **`upgrade_window` option for `movies` and `series`** ([#395](https://github.com/brunoga/pipeliner/pull/395)). Quality upgrades used to be accepted forever — a 2160p re-release years later re-downloaded a film long since watched. The new duration option limits upgrades to a window after the first download; outside it the entry is rejected as already downloaded. Unset keeps the old unlimited behavior.
- **Recent-failures strip on the dashboard** ([#398](https://github.com/brunoga/pipeliner/pull/398)). The newest entries from the durable failure log (dead torrents purged by the janitor, refused downloads) now surface below the task grid, so a failure is seen without opening a tool. Renders nothing when the log is clean; full history stays in Tools → Failure log.

### Fixed

- **Metadata plugins no longer claim `enriched` on unavailable detail data** ([#393](https://github.com/brunoga/pipeliner/pull/393)). When a TMDb detail / TVDB extended fetch failed with nothing cached, entries proceeded genre-less but marked enriched — so genre-gated branches silently dropped them. `enriched` is now left unset on that path; a downstream `require(["enriched"])` holds the entry for the next run (safe: the seen filter learns URLs at commit time only).
- **`metainfo_tvdb`/`metainfo_trakt` prefer exact title matches** ([#394](https://github.com/brunoga/pipeliner/pull/394)). Both took the first relevance-ranked search result, so a same-name spin-off or companion entry that outranks the actual title got selected — the TV analog of the 1.20.2 X2 fix. Selection now prefers an exact normalized title match, falling back to the first result.

**Why 1.22.0**: several additive features (plugin options, new tools, dashboard/config UI) alongside metadata-selection fixes. No breaking changes; existing configs behave identically. A minor bump per SemVer.

## [1.21.4] - 2026-09-13

The movie counterpart to the 1.21.3 TVDB genre-resilience fix.

### Fixed

- **`metainfo_tmdb` keeps genres when the detail fetch fails transiently** ([#389](https://github.com/brunoga/pipeliner/pull/389)). Same failure mode as 1.21.3, for movies: a film's genres, runtime, cast, and content rating come only from TMDb's *detail* endpoint, so a transient error there degraded enrichment to the partial search result and silently blanked genres for that run. `fetchDetail` now serves the last-known detail via the stale cache read (`cache.Peek`) on a live-fetch failure, only degrading to search data when nothing was ever cached.

**Why 1.21.4**: a correctness patch extending the TVDB genre-resilience fix to TMDb; no config changes. A patch bump per SemVer.

## [1.21.3] - 2026-09-13

A TVDB fix so a transient API blip no longer strips a show's genres.

### Fixed

- **`metainfo_tvdb` keeps genres when the extended fetch fails transiently** ([#387](https://github.com/brunoga/pipeliner/pull/387)). Genres and reliable language come only from TVDB's *extended* endpoint — the search endpoint returns `genres: null`. When the extended fetch hit a transient error or rate-limit, the plugin fell back to the genre-less search data while still marking the entry enriched, silently blanking a show's genres for that run. That defeated genre-based filters (a real Sci-Fi/Fantasy show could be dropped by an auto-favorite gate) and blanked notification emails. `fetchExtended` now serves the last-known extended record on a live-fetch failure — via a new stale-read (`cache.Peek`, which ignores TTL and survives restarts) — only degrading to search-only data when nothing was ever cached.

**Why 1.21.3**: a correctness patch for TVDB enrichment resilience; no config changes. A patch bump per SemVer.

## [1.21.2] - 2026-09-13

A dashboard fix: the run history opens in a modal instead of expanding the card.

### Changed

- **Task run history opens in a floating modal** ([#385](https://github.com/brunoga/pipeliner/pull/385)). Clicking a card's **"Runs ▸"** pill expanded the history inline, which reflowed the grid and — once a task had more than ~11 runs — showed an odd inner scrollbar (the panel was height-capped). It now opens the run list in a floating modal anchored to the page, so nothing reflows and there's no inner scrollbar. The run inspector reuses the same modal and stacks above the list, so **inspect** opens the trace on top; Escape closes the topmost. Both live outside the task grid, so the 10-second poll never wipes them.

**Why 1.21.2**: a web-UI refinement to the run-history interaction; no config changes and no effect on pipeline execution. A patch bump per SemVer.

## [1.21.1] - 2026-09-13

A grab-record fix so failed downloads with no upstream info-hash are retried.

### Fixed

- **Failed torrents are un-tracked even when no upstream plugin resolved the info-hash** ([#383](https://github.com/brunoga/pipeliner/pull/383)). The Deluge sink keyed its grab record by the entry's locally-known info-hash (from a magnet URL or an upstream `metainfo_torrent`/`metainfo_magnet`). A pipeline that never resolves the hash — e.g. `movies-3d-discover`, a discover chain with no `metainfo_torrent` — left it empty, so **no grab record was written**. When such a torrent later stalled and the janitor removed it, `mark_failed` couldn't walk the info-hash back to the release: it logged "no grab record for hash …" and, crucially, could not un-track the movie — so the movies tracker kept it marked as downloaded and it was **never retried**. The sink now keys the grab record by the info-hash Deluge returns from `add_torrent_url`/`add_torrent_magnet`, which always matches what the janitor sees later, falling back to the entry's hash only when the daemon returns none. Also corrected the `grabs`/`mark_failed` package docs that listed only the transmission and qbittorrent sinks as grab-record writers.

**Why 1.21.1**: a correctness patch for grab recording and failed-download retry; no config changes. A patch bump per SemVer.

## [1.21.0] - 2026-09-13

A floating run inspector plus a janitor fix for torrents that stall part-way.

### Added

- **Run inspector opens in a floating modal** ([#381](https://github.com/brunoga/pipeliner/pull/381)). Clicking **Inspect** on a run used to expand a panel inline inside the task card, which the dashboard's 10-second poll wiped on every refresh (the card is re-rendered each cycle). The inspector now opens in a floating modal anchored to the page, so a refresh can no longer close it; dismiss it with the backdrop, the ✕, or Escape. The run-history affordance is also clearer — the bare chevron is now a labeled **"Runs ▸"** pill that highlights on hover — and the **inspect** button is no longer truncated in a tight history line.

### Fixed

- **The janitor now cleans up torrents that stall part-way through** ([#380](https://github.com/brunoga/pipeliner/pull/380)). `torrent_failed` only treated a downloading torrent as dead when its progress was exactly 0%, so a torrent that reached, say, 50% and then stalled was considered healthy forever and never purged. It is now judged by inactivity regardless of how far it got: no activity for `stall_timeout` means failed, whether at 0% or 50%. A fully-downloaded torrent (100%) is never removed even if the client still briefly labels it "downloading". For the Deluge backend — which has no absolute last-activity timestamp — `LastActivity` is now derived from `time_since_download`/`time_since_upload` so a genuinely-progressing slow download keeps a fresh clock and is never flagged.

**Why 1.21.0**: an additive web-UI feature (the floating run inspector) alongside a janitor correctness fix. No config changes. A minor bump per SemVer.

## [1.20.3] - 2026-09-13

A movie dedup fix for tracker records that were saved without a year.

### Fixed

- **A movie tracked without a year is no longer re-downloaded once its year is known** ([#377](https://github.com/brunoga/pipeliner/pull/377)). When a movie's first download happened before its release year could be enriched (from TMDb/Trakt), its tracker record was stored with year 0. A later release carrying a real year then slipped past dedup: `IsSeen` falls back to a ±1-year drift check, and `|0 − 2026| = 2026` is well outside tolerance, so the movie downloaded again — and was never even considered for a quality upgrade. A year of 0 on either side is now treated as "unknown, therefore compatible" (matching the rule the movie *matcher* already uses), so the year-0 record still gates the later release. This also fixes a quieter gap: a yearless incoming release that was already tracked skipped the upgrade comparison, so a higher-quality yearless rip was rejected as "already downloaded" instead of accepted as an upgrade.

**Why 1.20.3**: a dedup-correctness patch for the movie tracker; no config changes and no effect on which releases match. A patch bump per SemVer.

## [1.20.2] - 2026-09-12

A follow-up to the TMDb enrichment fix in 1.20.0, for same-year lookalikes.

### Fixed

- **TMDb enrichment prefers the film whose title matches the release** ([#374](https://github.com/brunoga/pipeliner/pull/374)). The year-preference picker from [#368](https://github.com/brunoga/pipeliner/pull/368) still chose the wrong entry when a same-year companion piece shared the film's name: a release named `X2 2003` enriched as "X2 Global Webcast Highlights" — a 17-minute 2003 documentary about the film — because both share primary release year 2003 and TMDb's popularity-ranked search returned the featurette first. Enrichment now restricts to the searched year (keeping the 1.20.0 re-release disambiguation), then prefers a result whose title or original title matches the searched title exactly, breaking ties by popularity — so `X2` wins over `X2 Global Webcast Highlights`, and even when no title matches exactly the real film still outranks a low-signal companion piece. (As before, the downloaded file itself was correct; only the metadata was wrong.)

**Why 1.20.2**: a metadata-correctness patch for TMDb result selection; no config changes and no effect on which releases are grabbed. A patch bump per SemVer.

## [1.20.1] - 2026-09-01

A fan-out execution fix that caused duplicate downloads.

### Fixed

- **No duplicate downloads when a tracked pipeline fans out to a reject branch** ([#372](https://github.com/brunoga/pipeliner/pull/372)). A `premiere`/`series`/`movies` entry could be downloaded twice on consecutive runs (observed as a new TV premiere grabbed once at 4:00 and again at 5:00 as a different release). On a fan-out, the executor gave the first downstream branch the producer's original entry objects while other branches got clones; when that first branch rejected the entry — e.g. a reject-all condition or a genre-gate branch fanning out alongside the download path — it flipped the producer's own copy to Rejected, so the commit phase skipped recording it even though another branch had already downloaded it, and the next run re-downloaded. Fan-out now clones every branch, and the commit records an entry only if it actually reached a sink in some branch (and wasn't failed) — so it is recorded exactly once, while an entry rejected before any sink stays retryable.

**Why 1.20.1**: a correctness patch for the DAG executor's commit phase. No config changes; existing pipelines behave the same, minus the duplicate grabs. A patch bump per SemVer.

## [1.20.0] - 2026-09-01

Custom node labels in the visual editor, plus a TMDb enrichment fix that was picking the wrong film for re-released titles.

### Added

- **Custom node labels** ([#370](https://github.com/brunoga/pipeliner/pull/370)). Generic plugins like `condition` and `require` appear many times in a config and all read as the same plugin name on the canvas. Each node's parameter panel now has an optional **Label** field: the label becomes the node's title (with the plugin name kept as a small subtitle), so a node can read "Match sci-fi and fantasy" instead of just "condition". It is stored as a `# pipeliner:label …` comment above the node and round-trips like the existing position/comment annotations. Purely cosmetic — no effect on execution.

### Fixed

- **TMDb enrichment prefers the film whose year matches the release** ([#368](https://github.com/brunoga/pipeliner/pull/368)). A release named after a re-release year enriched as the wrong film: TMDb's `year` search filter also matches films merely re-released that year (a 2018 40th-anniversary UHD of the 1978 "Halloween" matches year=2018), and results are popularity-ranked, so the most popular match — the famous original — was chosen over the year that was actually searched. Enrichment now selects the result whose primary release year equals the searched year when one exists, so a "Halloween-2018" release enriches as the 2018 film. (The downloaded file itself was always correct; only the metadata/tracker/folder year was wrong.)

**Why 1.20.0**: an additive visual-editor feature (node labels) alongside the TMDb enrichment fix. Web-UI/metadata only; no config changes and no effect on which releases are grabbed. A minor bump per SemVer.

## [1.19.1] - 2026-09-01

A throughput fix for the live web log during heavy pipeline runs.

### Fixed

- **Live web logs no longer drop lines during large pipeline runs** ([#365](https://github.com/brunoga/pipeliner/pull/365)). A big run (e.g. `movies-3d` with many entries and stages) spikes the log rate to thousands of lines per second, which overran the live log stream. The chain: the browser rendered each line into the DOM synchronously (append + scroll + window-cap per line), stalling the main thread and applying TCP backpressure to the SSE stream, which filled the server's small per-subscriber buffer and forced it to drop lines. All three links are addressed — the SSE writer now drains the channel and flushes once per batch instead of once per line, the per-subscriber buffer is much larger, and the client coalesces live lines into a single DOM append per animation frame. (Nothing was ever lost from the on-disk log; only the live view dropped lines, and it could already backfill via `/api/logs/after` — now it keeps up without needing to.)

**Why 1.19.1**: a bug-fix patch for the live-log stream; web-UI only, no config changes, no effect on pipeline execution. A patch bump per SemVer.

## [1.19.0] - 2026-09-01

Two visual-editor improvements: centralized configs (env()/shared-dict definitions) now survive a visual-editor round-trip, and a one-click layout tidy.

### Added

- **Definitions (preamble) preservation and panel** ([#362](https://github.com/brunoga/pipeliner/pull/362)). Configs that centralize secrets and shared settings as module-level definitions above the pipelines — `API_KEY = env("API_KEY")`, a shared `SMTP = {…}` dict, etc. — now round-trip through the visual editor. The definition block is re-emitted verbatim on save, and any node value that references a definition (`api_key=API_KEY`, `config=SMTP`, `list=[MY_LIST]`, and references inside a `discover` search or `series` list) round-trips as that reference rather than being re-inlined as the resolved literal. The server returns reference-aware config values by parsing the Starlark AST, so even multi-line notify `body` templates don't confuse it. A new **≡ Definitions** toolbar button surfaces the preamble for viewing and editing without leaving the visual editor. (One edge case remains: a whole top-level `list=[MY_VAR]` where the entry itself is a bare variable is expanded on a visual save — wrap it in a `def` helper, which round-trips verbatim, or edit that node in the text view.)

- **"Tidy" layout button** ([#363](https://github.com/brunoga/pipeliner/pull/363)). A **⇉ Tidy** button in the visual-editor toolbar re-arranges the pipeline in view left-to-right in execution (DAG) order — columns by depth, with search/list/route sub-nodes placed around their parents — for when nodes end up scattered after edits or from a config with messy saved positions. It affects only the active pipeline (others just reflow their vertical stacking) and a single Undo restores the previous layout.

### Fixed

- **The visual editor no longer corrupts a centralized config on save** ([#362](https://github.com/brunoga/pipeliner/pull/362)). Moving a node and saving used to drop the top-level definition block and leave the nodes referencing an undefined name (`config: <input>:8:42: undefined: JACKETT_API_KEY`), and would have re-inlined the resolved secrets into every node that referenced a variable. Both are fixed by the preamble preservation and reference-aware values above.

**Why 1.19.0**: two additive visual-editor features (the Definitions panel and the Tidy button) alongside the centralized-config save fix. Web-UI only; no config changes and no effect on running pipelines. A minor bump per SemVer.

## [1.18.1] - 2026-09-01

A single Deluge fix, found while wiring up a torrent-janitor pipeline.

### Fixed

- **Deluge: connect deluge-web to its daemon before issuing `core.*` RPC calls** ([#360](https://github.com/brunoga/pipeliner/pull/360)). deluge-web's JSON-RPC only exposes `web.*` methods until it is connected to a daemon host — every `core.*` call returns `RPC error: Unknown method` until then, and deluge-web does not auto-connect for programmatic clients (only when a browser opens the WebUI). The `torrent_session` source therefore failed with `deluge: get_torrents_status: RPC error: Unknown method`. After `auth.login`, both the shared torrent client (`torrent_session`/`torrent_control`) and the Deluge download sink now check `web.connected` and, if needed, run `web.get_hosts` → `web.connect` before any `core.*` call. This also fixes a latent bug in the sink: adds previously only succeeded while a browser happened to have the WebUI connected, so downloads are now reliable regardless of WebUI state.

**Why 1.18.1**: a bug-fix patch. No config changes; existing pipelines behave the same, just reliably against a disconnected deluge-web. A patch bump per SemVer.

## [1.18.0] - 2026-09-01

Sharpens the stale-favorite watchdog from 1.16.0 — which, on a real trace store, drowned its one true signal in hundreds of false positives — and gives the diagnostic tools a home of their own.

### Changed

- **Diagnostic tools moved to a top-level Tools tab** ([#356](https://github.com/brunoga/pipeliner/pull/356)). The seven tools — Match tester, Quality tester, Mark as downloaded, Trace search, Download history, Stale favorites, Failure log — were wedged into the Database tab's sidebar as synthetic fake-"bucket" entries. They aren't database buckets, they're diagnostics, and the suite had grown enough to stand on its own, so they now live in their own **Tools** tab alongside Dashboard / Config / Database / Settings. The Database tab holds only Trackers and Caches. The tools themselves are unchanged.

### Fixed

- **Stale-favorite watchdog no longer floods with false positives** ([#355](https://github.com/brunoga/pipeliner/pull/355)). Validated against a real trace store (21k occurrences, 1090 favorites), the report listed 517 favorites — essentially all noise — where one was genuine. Three causes, now fixed: (1) `discover`/search pipelines emit a result per favorite every run and leave it *undecided* (the real download happens elsewhere), so the entire discover list read as "never accepted" — undecided occurrences are now ignored, since only a terminal block (rejected/failed) is evidence of stuckness; (2) an absolute edit-distance ceiling linked unrelated titles that share no words (*fbi*↔*vigil*, *fallout*↔*furious*) — a near-miss now requires a punctuation-only normalization gap or a distance within a quarter of the title length; (3) a favorite whose repeats were rejected as "already downloaded"/"already seen" was already acquired, so those — plus an accept or a silent consume — now mark it healthy rather than stuck.

**Why 1.18.0**: a user-facing navigation change (the Tools tab) alongside a substantial correctness fix to the watchdog. No config changes and no changes to the tools' own behavior. A minor bump per SemVer.

## [1.17.2] - 2026-09-01

A second fix for the stale-favorite watchdog: it was correlating favorites against pipelines that never use them.

### Fixed

- **Stale-favorite watchdog scopes correlation to the pipelines that use each list** ([#353](https://github.com/brunoga/pipeliner/pull/353)). The watchdog unioned every favorite (the series and movies list caches together) and correlated them against occurrences from *every* pipeline. So a TV-only favorite — e.g. one resolved from `tvdb_favorites`, which only feeds `series` pipelines — was matched against a movies pipeline's occurrences and reported as stuck citing a nonsensical movies-gate reason (`missing required field: video_year`). Correlation is now scoped by media kind: a series-list favorite is only matched against occurrences from tasks with a `series` node, and a movie-list favorite only against tasks with a `movies` node; a pipeline that filters neither is excluded entirely (which also keeps the watchdog pipeline's own output out of detection). The task-to-media-kind map is derived from the config graphs when tasks are (re)built and persisted to the store, so both the `⚠️ Stale favorites` web panel and the `stuck_favorites` source plugin scope identically; an older database with no map falls back to the previous all-kinds behavior.

**Why 1.17.2**: a bug-fix patch removing false stuck-favorite reports caused by cross-media correlation, completing the 1.16.0 watchdog. No config changes; the scoping map is populated automatically on daemon start and reload. A patch bump per SemVer.

## [1.17.1] - 2026-09-01

A single performance fix for the stale-favorite watchdog shipped in 1.16.0, which timed out on a real trace store.

### Fixed

- **Stale-favorite watchdog no longer times out on a real trace store** ([#351](https://github.com/brunoga/pipeliner/pull/351)). The **Database → Tools → ⚠️ Stale favorites** panel (`GET /api/watchdog/stuck`) returned a `504 Gateway Time-out` behind a reverse proxy. `watchdog.Detect` ran `match.Probe` once per trace occurrence, and each probe computes Levenshtein + fuzzy-match + punctuation-strip against every favorite — `O(occurrences × favorites × length²)`, billions of operations on a store holding tens of thousands of occurrences across the kept runs and hundreds of favorites (further inflated because the series and movies list caches are unioned with duplicates). Favorites are now deduped by normalized name and year, and both the show-name parse and the nearest-favorite association are memoized, so the expensive probe runs once per distinct show name rather than once per occurrence. Results are identical; a 20k-occurrence / 301-favorite benchmark drops from seconds to ~12ms.

**Why 1.17.1**: a bug-fix patch making the 1.16.0 stale-favorite watchdog usable on production-scale trace stores. No behavior change — the detection results are identical, only far faster — and no config changes. A patch bump per SemVer.

## [1.17.0] - 2026-08-31

A follow-on to the 1.16.0 diagnostics suite, driven by three concrete problems: entries that failed at a sink left no lasting trace, CAM movies slipped past a `webrip+` source floor, and managed Trakt tokens occasionally lost authentication. The first two came straight out of dogfooding the new tools.

### Added

- **Durable failure audit log** ([#347](https://github.com/brunoga/pipeliner/pull/347)). The download log records successes; this records entries that *failed* at a sink — a torrent client refusing the add, a download or `exec` error — as opposed to entries routinely rejected by a filter (high-volume feed churn, deliberately not logged). It is the permanent counterpart to the run inspector's traces, which are bounded to the last few runs, so it answers "why did this fail last month?" long after the trace has been evicted. Failed entries are captured centrally from every real run (dry-runs skip sinks and produce none), with the failing node resolved from the run trace. Surfaced via `pipeliner failures ["<title>"]` (recent failures, or a title/reason search) and a **Database → Tools → ❌ Failure log** panel (`GET /api/failures`). Recorded from this release forward.

- **Trakt token status and failure detection** ([#349](https://github.com/brunoga/pipeliner/pull/349)). The **Settings** tab now shows the health of the stored Trakt token — authorized with its relative expiry, expiring, or a red *needs re-authorization* — so a lapsed token is visible before it breaks a pipeline. When an automatic refresh is rejected by Trakt (the refresh token was revoked, a dead end no retry can fix), pipeliner records the failure and the badge turns red with the reason; any successful re-authorization or refresh clears it automatically. Exposed via `GET /api/trakt/status`. This is detection and clear signalling, not auto-repair — re-authorization still requires approving the device code on Trakt.

### Fixed

- **A mislabeled CAM tagged `WEB` is no longer parsed as `WEB`** ([#348](https://github.com/brunoga/pipeliner/pull/348)). `quality.Parse` took the leftmost source token, so a cinema recording that also stuffs a higher tag into its name — `Movie.2024.1080p.WEB.CAM.x264`, `Movie 2024 WEBRip CAM x264` — parsed as WEB/WEBRip and sailed past a `webrip+` spec, downloading CAMs. Parse now scans every source token: a theatrical/pre-release marker (CAM/TS/SCR) dominates any co-occurring higher tag — you can't upgrade a cinema cap by adding "WEB" to the name — and otherwise the highest legitimate token wins, which also fixes `BluRay Remux` resolving to BluRay instead of Remux. Found by dogfooding the new `pipeliner quality` tester.

- **Managed Trakt tokens no longer lose authentication under concurrent refresh** ([#349](https://github.com/brunoga/pipeliner/pull/349)). Trakt rotates the refresh token on every successful refresh and invalidates the previous one. `GetValidAccessToken` had no locking, and the trakt source/sink list, calendar, and metainfo plugins each call it independently — so two hitting the pre-expiry refresh window in the same run could consume each other's token and break auth until a manual re-auth. Refresh is now serialized per client ID with a re-check after locking, so exactly one refresh happens per rotation and concurrent callers reuse the freshly-saved token. A rejected refresh (HTTP 401/400) is also distinguished from a transient failure so a dead token surfaces immediately instead of hiding behind a still-valid access token.

**Why 1.17.0**: two additive features (the failure audit log and Trakt token-status visibility) alongside two bug fixes (CAM source parsing, Trakt refresh race). No breaking changes and no config changes; the failure log begins recording from this release. A minor bump per SemVer.

## [1.16.0] - 2026-08-31

A suite of diagnostic and operations tooling, prompted by the Star Trek: Strange New Worlds investigation in 1.15.1/1.15.2 — where a punctuation-normalization bug made an episode silently fail to download for weeks. Each addition removes a step of that investigation: probing why a title does or doesn't match, seeing which quality dimension a release fails, marking or forgetting tracker entries safely, inspecting migrations before they run, querying download and per-run history, and being alerted when a favorite goes quiet. The interactive tools live together under **Database → Tools** in the web UI.

### Added

- **Match probe — diagnose why a title does or doesn't match a list** ([#338](https://github.com/brunoga/pipeliner/pull/338)). `pipeliner match "<title>" [candidate ...]` (and a **Database → Tools → 🔍 Match tester** panel, and `POST /api/match/test`) applies the same normalization the `series`/`movies` filters use, reports a `MATCH`/`NO MATCH` verdict, and ranks the non-matching candidates by edit distance so the nearest near-miss leads — flagging year mismatches and punctuation-only differences distinctly. This is the tool that would have turned the SNW colon hunt into ten seconds. The CLI can probe against titles you pass or, with `--list`, against a resolved title-list cache; the web tester can run against the live list inside the daemon.

- **Quality-spec tester** ([#339](https://github.com/brunoga/pipeliner/pull/339)). `pipeliner quality "<title>" ["<spec>"]` (and a **🎚 Quality tester** panel, and `POST /api/quality/test`) parses a release title into its quality and reports, dimension by dimension, whether it satisfies a spec — so when a download is unexpectedly dropped at a `quality` node you see exactly which dimension failed (`resolution: 1080p+ vs 720p ✗`) instead of a log dive. Built on a new `Spec.Explain` that mirrors `Spec.Matches` exactly.

- **Config lint for glob-metacharacter footguns in static lists** ([#340](https://github.com/brunoga/pipeliner/pull/340)). Because `Normalize` now preserves the `filepath.Match` metacharacters so intentional patterns like `Star Wars*` work, a `series`/`movies` static-list title with a literal `?` (a show actually titled "Whose Line Is It Anyway?") or a stray `[` silently becomes a wildcard. `pipeliner check` and the visual editor now emit an advisory warning when a static entry carries an unescaped `?` or `[`, or is a malformed pattern that can never match. `*` is not flagged — prefix/suffix wildcards are a documented feature.

- **Tracker mark-as-downloaded and forget** ([#341](https://github.com/brunoga/pipeliner/pull/341)). `pipeliner tracker mark-series|forget-series|mark-movie|forget-movie` (and a **✅ Mark as downloaded** panel, and `POST /api/db/series|movies/mark`) seeds the tracker with a title as already-downloaded — for episodes/movies acquired outside pipeliner — so it is never grabbed, the inverse of deleting a tracker row to force a re-download. The show/movie name is normalized and the episode ID canonicalized (a new `series.CanonicalEpisodeID` accepts `S4E5`, `4x05`, `EP12`, and dates) exactly as the filters do, so manually-created records key identically to pipeline-written ones.

- **Cross-run trace search by title** ([#342](https://github.com/brunoga/pipeliner/pull/342)). A **🧭 Trace search** panel (and `GET /api/traces/search`) scans every kept run trace for a title and shows what happened to it each time — accepted, rejected with reason, deduped, or failed — newest first. This is recent cross-run history the single-record trackers can't provide.

- **Migration pre-flight: status, backup, and apply** ([#343](https://github.com/brunoga/pipeliner/pull/343)). Migrations run automatically when the daemon opens the database, which made the 1.15.2 tracker-key migration an opaque, un-backable startup step. `pipeliner migrate` now shows the schema version and applied/pending list read-only by default, `--backup <file>` writes a consistent snapshot (SQLite `VACUUM INTO`) you can copy back to roll back, and `--apply` runs pending migrations and lists what ran.

- **Download history log and query** ([#344](https://github.com/brunoga/pipeliner/pull/344)). The `series`/`movies` trackers keep only the latest record per item — a quality upgrade overwrites it — so "was this downloaded more than once?" was unanswerable. A new append-only log, written from the same commit path that advances the trackers, records each confirmed download. `pipeliner downloaded "<title>"` (and a **📥 Download history** panel, and `GET /api/downloads`) groups the matches per item and shows how many times each was grabbed (a count above one is a quality upgrade), whether it is still tracked, and each download's date, quality, and pipeline. History is recorded from this release forward.

- **Stale-favorite watchdog** ([#345](https://github.com/brunoga/pipeliner/pull/345)). Inverts the SNW failure mode — a favorite silently failing to download with nothing to flag it. A new `stuck_favorites` source plugin (pipe it into `notify` on a schedule for real alerts) and a **⚠️ Stale favorites** panel (and `GET /api/watchdog/stuck`) correlate the resolved favorite lists with the run traces and report favorites whose candidates kept appearing but were never accepted. Candidates are associated with their nearest favorite by edit distance, so a normalization gap still links a release to the intended favorite while feed noise is excluded; a reported distance of 0 means the favorite matched but candidates were rejected downstream (quality/tracking), while a positive distance points at a matching problem.

**Why 1.16.0**: a batch of additive diagnostic and operations features — new CLI subcommands, web Tools panels, one new source plugin, and supporting store/trace/cache methods — plus one advisory config-lint warning. No breaking changes and no config changes; existing pipelines behave identically, and the new download log begins recording from this release. A minor bump per SemVer.

## [1.15.2] - 2026-08-21

### Fixed

- **Existing tracker entries are migrated to the punctuation-stripped normalization** ([#335](https://github.com/brunoga/pipeliner/pull/335)). The 1.15.1 matching fix changed how titles normalize, but `series` and `movies` tracker rows were already keyed by the old form — e.g. `star trek: strange new worlds|S04E05`, `furiosa: a mad max saga|2024`, `american dad!|S21E01`. After upgrading, the new normalized lookup key would miss those rows, so an already-downloaded show or movie looked unseen and could re-download (in the `series` filter's `follow` mode, a whole available run at once). A new store migration (version 3) rewrites the affected keys in both tracker buckets to the new normalized form — preserving the `|episode` / `|year[|3d]` suffix, rewriting the embedded name field, and merging any collision by keeping the record with the later `downloaded_at`. It mirrors the version-1 migration that did the same when `Normalize` began lowercasing, and freezes its normalization inline so replays stay deterministic. Runs automatically on startup, so upgrading is the fix — no manual database changes and no spurious re-downloads.

**Why 1.15.2**: a bug-fix patch completing 1.15.1 — without the data migration, that release would re-download already-tracked shows and movies whose titles contain punctuation. The migration is idempotent, versioned, and touches only stale tracker keys. A patch bump per SemVer.

## [1.15.1] - 2026-08-21

### Fixed

- **Shows whose title contains punctuation are matched again** ([#333](https://github.com/brunoga/pipeliner/pull/333)). `match.Normalize` mapped only `.`, `_`, and `-` to spaces and left every other punctuation mark intact, so a favorited or tracked show whose canonical title carried a colon, apostrophe, comma, etc. could never match the punctuation-stripped name a scene-release torrent uses. TheTVDB lists "Star Trek: Strange New Worlds"; the torrent is "Star Trek Strange New Worlds", and the retained colon made the `series` filter reject every release with `show not in list` while colon-free favorites matched normally. `Normalize` now reduces all incidental punctuation to spaces (dropping apostrophes outright so `Marvel's` → `marvels`), while preserving the `filepath.Match` glob metacharacters (`* ? [ ] \`) that static list patterns such as `Star Wars*` rely on. The `movies`, `trakt`, and `bluray_releases` matchers share the same helper and benefit identically. Note: the `series` list cache holds pre-normalized entries for its TTL (default 1h), so a running instance picks up the fix on the next list refresh.

**Why 1.15.1**: a bug-fix patch — it corrects title matching for punctuated show names (a class of favorites that silently never downloaded) with no new features and no config changes. A patch bump per SemVer.

## [1.15.0] - 2026-08-07

### Added

- **Notify backend config fields can be promoted to function parameters** ([#330](https://github.com/brunoga/pipeliner/pull/330)). Inside the visual function editor, a notify backend's config fields (an email SMTP password, the Pushover token, …) now offer the same `→ param` button as top-level fields, so a credential can be exposed as a function parameter through the UI. The 1.14.0 notifier-config feature suppressed this because promotion targeted the node's top-level config key while these fields live in the nested `config={}` dict; promotion now routes the nested field to a raw-expression parameter reference (`config={"password": paramName}`) that appears in the function signature and at call sites. Unlinking reverses it, and a parameter still referenced by another node is not removed.

### Fixed

- **Function bodies with multi-line statements are no longer dropped by the visual editor** ([#330](https://github.com/brunoga/pipeliner/pull/330)). The function-body parser was line-based, so a node call whose arguments wrapped across lines — which a long `config={…}` dict essentially always does — parsed to nothing, leaving the whole function body empty and uneditable when opened in the visual editor (existing multi-line sample-config functions included). A quote- and comment-aware bracket-depth check now joins continuation lines until the statement's brackets balance. This was surfaced by, and is a prerequisite for, the notify-field promotion above.

**Why 1.15.0**: a user-facing capability — notifier credentials in functions are now parameterizable through the UI — plus the multi-line function-body parsing fix it depends on. Additive: existing configs are unaffected, and the fix only makes previously-uneditable functions editable. A minor bump per SemVer.

## [1.14.1] - 2026-08-07

### Fixed

- **Function editor no longer corrupts `env()`/parameter values in a node's config** ([#328](https://github.com/brunoga/pipeliner/pull/328)). The visual function-body parser flattened any non-literal value — a function parameter, an `env()` call, any expression — into a plain string at every nesting depth, and the serializer re-quoted it. Opening and saving a `def` helper whose notify config used `config={"password": env("SMTP_PASS")}` (a credential) therefore rewrote it to the literal string `"env(\"SMTP_PASS\")"`, leaking or breaking the secret; the same flaw hit top-level `env()` in function bodies. A raw-expression value type now round-trips such expressions verbatim through the two choke points (`fnParseLiteral` on parse, `valToStar` on serialize), so parameters, `env()` calls, and arbitrary expressions survive at any depth in function bodies and call sites. The param panel renders these fields read-only (showing the expression) so an inline keystroke can't silently overwrite them; edit them in the text config. Follow-up to the notifier-config-in-the-UI feature (1.14.0), which surfaced the case for notify credentials. Includes ripple fixes so a raw expression renders as its source text — never `[object Object]` — in the canvas node summary, list tags, and the condition rule editor.

**Why 1.14.1**: a bug-fix patch on top of 1.14.0 — it corrects a data-corruption path (an `env()` credential silently becoming a literal string) with no new features and no behaviour change for configs that don't edit such functions in the visual editor. A patch bump per SemVer.

## [1.14.0] - 2026-08-07

### Added

- **Notifier backend config is editable in the visual editor** ([#326](https://github.com/brunoga/pipeliner/pull/326)). The `notify` sink dispatches to a backend (`email`, `webhook`, `pushover`) via `via=`, but those backends register through `notify.Register` rather than `plugin.Register`, so their config keys never reached `/api/plugins` — the visual editor showed no fields for them, and settings like an email account's SMTP `username`/`password` were only editable by hand in the nested `config={}` dict of the text config. Notifier descriptors now carry a `Schema`, a new `GET /api/notifiers` endpoint exposes it, and the editor uses it: `via` becomes a dropdown of the registered backends, and choosing one renders that backend's fields (bound to the node's nested `config={}` dict) so credentials, the Pushover token/user, and the webhook URL are all set through the UI. Widget writes are routed to the nested config via a `notify$<node-id>` target so a list field (email `to`) or text field edits the backend config rather than the notify node's own kwargs; serialization already round-tripped nested dicts, so the change is purely additive. The webhook `headers` map (a `dict` field) has no inline widget yet and shows a note pointing at the text editor. Covered by a Go API test (email exposes `smtp_host`/`smtp_port`/`sender`/`to`/`username`/`password`/`html`), JS unit tests for the nested-config routing and section rendering, and a Playwright E2E that selects an `via=email` notify node, confirms the username/password fields appear, and asserts a typed username serializes into `config={"username": "…"}`.

**Why 1.14.0**: a user-facing feature — the visual editor can now configure notifier backends it previously couldn't, closing a real gap toward "everything is doable through the UI". Additive across the stack (new `notify.Descriptor.Schema`, new `/api/notifiers` endpoint, new editor rendering); existing configs run byte-identically and the text editor is unaffected. A minor bump per SemVer.

## [1.13.2] - 2026-07-24

### Changed

- **Release archive contents tidied** ([#322](https://github.com/brunoga/pipeliner/pull/322)). The archives no longer ship a standalone `docs/user-guide.html`: the guide is embedded in the binary and served complete — with all its screenshots — at `/guide` by the web UI, whereas the standalone copy duplicated that content and rendered with broken image references (the `docs/images/` directory was never bundled). In its place the archives now include `CHANGELOG.md`, so the extracted bundle carries offline version history alongside the `README.md` and sample configs added in 1.13.1. Each archive is now `pipeliner` + `README.md` + `CHANGELOG.md` + `configs/` (34 samples + `configs/README.md`); the README's User Guide note points at the embedded `/guide`.

**Why 1.13.2**: a release-packaging patch on top of 1.13.1 — no code changes, the compiled binary and every config behave identically. Only the set of files travelling inside the release archives changed. A patch bump per SemVer.

## [1.13.1] - 2026-07-24

### Added

- **Release archives ship the sample configs and READMEs** ([#320](https://github.com/brunoga/pipeliner/pull/320)). The binary archives now include all 34 annotated sample pipelines under `configs/`, plus the top-level `README.md` and `configs/README.md`, alongside the existing `docs/user-guide.html`. A small `releasedocs` tool run from a GoReleaser `before` hook rewrites the READMEs' repo-relative links that would escape the archive — everything under `plugins/` — into absolute GitHub URLs pinned to the release tag, so the shipped docs have no broken links while in-archive links (sibling sample configs, the cross-README reference) stay relative and resolve offline. The `pipeliner.db`/`.lock` files in the configs directory are gitignored and never leak into an archive.

- **README points at the in-app User Guide** ([#320](https://github.com/brunoga/pipeliner/pull/320)). The web-UI section now notes the built-in User Guide — the same comprehensive `docs/user-guide.html` reference, reachable from the header link in-app or at `/guide` — and the per-entry run inspector added in 1.13.0.

### Changed

- **Documentation gaps from the 1.13.0 feature wave closed** ([#319](https://github.com/brunoga/pipeliner/pull/319)). The plugin index READMEs (`plugins/source`, `plugins/sink`, and the processor sub-indexes) gained rows for the twelve plugins added in 1.13.0; `PLUGIN_DEVELOPMENT_GUIDE.md` now documents the two contracts new plugin authors need — download sinks writing grab records so failed-grab recovery can cover them, and the shared push-ingest queues; and `SECURITY.md` covers the `POST /api/ingest/{queue}` endpoint and its bearer-token semantics.

**Why 1.13.1**: a documentation-and-packaging patch on top of 1.13.0. No code changes and no behaviour change — existing configs run byte-identically and the compiled binary is unchanged. The only user-visible differences are what the release archives contain (the sample configs and linkable READMEs now travel with the binary) and more complete repository documentation. A patch bump per SemVer, comparable in scope to 1.12.1.

## [1.13.0] - 2026-07-24

### Added

- **List management: remote-list mutation sinks** ([#304](https://github.com/brunoga/pipeliner/pull/304), [#308](https://github.com/brunoga/pipeliner/pull/308)). Pipelines can now *write* lists, not just read them. `tvdb_favorites_add` adds series to TheTVDB favorites (v4 has no removal endpoint — verified against the official swagger — so `action="remove"` works through the legacy v3 API when `legacy_user_key`/`legacy_user_name` are configured, with a lazy v3 login that can never break v4 calls). `trakt_list_update` adds/removes items on Trakt lists and the watchlist in one batched request per run. `series_status` (Continuing/Ended/Cancelled/Upcoming) is now surfaced by the `tvdb_favorites` source, so "stop following ended shows" is an ordinary condition + list pipeline (`configs/prune-ended-favorites.star`).

- **Series lifecycle** ([#306](https://github.com/brunoga/pipeliner/pull/306)). `series_tracker` emits one entry per tracked show; `series_lifecycle` classifies each as complete (ended, every aired episode downloaded), dormant (ended with gaps), or active — fail-safe to active on any lookup failure. `series_tracker_update` deactivates/reactivates shows via a parallel inactive bucket (no migration), and the `series` filter rejects inactive shows immediately. `configs/series-lifecycle.star` wires complete → deactivate → notify and dormant → backfill-candidate notify.

- **Download-loop closure** ([#307](https://github.com/brunoga/pipeliner/pull/307), [#309](https://github.com/brunoga/pipeliner/pull/309)). New shared `internal/torrentclient` (Transmission, qBittorrent, and — #309 — Deluge) powers `torrent_session` (one entry per live torrent with normalized state, ratio, seed time, progress) and `torrent_control` (remove / remove_with_data / pause / reannounce, batched, loud dry-run previews). Failed-grab recovery: `torrent_failed` classifies dead grabs (errored, or stalled past `stall_timeout`), `mark_failed` resolves the original release URL through grab records the download sinks now write at add time, blocklists it in the shared `seen_failed` bucket (`seen retry_failed=True` rejects it forever), and un-tracks the episode/movie so the next run grabs an alternative release. `configs/torrent-janitor.star` covers both janitor flows.

- **Backfill via gap detection** ([#310](https://github.com/brunoga/pipeliner/pull/310)). `series_gaps` (a `ReplacesUpstream` processor like `discover`) diffs each show's aired TVDB episode list against the series tracker and emits searchable entries for missing episodes — season-pack queries above `pack_threshold`, per-episode below — with a persisted wrap-around cursor so `max_per_run` drains big backlogs across runs deterministically. Extracted the shared TVDB resolver (`internal/tvdb/resolver.go`) from `series_lifecycle` with cache shapes unchanged. `configs/series-backfill.star` chains tracker → lifecycle → dormant → gaps → discover → transmission.

- **Library awareness** ([#311](https://github.com/brunoga/pipeliner/pull/311), [#312](https://github.com/brunoga/pipeliner/pull/312)). The `library` filter rejects releases already on disk at equal-or-better quality and passes strictly-better ones as upgrades — disk truth, not tracker truth, so content acquired outside pipeliner counts. Backends: filesystem (parses filenames with the existing release-name parsers, TTL-cached index) plus Plex and Jellyfin via the new `internal/mediaserver` clients (resolution-only comparison; an unreachable server keeps the previous index instead of counting as an empty library). `library_refresh` chains after a download sink and triggers one Plex/Jellyfin rescan per run, only when something actually landed.

- **Notification upgrades** ([#313](https://github.com/brunoga/pipeliner/pull/313), [#317](https://github.com/brunoga/pipeliner/pull/317)). `notify` gains cross-run digest mode (`digest="24h"`): accepted entries buffer in `pipeliner.db` and one combined message goes out per window, with retry-safe semantics (a failed send keeps the buffer; the first run only starts the window). `tvdb_calendar` (tracker-driven) and `trakt_calendar` (Trakt my-shows calendar) emit upcoming episodes for "tonight's episodes" pipelines. `run_report` turns the run inspector's traces into a weekly "what happened and why" feed — per-run counts plus top rejection reasons (`configs/nightly-digest.star`, `configs/weekly-report.star`).

- **Push ingest** ([#314](https://github.com/brunoga/pipeliner/pull/314)). `POST /api/ingest/{queue}` (enabled by `PIPELINER_INGEST_TOKEN`, bearer auth, 1 MiB cap, per-item accounting) queues pushed JSON items into bounded in-memory queues; the `webhook` source drains them, and `?pipeline=` triggers the pipeline immediately — announce-to-grab latency in seconds for autobrr/IRC bridges (`configs/push-ingest.star`).

- **Run inspector** ([#315](https://github.com/brunoga/pipeliner/pull/315)). The executor records, per entry, which node changed its state and why (500 entries/run cap with explicit truncation counts; dry-runs always trace). Traces persist for the last 20 runs per pipeline; `GET /api/traces/{task}[/{run}]` serves them, and dashboard history rows gain an *inspect* drill-down showing each entry's final state and per-node journey.

- **Pipeline triggers** ([#316](https://github.com/brunoga/pipeliner/pull/316)). `pipeline("b", after="a")` runs *b* after every successful non-dry run of *a*; `after="a:accepted"` only when *a* accepted something. Unknown references, self-references, and cycles are rejected by `pipeliner check`; the dashboard shows *after parent* for trigger-only pipelines; the visual editor round-trips the kwarg.

### Changed

- **Web UI deep-pass remediation** ([#297](https://github.com/brunoga/pipeliner/pull/297)–[#302](https://github.com/brunoga/pipeliner/pull/302)). Database tab deletions actually delete (grouped series API now returns stored keys; whole-show deletion moved server-side past pagination), with unified confirmations and keyboard-operable rows (#297). Theming/contrast pass: light-mode `--ve-*` palette, AA-passing muted text, tokenized hovers, reduced-motion support, distinct edge dash patterns, tab ARIA, vendored fonts — the app is now CDN-free (#298). Visual editor: live edge field tooltips, shortcuts scoped to the editor, undo no longer leaks across the function editor, text edits survive failed parses, opening the config tab no longer rewrites hand-authored configs, viewport survives Validate, trackpad panning (wheel pans, Ctrl+wheel zooms), left-to-right route auto-layout + Tidy layout button, labeled route ports, OR-group requires display, connection-rejection reasons (#299, #301). Dashboard: expandable run history with error indicators, honest trigger feedback, real daemon uptime, client-side log Clear, visibility-gated polling, config-load save guard, beforeunload prompt (#300). Responsive toolbars, modal dialog semantics, refreshed user-guide screenshots (#302).

### Fixed

- **Playwright driver downloads** ([#296](https://github.com/brunoga/pipeliner/pull/296)). The Playwright `/builds/driver` CDN was retired, breaking the E2E CI job. Migrated to `github.com/mxschmitt/playwright-go` v0.6100.0, which assembles the driver from npm + nodejs.org.

- **`configs/route-port-contracts.star` validates without env vars** ([#305](https://github.com/brunoga/pipeliner/pull/305)). The only sample config calling `env()` without a `default=`.

**Why 1.13.0**: the largest feature wave since the DAG rewrite, but structurally additive end to end — nine roadmap milestones (docs/ROADMAP.md, #303) delivered as new plugins, new engine surfaces (trace capture, ingest queues, trigger dependencies), and new sink capabilities, none of which change behaviour for existing pipelines that don't opt in. The UI remediation changes presentation and fixes broken interactions but no config or plugin contracts. The one dependency swap (playwright-go module path) is test-infrastructure only. Existing 1.12.x configs run byte-identically; every new capability is reachable only through new config keys, new plugins, or new UI affordances.

## [1.12.2] - 2026-06-17

### Added

- **Optional-dimension `?` suffix in quality specs** ([#288](https://github.com/brunoga/pipeliner/pull/288)). `Spec.Matches` treats an Unknown value for any dimension as worse than every known value in that dimension, so a token like `webrip+` rejects entries whose release title carries no source tag at all — even though "unknown" there just means the scene group omitted the marker, not that the source is actually below WEBRip. Adding a trailing `?` to a spec token (e.g. `webrip+?`, `1080p?`, `720p-1080p?`) marks the dimension as optional: an Unknown value on the entry bypasses the min/max check for that dimension, while a detected-but-out-of-range value is still rejected. The flag is independent per dimension, so `720p+ webrip+?` still enforces the resolution floor on every entry while only enforcing the source floor on entries whose source was actually detected. Six new `Opt*` fields on `Spec` mirror the six dimensions; `applySpecToken` strips a trailing `?` before parsing the base token and propagates the flag through `applyMinOnly`, `applySingle`, and `applyRange`. Tests cover the new flag on every token shape, both Unknown-passes and detected-still-rejects cases, the per-dimension independence, and the error paths (bare `?`, unknown value with `?`).

### Fixed

- **Quality parser recognises bare `WEB` as WEB-DL** ([#288](https://github.com/brunoga/pipeliner/pull/288)). Scene releases often tag the distribution medium with a standalone `WEB` token (e.g. `Show.S01E01.720p.WEB.x265-GROUP`) rather than the longer `WEB-DL` or `WEBRip` forms. The parser's `reSource` regex only matched the longer forms, so bare-`WEB` titles ended up with `Source=Unknown` and were rejected by specs like `webrip+` — even though `WEB` is unambiguously a WEB-DL rip. Bare `web` is now an alternative in `reSource` (listed after `web[\-\s]?dl` and `webrip` so the longer alternatives still win on titles that include the suffix), and `parseSource` also accepts bare `web` so the same token works as a spec value — which was already documented in the plugin README but silently broken. Tests cover the new bare-`WEB` parse, the `cobweb` non-match guard (word-boundary anchored), and the spec-side acceptance.

**Why 1.12.2**: a focused follow-up to 1.12.1 — a single PR with one parser bug fix and one additive grammar extension to quality specs. No new framework primitives, no behaviour change for pipelines that don't use the new `?` suffix or rely on bare `WEB` parsing. No config or plugin contract breaks. Comparable in scope to 1.9.1 (small fixes + a contained additive change) — substantially smaller than the 1.12.0 / 1.11.0 / 1.10.0 minor bumps.

## [1.12.1] - 2026-06-14

### Added

- **`run_id` attribute on every pipeline-run log line** ([#283](https://github.com/brunoga/pipeliner/pull/283)). Each `Executor.Run()` now mints a short 8-hex-char run id with `crypto/rand` and derives a per-run slog logger that carries it as a `run_id` attribute. The logger is threaded into `runNode` so the `TaskContext.Logger` plugins receive inherits the attribute too. Every line a single run emits — `pipeline started`, per-node `node started` / `node done`, plugin-internal logs, commit phase, `pipeline done` — can now be isolated with `grep run_id=<id>` from a noisy multi-task log stream. 8 hex chars (32 bits) is unambiguous across any realistic log window without bloating every line; on the (effectively impossible) `crypto/rand.Read` failure the executor falls back to a timestamp-derived token so a discriminator is still present. `TestExecutor_RunIDInLogs` builds an executor with a `slog.TextHandler` writing to a buffer, runs it twice, and asserts every line carries `run_id=<8 hex>`, the value is stable within a run, plugin code via `TaskContext.Logger` inherits it, and two runs produce different ids.

- **Database tab labels opaque cache keys with a derived title hint** ([#286](https://github.com/brunoga/pipeliner/pull/286)). Several cache buckets key on bare numeric IDs — `cache_metainfo_tmdb_detail`, `cache_metainfo_tvdb_ext`, `cache_metainfo_tvdb_eps`, `cache_bluray_detail` — and showed up as rows like `26954` with no clue what movie or series they belonged to. The cached value in those buckets already carries a title or name (`MovieDetail.Title`, `SeriesExtended.Name`, `Release.Title`), so the friendly label is already on disk. A new `cacheKeyTitle` helper in `database.js` extracts it from the inner value and renders it as a muted subtitle under the opaque key: `26954` becomes `26954 / Avatar (2009)`, `81189` becomes `81189 / Breaking Bad (2008)`, `detail:603` becomes `detail:603 / The Matrix (1999)`. The helper covers TMDb's lowercase `{title, release_date}`, TVDB's `{name, year, firstAired}`, and Blu-ray's PascalCase untagged-struct shape `{Title, Year}`, with year fallback derived from `release_date` / `firstAired` when no explicit year field is set. Buckets whose value has no recognisable title field fall back to bare-key rendering — same as before. The companion `cacheValuePreview` change collapses single-array wrappers (`{name, episodes:[…]}`) to `[N episodes]` so the value column complements the label rather than repeating the name. Vitest covers the TMDb/TVDB/Blu-ray JSON shapes, the year-from-`release_date`/`firstAired` fallback, non-string title rejection, the empty-fallback path, and the wrapper-collapse value preview (singular/plural/multi-field).

- **TVDB episode cache now stores the series name alongside the episode list** ([#286](https://github.com/brunoga/pipeliner/pull/286)). The episode bucket previously stored bare `[]itvdb.Episode` slices keyed on series ID, and `Episode` itself has no series-name field — so the database tab couldn't recover a friendly label from the value (see above). The cached value is now a `cachedEpisodes{Name, Episodes}` struct serialising as `{name, episodes}`, so the series name rides alongside the list and the UI label helper picks it up without any rendering special-case. Old on-disk entries (bare array shape) fail to unmarshal into the new struct, are treated as cache misses, and refetch transparently on first access — no migration step required.

### Changed

- **Dependency bump: `golang.org/x/crypto` 0.44.0 → 0.53.0, `golang.org/x/sys` 0.45.0 → 0.46.0** ([#285](https://github.com/brunoga/pipeliner/pull/285)). Dependabot group update. The crypto bump includes the PBKDF iteration-count cap in `pkcs12` (CPU-exhaustion guard) and several `ssh` / `ssh/knownhosts` hardening fixes (incomplete-gssapi rejection, ECDSA curve validation, multi-marker / unknown-marker line rejection, declared-key-type vs decoded-key match, ed25519 private-key length validation in `ssh/agent.Add`) plus routine maintenance. Pipeliner doesn't use any of the affected paths directly, but the bump keeps the dependency tree current.

### Fixed

- **Database tab filter input no longer loses focus mid-keystroke** ([#284](https://github.com/brunoga/pipeliner/pull/284)). Typing in the database tab's filter box used to drop characters: each keystroke debounced a fetch, the fetch overwrote `main.innerHTML` with a loading indicator, and the subsequent render rebuilt the whole toolbar (including the `<input>` element). The browser snapped focus to `<body>` and any keystrokes still in the OS buffer dropped on the floor. The fix renders the toolbar (filter input + Clear All) once per bucket and tags it `data-bucket=<name>`; on a same-bucket refresh — debounced filter typing, pagination, page-size change — `fetchDBPage` and `renderDBContent` both take a fast path that swaps only the pager and the scroll region. The filter input is never touched, so focus survives. Switching to a different bucket still triggers a full rebuild — that's when the label, filter value, and Clear-All wiring all have to refresh. `TestE2EDatabaseFilterKeepsFocusWhileTyping` (Playwright) focuses the input, types `"search"` one character at a time with a 120ms delay (so the 300ms debounce fires mid-typing), and asserts both that `document.activeElement` stayed on the input and that no characters were dropped. The CI flake on `cacheExpiryLabel` (which captured `Date.now()` once in the test and once in the function, drifting `4560min` down to `4559min` and flipping `"in 3d 4h"` to `"in 3d 3h"` on slow CI runners) is also fixed in this PR by freezing the clock with `vi.useFakeTimers()` in the test setup.

**Why 1.12.1**: a focused follow-up to 1.12.0 — no new framework primitives, no behaviour change for existing pipelines, no config or plugin contract breaks. Two genuine but contained user-facing additions (`run_id` log attribute and the database-tab key label) plus a real UX bug fix in the database-tab filter. The only on-disk shape change is the TVDB episode cache wrapper, which silently refetches old entries on read — a one-time transparent cache miss with no user action required.

## [1.12.0] - 2026-06-12

### Added

- **Database tab manages plugin caches** ([#278](https://github.com/brunoga/pipeliner/pull/278)). The database tab previously surfaced only the download trackers — series, movies, the seen filter, and per-task `seen:` buckets. Every cache (`cache_metainfo_tvdb`, `cache_bluray_index`, the three Trakt and TMDb caches, and so on) lived in `pipeliner.db` but was invisible to the UI, so a poisoned or stale cached row had to be cleared by running `sqlite3` directly against the file. The Go side already exposed every bucket through `/api/db/buckets` with `category="cache"` plus DELETE endpoints for whole-bucket clear and per-row delete; this change wires the UI through. The sidebar gains a "Caches" section below "Trackers" listing every bucket the API classified as a cache, sorted by display name. A new `renderCacheTable()` handles cache buckets generically: each row shows the key, a shape-aware one-line value preview (`[3 items]` for arrays, `{a, b, c, …}` for objects, scalars truncated at 117 chars), and a relative expiry label drawn from the `storedEntry` envelope written by `internal/cache` (`in 4d 12h` / `expired 2h ago`). The per-row delete button and the toolbar "Clear all" already worked — no API changes needed. The user-guide gains a Caches subsection explaining when to clear single rows vs whole buckets and how to read the expiry label. Vitest `cache-helpers.test.js` exercises `cacheValuePreview` and `cacheExpiryLabel`; a new Playwright `TestE2EDatabaseTabRendersCacheSection` seeds two cache buckets via raw SQL, opens the db tab, confirms both buckets list with their counts, the renderer surfaces the right key/preview/expires fields, and clicking delete drops the row and shows the empty state.

- **Plugin-declared cache buckets surface pre-emptively** ([#280](https://github.com/brunoga/pipeliner/pull/280)). The database tab built its sidebar from `SELECT bucket, COUNT(*) FROM store GROUP BY bucket`, so a cache only existed in the UI after its plugin's first `Put`. On a fresh install the user saw no bluray rows even though `metainfo_bluray` would populate them on first run — and there was no UI path to clear a poisoned cache pre-emptively. The display labels lived in a hardcoded map in `internal/web/database.go` that had already drifted: it referenced `cache_series_from` / `cache_movies_from` (renamed to `_list` long ago) and was missing `cache_metainfo_tmdb_detail`, the three bluray buckets, and every future plugin's caches. The fix moves ownership of cache metadata to the plugin `Descriptor` via a new `Caches []CacheInfo{Name, Display}` field. `apiDBBuckets` walks `plugin.All()` to build a name→display lookup, then unions it with the SQL counts — actual buckets keep their real counts and use the registered display; registered-but-unwritten buckets surface at `count=0` with the declared label so the user can clear them before they're populated. Trackers (series / movies / premiere) keep a small local map of their own since they're not plugin-owned. Adding a new plugin auto-registers its caches in the UI without touching the web layer. Wired up for every cache-owning plugin today (`metainfo_tmdb`, `metainfo_tvdb`, `metainfo_trakt`, `metainfo_bluray`, `bluray_releases`, `filter/series`, `filter/movies`), with shared `cache_bluray_*` buckets declared by both `metainfo_bluray` and `bluray_releases` and deduplicated by the merge. `PLUGIN_DEVELOPMENT_GUIDE.md` adds a "Declaring caches in the Descriptor" subsection with the convention for shared buckets.

- **Per-plugin DEBUG logging toggle in the Settings tab** ([#279](https://github.com/brunoga/pipeliner/pull/279)). The CLI supports per-plugin debug filtering via `--log-level=debug --log-plugin=name`, but the combination is start-time-only — tracing one plugin against a running daemon required a restart, and so did the cleanup. The runtime equivalent now ships in the Settings tab. A new `clog.PerPluginLevel` slog.Handler wraps the existing handler chain unconditionally: with an empty override set it is a pass-through (no overhead), and `SetDebugPlugins` atomically swaps in a name set that lets matching plugins emit DEBUG records even when the inner threshold drops them. The atomic pointer is shared by reference across `WithAttrs` / `WithGroup` derivatives, so a single Set call is observed instantly by every child logger spawned via `slog.With` — including the per-task `tc.Logger` the executor hands to plugins. `cmdDaemon` exposes the handler to the web server via a new `PluginLogControl` interface and `Server.SetPluginLogControl`; two endpoints (`GET /api/log-debug-plugins` returns the current set, `PUT /api/log-debug-plugins` replaces it) read and write the override. Both 501 when not wired (CLI run mode, unit tests). The Settings tab gains a "Plugin Debug Logging" panel that loads the full plugin list (`/api/plugins`) and the current override set on tab open, renders a grouped (source / processor / sink), sorted, searchable checkbox list, and PUTs the new set on every toggle. Errors revert the local state and flash a red status; success flashes "enabled debug for X". Active rows highlight in the accent colour. The user-guide gains a "Plugin Debug Logging" subsection under the Settings tab description. Seven clog unit tests cover the handler's enable/handle decisions across empty / registered / unrelated plugins, `WithAttrs` inheritance, and the critical shared-pointer correctness (a child logger derived BEFORE `SetDebugPlugins` must observe the swap); five web API unit tests cover GET / PUT / clear / bad-JSON / not-wired; five vitest tests cover the UI loader, the toggle round-trip including the error-revert path, and the filter (name / role / description matching); a Playwright `TestE2EPluginDebugSettings` walks the full settings → toggle → server-state → active-class loop and back to disabled.

- **`Descriptor.ReplacesUpstream` opt-in for entry-emitting processors** ([#281](https://github.com/brunoga/pipeliner/pull/281)). Surfaced as a side feature of the counter fix below: any processor whose output is conceptually unrelated to its input — `discover` is the canonical case, dispatching search backends and returning brand-new entries with their own URLs — now declares `Descriptor.ReplacesUpstream: true`. The executor records the input entries of any such node into a `discarded` pointer set; the result-counter aggregator excludes those pointers so the upstream entries the plugin merely consumed for context don't dominate the totals as Undecided. `discover` is the only plugin that qualifies today; any future processor whose `Process` returns entries that did not exist on its input slice should set it too. The flag is documented in `PLUGIN_DEVELOPMENT_GUIDE.md` (next to `AcceptsMarkers` / `InputStates`) and in `plugins/processor/discover/README.md`.

### Changed

- **`node started` log reports post-filter `in` plus a `bypassed` count** ([#276](https://github.com/brunoga/pipeliner/pull/276)). The log line emitted `in=len(upstream)` before the executor's pre-filters ran. With the recent `SplitByStates`, `SplitConsumed` (sinks), and `SplitMarker` (plugins without `AcceptsMarkers`) the drift became visible: a default processor receiving 10 upstream entries — 7 accepted, 2 rejected, 1 marker — would log `in=10` even though `Process` only saw 7. The log line moves into each role branch and the field changes meaning: `in` is now the count the plugin actually handled (`len(matching)`), and a new `bypassed=<excluded>` field reports the entries that flowed through the node unchanged. Source nodes have no upstream so they drop both fields and log only `role`. With this change `in` and `out` are symmetric — both count entries the plugin handled, not entries that merely arrived. A new executor test asserts the three log shapes (source has no in/bypassed; processor with a marker upstream reports `in=0, bypassed=1`; opted-in sink reports `in=1, bypassed=0` for the same marker).

### Fixed

- **Pipeline result counters reflect entries the pipeline actually handled** ([#281](https://github.com/brunoga/pipeliner/pull/281)). The pipeline-done counter walked `sourceEntries` only — the slice the source plugin returned from `Generate`. With a `discover`-style processor in the graph this was systematically wrong: `discover` ignores its upstream entries' state, dispatches search backends, and returns brand-new entries with their own URLs. None of the new entries are in `sourceEntries`, so the counter never saw their state. A real run that accepted 4 entries at the notify sink reported `total=924 accepted=0 undecided=924` — the 924 source titles still sitting in Undecided. The fix walks every entry that flowed across any DAG edge plus the source slice itself, aggregates by URL (with the entry pointer as fallback for URL-less entries), excludes pointers consumed by a `ReplacesUpstream` plugin, and picks the strongest state per group (`Accepted > Rejected > Failed > Undecided`) so a single Accepted clone propagates into the count for the shared URL. As a side benefit the same per-URL aggregation fixes a long-standing fan-out clone bug: a clone that became Accepted on a non-branch-0 path used to be invisible to the counter because the source-entry pointer (the one branch-0 carried) never had its state changed. The same `movies-3d-discover` run now reports `total=N accepted=4 undecided=N-4` where N is the count of search-backend entries `discover` emitted, not the 924 titles it merely consumed. `Result.Entries` becomes one representative entry per dedup group in the aggregator's walk order; nothing in the codebase reads `Entries` past the executor (audited before changing). Pure unit tests cover the aggregator across pass-through, fan-out URL dedup, state-rank ordering, `ReplacesUpstream` discard, and the empty-URL pointer fallback; integration tests walk the exact discover-shaped pipeline and confirm `total=4 accepted=2 undecided=2` (was `total=3 accepted=0` before).

- **Blu-ray.com soft blocks no longer poison the negative cache** ([#277](https://github.com/brunoga/pipeliner/pull/277)). `internal/bluray.ParseSearch` silently returned `(empty, nil)` for any body that didn't match the result-row regex, including 200 responses that were soft blocks (Cloudflare interstitials, anti-bot challenges) or page-shape changes the parser hadn't adapted to. Both `metainfo_bluray` and `bluray_releases` treated that as "no results" and wrote the title to the 168-hour negative cache, so a single bad scrape window poisoned every subsequent run of every entry that looked up the same title for a week. `bluray_3d_release` stayed unset on the next batch of entries even when the catalog had them, and the user had no way to tell whether they were looking at a real miss or a stale negative. The fix adds a stable-marker check (`<title>Blu-ray.com - Search`, present on every real result page including legitimate zero-hit ones) to `ParseSearch`. Bodies that lack the marker return a `body does not look like a search results page` error instead of silently caching the title as a miss. Both plugins already wrap `SearchTitle` errors with `tc.Logger.Warn`, so the guard surfaces through the existing log path without any plugin-side changes. Per-entry Debug logging in `metainfo_bluray` covers the resolve path (by-id fast path, index cache hit, negative-cache hit, live search outcome + duration), the detail fetch (cache vs network + duration), and the 3D classification verdict (format, codec, sibling count, sibling 3D count, `is_3d_edition`, `is_3d_release`); combined, those logs tell the user at a glance *why* `bluray_3d_release` stayed unset for any specific entry. Parser-level tests cover the new error path (empty body, plain HTML, Cloudflare-style title, wrong title); the legitimate empty-results case (valid title marker, no hoverlinks) still passes through; both plugins gain a soft-block test confirming the negative cache is not poisoned by a 200 with the wrong page shape.

**Why 1.12.0**: a coherent set of operability features — the database tab now shows and manages caches, plugins declare their own caches so new ones surface without web-layer edits, the Settings tab toggles per-plugin DEBUG at runtime, and the pipeline-done counters finally reflect what the pipeline actually did — plus the Blu-ray soft-block fix and a counter bug that was masking real run outcomes. Two new framework primitives (`Descriptor.Caches`, `Descriptor.ReplacesUpstream`) that future plugins can build on without becoming load-bearing for existing ones. The log-line shape change in #276 is the only behaviour change for downstream log scrapers; the format is similar enough that grep-based filters still work and the new `bypassed` field is purely additive. No config or plugin contract breaks; existing pipelines are byte-identical to 1.11.0 behaviour.

## [1.11.0] - 2026-06-10

### Added

- **State-aware expressions: `state` and `reject_reason` identifiers in `condition` and `route`** ([#272](https://github.com/brunoga/pipeliner/pull/272)). Pipelines couldn't react to a prior processor or sink's verdict, only to entry fields — there was no way to write "route entries this sink failed to a notify branch" because every per-entry plugin's input was pre-filtered to `Accepted | Undecided` by the executor's `Descriptor.InputStates`, so Failed entries never reached a downstream `condition` or `route` in the first place. The fix has two parts. The expression evaluator treats `state` (and `State`, the template-style capitalised alias) and `reject_reason` (and `RejectReason`) as reserved identifiers populated by `interp.EntryDataWithState` rather than by `e.Fields`; both `condition` and `route` switch from `interp.EntryData` to `EntryDataWithState`, so `state == "failed"` and `reject_reason contains "quota"` resolve at evaluation time without any new grammar. The `internal/expr` package gains `Expr.ReferencesState()` and excludes the reserved names from `FieldRefs` / `NarrowedCertain` / the absence-presence narrowing analyses, so the validator stops emitting unknown-field warnings for them and the field-narrowing logic doesn't try to promote `state` to certain on the passing branch of a comparison. The second part is per-instance widening: a new opt-in `plugin.DynamicInputStates` interface (`EffectiveInputStates() entry.StateSet`) lets a plugin instance override its `Descriptor.InputStates` based on its config, and the executor's `runNode` checks for it before falling back to the static declaration. `condition` and `route` implement that interface and widen to `entry.StatesAll` the moment any rule expression references `state` — so configs that opt into the new identifier see all four states, while configs that don't are byte-identical to 1.10.0 behaviour. State-transition guards in both plugins skip `e.Accept()` / `e.Reject()` on `Failed` (and on `Rejected` for route) entries — without these, an `accept: "state == 'failed'"` rule matching a Failed entry would naively un-Fail it and corrupt the run summary; the port assignment / accept reason are now treated as metadata, not a re-acceptance. Route's "no port matched → reject" still applies to entries in the default states (legacy behaviour), but unmatched terminal-state entries pass through unchanged so we don't overwrite their failure reason. `condition` and `route` READMEs document the new identifiers and the auto-widen contract; the user-guide's Expression Language section gains a "Reserved identifiers" entry with an example for each; the plugin development guide gains a "Dynamic per-instance overrides" subsection under "Declaring InputStates" and a "Reserved identifiers" entry under "Expression language" so authors of future expression-using plugins know what's reserved.

- **`report_empty` processor: emit a marker entry when upstream is empty** ([#273](https://github.com/brunoga/pipeliner/pull/273)). Per-entry plugins (`condition`, `route`, every sink) only run their body when they have at least one entry to act on, so there's no way for a downstream sink to react to an empty batch on its own — a Jackett search that timed out and returned zero entries used to produce a quiet run with no signal that anything was wrong. `report_empty` bridges that gap: when its upstream is empty it emits a single synthetic marker entry (Title from the configured `message=` config, default `"(no entries)"`, URL `pipeliner://empty/<task>`, born Accepted with the `empty_marker=true` field set); when its upstream has one or more entries it emits nothing. The canonical pattern is a fan-out branch from the source — the main path reads from the source directly, the alert path goes through `report_empty` into a notify sink — so opting into the feature is just node placement and opting out is omitting the node. The sample config in `configs/notify-on-empty.star` shows the end-to-end wiring against an RSS source and an email notifier; it validates cleanly under `pipeliner check`. `entry/info.go` and `entry/fieldmeta.go` register `empty_marker` as a known field so the visual editor's field picker and downstream `condition`/`route` expression autocomplete know about it. `docs/user-guide.html` gets a `report_empty` section in the sidebar between `route` and `torrentalive` with a worked example of the fan-out pattern.

- **`Entry.marker` flag and `Descriptor.AcceptsMarkers` opt-in** ([#274](https://github.com/brunoga/pipeliner/pull/274)). With `report_empty` producing entries that *look* like real data — they have a Title, a URL, a State — a misrouted pipeline could leak the marker into a path that would treat it as a normal entry. The concrete worry: `report_empty → metainfo_tmdb → notify` would try to look up `"(no entries)"` on TMDb's API and waste quota on a placeholder; `report_empty → transmission` would try to queue a synthetic URL for download; `report_empty → seen` would poison `seen`'s persistent state with the marker URL across runs. Marker safety is now structurally enforced. `entry.Entry` gains a `marker bool` (orthogonal to `State` and to the existing `consumed` flag), `IsMarker()` / `SetMarker()` methods, and an `entry.SplitMarker(entries)` helper modelled on the existing `SplitConsumed`. `Entry.Clone()` preserves the flag so fan-out branches keep it. `plugin.Descriptor` gains `AcceptsMarkers bool` (default `false`); the executor's `runNode`, in both the processor and sink paths, applies `SplitMarker` right after `SplitByStates` when `!pi.Desc.AcceptsMarkers` and merges stripped markers back into the produced slice exactly like state-excluded entries. So a marker that hits a non-opt-in plugin transparently bypasses it and keeps flowing downstream — a misrouted `report_empty → metainfo_tmdb → notify` pipeline silently routes around the enrichment processor and still lands the marker at notify, no defensive `if e.IsMarker() { continue }` needed in user configs or in tmdb's code. `report_empty` itself now calls `e.SetMarker()` on its output and declares `AcceptsMarkers=true` so chaining two of them sees the upstream marker as "non-empty" instead of double-firing. The legitimate consumers opt in: `notify` and `print` (pure renderers that should display whatever they receive), `condition` and `route` (decision plugins where users may write `accept: "empty_marker == true"`), and the internal `route_selector` (must pass markers stamped by route to the matching downstream port). Everything else (`metainfo_*`, `transmission`, `qbittorrent`, `deluge`, `exec`, `download`, `decompress`, `list_add`, `seen`, `dedup`, every other filter) stays at the default and is automatically protected. `PLUGIN_DEVELOPMENT_GUIDE.md` documents the contract in two new places: an `AcceptsMarkers` row in the Descriptor fields table, and a "Marker entries" subsection explaining when (rarely) a plugin author should opt in.

**Why 1.11.0**: a coherent new capability — pipelines can now make decisions based on entry state and react to empty batches — built across three additive PRs that compose cleanly with the existing graph model. No config or plugin contract changes; existing pipelines are byte-identical to 1.10.0 behaviour. Comparable in scope to v1.9.0 (per-state DAG analysis) and v1.10.0 (file-backed log viewer): substantial new user-perceivable feature plus a small internal mechanism (`DynamicInputStates`, `AcceptsMarkers`, marker flag) that future plugins can build on.

## [1.10.0] - 2026-06-09

### Added

- **File-backed log viewer with predictable filtering** ([#267](https://github.com/brunoga/pipeliner/pull/267)). The dashboard's Live Log used to feel unpredictable in three concrete ways: a client-side `MAX_LINES = 500` cap silently evicted DOM nodes (lines that scrolled past were gone unless you reloaded), the filter only toggled `display:none` on whatever happened to be in memory (so the same query returned different matches depending on how far you'd scrolled), and SSE warm-up + a separate `/api/logs/history` endpoint paginated independently with overlap-trim bookkeeping on top of "lines-from-EOF" cursors that shifted under each new append. The motivating user complaint was the second one — searching for `"transmission"` after a fresh page-load found the running task's matches, but searching for the same string after scrolling up half a screen found three more entirely different ones, because what the filter "could see" depended on scroll position. The fix is a structural rewrite. A new `internal/web/logfiles.go` package walks the rotating set (`pipeliner.log` + `.1..MaxArchives`) with byte-stable `LinePos{FileIdx, ByteEnd}` cursors and case-insensitive whitespace-AND substring filtering via `Tail`/`Before`/`After` methods, all of which keep scanning past non-matches so sparse filters still fill a page in one call. Three new endpoints expose this — `/api/logs/tail` returns the newest matching N (with `older_cursor` and `exhausted`), `/before` pages strictly older than a cursor, `/after` strictly newer (with `at_tail` when caught up). `/api/logs/history` is removed. The SSE channel at `/api/logs` switches its wire format to JSON `{pos, text}` payloads, accepts `?q=` for server-side filtering, and surfaces an `event: rotate` frame when the rotating writer rolls over mid-session. The rotating writer (`internal/logfile/rotating.go`) gains `OnLine(text, byteEnd)` and `OnRotate()` callbacks fired under its own lock after every successful append/rotation; the `Broadcaster` (`internal/web/logstream.go`) is no longer an `io.Writer` but a `Publish(text, byteEnd)` pub-sub fed directly by the file writer's hooks, so every SSE event carries the stable on-disk cursor of its line. The colored slog leg that previously fed the broadcaster is gone — live and historical lines both arrive plain from the file and the client's existing `plainLogToHtml` colourises them identically, so live-tail and scrolled-back lines now look the same instead of one being ANSI-coloured and the other not. Per-run buffer wipe (`bcast.Reset()` on idle→running) is removed because history shouldn't be wiped between runs — that's the whole point of file-backed history. The client (`internal/web/ui/dashboard.js`) is a single sliding-window state machine over `(topCursor, bottomCursor)` with a window cap of ~2000 rendered lines: scrolling within `LOG_SCROLL_EDGE_PX` of the top fetches `/before`, scrolling within edge of the bottom (when not at live tail) fetches `/after`, the window evicts from whichever end the user is scrolling *away from* and re-anchors the cursor so re-scroll re-fetches correctly. Scrolling off the bottom pauses auto-scroll and surfaces a `"↓ N new"` pill (anchored bottom-right of the console via a new `.log-console-wrap` positioning container); clicking the pill or scrolling back to the bottom re-engages live-follow. The filter is debounced ~150 ms; changes tear down state, refetch `/tail?q=`, and reopen SSE with the same `q` so live matches keep streaming under the active filter. A new SSE reconnect bridge handles the case where a disconnect lasts longer than the broadcaster's 256-line ring can replay: when an incoming live line's byte position implies a gap from `lastLivePos`, the client queues it, fetches `/api/logs/after` to fill the missed window, deduplicates by position, then resumes — so the rendered viewport stays contiguous across long disconnects without losing lines from view. Test coverage is the same shape the rest of the codebase uses: `internal/web/logfiles_test.go` exercises Tail/Before/After across files and filters, cursor monotonicity, a long line straddling > 8 KiB chunk boundaries, the sparse-filter "keep scanning past non-matches" case, and empty/missing-file edge cases; `internal/web/server_test.go` covers the new endpoints' wire shape (including bad-cursor 400, limit clamp, no-log-file-configured behaviour), SSE server-side `?q=` filtering, and end-to-end `event: rotate` delivery to live subscribers; `internal/logfile/rotating_test.go` covers the new callbacks (offset monotonicity, multi-line writes, rotation firing); `internal/web/ui/tests/log-history.test.js` covers boot via `/tail`, scroll-up `/before` paging, SSE live-follow vs paused with the pill counter, `resumeLiveTail` iterating through multiple `/after` pages until `at_tail`, filter teardown reboot, `handleRotation` re-tail, window-cap eviction re-anchoring `topCursor`, and both the reconnect-bridge fire and the no-bridge-when-contiguous fast path. `docs/user-guide.html`'s Live Log description is rewritten to reflect the new behaviour (cross-run scrollback, file-wide search, pill, no in-memory eviction).

### Removed

- **`GET /api/logs/history`** ([#267](https://github.com/brunoga/pipeliner/pull/267)). Subsumed by `/api/logs/tail` + `/before` + `/after`. The endpoint was an internal contract between the daemon and the bundled SPA; both are updated in lockstep, so this isn't a user-facing breaking change. The 1.x.y `Broadcaster.Reset()` per-task-run log wipe is also gone (no longer meaningful when the live tail is backed by the file).

**Why 1.10.0**: substantial new user-perceivable feature (the dashboard log viewer now behaves like a proper log tail with searchable history across runs) plus a sizeable internal refactor (file-as-source-of-truth, new pub-sub broadcaster, cursor-based pagination, server-side filter). Comparable in scope to v1.8.0 (swap_state + InputStates) and v1.9.0 (per-state DAG analysis), both of which were minor bumps. No config or plugin contract changes; existing pipelines unchanged.

## [1.9.2] - 2026-06-08

### Changed

- **Visual editor palette: drop the leading role-color dot, widen the column 200 → 220px** ([#264](https://github.com/brunoga/pipeliner/pull/264)). The forcing function was the `bluray_releases` chip overflow (see Fixed), but the same audit pass surfaced that the small role-color dot at the start of every chip was redundant with the section header above each group ("Sources" / "Processors" / "Sinks") — the dot was decorative reinforcement of information the user just read three pixels above. Removing it reclaims ~11 px of horizontal room across every chip (5 px dot + 6 px gap) and lets the palette feel a touch denser without losing any information. Chip horizontal padding tightened from `4px 8px` → `4px 6px` for the same reason. The palette grid column widened from 200 px → 220 px to give breathing room for worst-case long names with both capability badges (`bluray_releases search list`), so this still fits without truncation after the tightening pass.
- **`bluray_releases` README and user-guide call out the firehose semantics of `.list`** ([#265](https://github.com/brunoga/pipeliner/pull/265)). `bluray_releases` is the only stock list source that isn't user-curated — `trakt_list` reads a Trakt list you maintain, a literal `["Inception", …]` is a hand-picked array, but `bluray_releases.list` is *every* release in the configured window (typically 100+ titles per month). A new user could reasonably wire it like `trakt_list` and discover the firehose by accident. The README and `docs/user-guide.html` `bluray_releases` section both gain a worked example showing the canonical use case (use the calendar as a *curation proxy* against a noisy RSS torrent feed rather than as the entry source itself) and the inverse guidance: if you find yourself stacking many downstream `condition` rules to suppress noise, the firehose model isn't right — switch to `trakt_list` or a literal title array so the list reflects intent, not a calendar. Example config validates cleanly under `pipeliner check`.

### Fixed

- **Dashboard "Run now" hover colour decouples from the card stripe** ([#263](https://github.com/brunoga/pipeliner/pull/263)). `.btn-run:hover` used `var(--card-color, var(--accent))`, with `--card-color` set inline on every task card by `dashboard.js` based on last-run health (running → accent, failed → red, rejected → amber, accepted → green, **no history → border-grey**). Because the property is always set, the `var(--accent)` fallback never fired — and pipelines with no run history (typical for manual-trigger pipelines without a schedule) hovered to muted grey instead of an action colour. The coupling was also semantically noisy on cards with history: a red card hovered red (reads destructive), an amber card hovered amber (visually conflated with the Dry button's amber). Hover now uses `--accent` directly, matching `.btn-run.running` so hover → click → running is one continuous colour; the side stripe keeps its job of encoding last-run health at a glance. `.btn-run.btn-dry:hover` is unchanged (already fixed amber). The regression test inspects the `.btn-run:hover` rule's `borderColor` source string directly because headless Chromium does not reliably trigger CSS `:hover` via synthetic mouse moves.
- **Both capability badges on long-named palette chips are now actually visible** ([#264](https://github.com/brunoga/pipeliner/pull/264)). The previous "render both badges" fix ([#239](https://github.com/brunoga/pipeliner/pull/239)) made the JS emit both `search` and `list` badges into the DOM, but `.ve-chip { overflow:hidden }` (defined further up the stylesheet) silently clipped the trailing badge once the plugin name + role dot + both badges exceeded the palette's inner width. `bluray_releases` is the only plugin currently long enough to trigger it, but the failure mode was invisible — the badge existed in the DOM with non-zero size, just off-screen — so it looked like the prior fix had failed. The fix combines the palette-tightening pass above with `flex-shrink:0` on both badge classes (so any future plugin with an even longer name truncates the *name*, not the trailing badge — the capability indicator must remain visible) and an unrelated cleanup of the disabled-state palette render path that previously emitted chips with no badges at all (capability information is informational and should always show, whether or not the palette is interactable). The new `TestE2EBlurayPaletteChipShowsBothBadges` Playwright test compares badge bounding rects against the chip bounding rect — `IsVisible()` returns true even for overflow-clipped elements, which is exactly how the previous fix slipped past CI.

## [1.9.1] - 2026-06-08

### Changed

- **Password hashing moves from SHA-256 to bcrypt, with a failed-login throttle** ([#261](https://github.com/brunoga/pipeliner/pull/261)). The web UI stored credentials as raw SHA-256 hashes in memory. The hash never touches disk and the plaintext is already in argv (via `--web-password`), so the practical attack surface is narrow, but SHA-256 leaves brute-force unrate-limited if the hash ever leaks, and there was no per-attempt cost to slow remote guessing. `newCredentials` now uses `bcrypt.GenerateFromPassword` at default cost (~250 ms per comparison on modern hardware); `matches` always runs `bcrypt.CompareHashAndPassword` even when the username doesn't match, so login timing doesn't leak username existence. `handleLoginPost` adds a 300 ms `failedLoginDelay` sleep on every failure path as belt-and-suspenders in case a future code path short-circuits before bcrypt. A package-private `bcryptCost` variable defaults to `bcrypt.DefaultCost` in production but is dropped to `bcrypt.MinCost` by a test-only `init()` so the Playwright suite (~40 servers, each constructing credentials) doesn't blow past the package's CI test timeout. `SECURITY.md` is updated to reflect bcrypt and the failure-path throttle (was previously documented as "no rate limiting, SHA-256").
- **Config-reload lifecycle: new instances are built before old ones are torn down** ([#261](https://github.com/brunoga/pipeliner/pull/261)). `Server.reload` changes signature from `func() error` to `func(content []byte) error` and now owns the entire pipeline: parse → validate → `BuildTasks` → atomic write → commit the in-memory task swap. The old order was disk-write → reload-from-disk, with old `Shutdown()` happening before new construction; the new order builds the new instances first and only swaps if every plugin factory succeeds. A consequence visible to plugin authors: a plugin's `Shutdown()` may now be called on an instance that was constructed but never had `Generate` / `Process` / `Consume` / `Commit` invoked — when a sibling plugin's factory fails partway through a reload, the new instances that *were* built are cleaned up immediately and the old instances keep running. `PLUGIN_DEVELOPMENT_GUIDE.md`'s reload-lifecycle section is rewritten to describe the new order.

### Fixed

- **Visual editor zoom anchors on the cursor (wheel) and viewport centre (+/- buttons)** ([#260](https://github.com/brunoga/pipeliner/pull/260)). Mouse-wheel zoom previously updated `ve_zoom` without touching pan, so the world point at the canvas top-left stayed fixed and content slid toward the corner as the user scrolled in. The wheel listener was also attached to the inner scaled canvas, so wheel events over empty viewport space were ignored — only hovering over a node triggered zoom. Both bugs share a root cause: `setZoom` didn't anchor on anything. A new shared `zoomAt(z, cx, cy)` helper applies the same math the pinch-zoom path already used — `panX_new = cx - (cx - panX_old) * (zoom_new / zoom_old)` — and the wheel listener moves up to the `ve-canvas-body` viewport container so it catches wheel events anywhere. The `zoomIn` / `zoomOut` toolbar buttons had the same drift bug (different code path) and now anchor on the viewport centre via the same helper. `zoomReset` (100% button) now clears pan so the default-view button can't leave content scrolled off-screen; `zoomToFitHorizontal` clears horizontal pan for the same reason while preserving vertical pan to honour the user's scroll position. 13 new unit tests cover `zoomAt` invariants (cursor-fixed-point across zoom in/out, non-zero starting pan, min/max clamp no-ops), the button helpers (centre anchor, inverse round-trip, missing-body fallback), and the pan-clearing semantics of `zoomReset` and `zoomToFitHorizontal`.
- **Web UI session expiry no longer freezes the dashboard silently** ([#261](https://github.com/brunoga/pipeliner/pull/261)). `requireSession` redirected every unauthenticated request to `/login` via HTTP 303 — including XHR/fetch calls to `/api/*`. The browser auto-followed, the JS received a successful HTML response that didn't parse as JSON, and `dashboard.js`'s catch arm just set "error — retrying" forever with no way back to a usable UI. The user had to manually reload the page. `requireSession` now branches on `strings.HasPrefix(r.URL.Path, "/api/")`: API paths return `401` with a small JSON body, page paths still get the 303 redirect (browsers handle that one correctly). A global `fetch` wrapper installed in `index.html` (before any other JS loads) intercepts 401 responses to `/api/*` and navigates the browser to `/login`, so the SPA recovers from session expiry automatically. `TestRequireSessionBehaviorByPath` covers the 401-vs-303 split.
- **Config save is atomic and validates the full build before persisting** ([#261](https://github.com/brunoga/pipeliner/pull/261)). `apiSaveConfig` used to write the file via `os.WriteFile` before calling `reload`. Two problems: static validation only ran the descriptor-level `Validate` callbacks, not the plugin `Factory`s, so a config that was structurally valid but blew up at instantiation got persisted anyway — the response carried a warning string but the next process startup couldn't load. And `os.WriteFile` is not atomic, so a kill or disk-full mid-write could truncate the user's config to zero bytes. Together with the reload-lifecycle change above, the new flow is: parse → validate → `BuildTasks` → `config.AtomicWriteFile` (temp file in the same dir + rename) → commit the in-memory task swap. Any failure at any step leaves the on-disk file untouched and calls `Shutdown()` on the partially-built plugin instances. `apiReload` (POST `/api/reload`) reads disk first and feeds the bytes through the same path; `TaskDone` pulls queued bytes off `Server.pendingReloadBytes` when running tasks finish so the "save while busy" path also takes the new code path. `POST /api/config` also gains a 1 MB `MaxBytesReader` cap so a malicious LAN client can't buffer arbitrary memory by posting a huge JSON body. New `TestSaveConfigPreservesFileOnReloadError`, `TestSaveConfigRejectsOversizedBody`, and `TestAtomicWriteFile_*` (including a "leaves original on failure" case) exercise the new invariants.
- **Executor `mergeAndDedup` and `failedURLs` guard against empty-URL collisions** ([#261](https://github.com/brunoga/pipeliner/pull/261)). Both kept their map keyed on `entry.URL`. A future plugin emitting URL-less entries would have them all collapse onto the same `""` key — only the first would survive merge, and a single URL-less failure would suppress commit for every other URL-less entry. No current source plugin produces URL-less entries that reach the executor (the empty-URL `entry.New` calls live inside search and list helpers that bypass dispatch), but the sharp edge is cheap to remove: `mergeAndDedup` only tracks non-empty URLs in the seen map, and the executor skips empty URLs when populating `failedURLs` and short-circuits the lookup at commit time so they always commit. Two tests using a title-keyed source/sink exercise the URL-less paths directly.
- **Visual editor `deletePipeline` shifts label, region, and nodes by the same amount** ([#261](https://github.com/brunoga/pipeliner/pull/261)). `_labelY` and `_regionY` shifted unconditionally while each `n.y` was clamped to `≥ 0`. If a deleted pipeline was taller than the offset of a pipeline below it (only reachable through manual node dragging), the region top went negative while the nodes stayed at 0 — visually splitting the pipeline. All three coordinates now shift by the same `vacated` amount; the auto-layout and Tighten Pipelines tools can normalise any resulting negative values.

## [1.9.0] - 2026-06-06

### Added

- **3D badge in the Movies database tab** ([#257](https://github.com/brunoga/pipeliner/pull/257)). The movies tracker keys 3D and non-3D versions of the same title under distinct bucket entries — `recordKey()` mixes `Is3D` into the bucket key by design, so they're independent records — so a user who downloads both ends up with two rows for one title in the Movies view. There was no visual cue separating them: the rows looked identical and the duplicate was confusing. The Title cell now shows a small accent-coloured `3D` pill when `rec.is_3d === true`, styled to match the existing badge family (uppercase, 9px, accent border on transparent background).

### Changed

- **DAG field-certainty analysis is now per entry state** ([#251](https://github.com/brunoga/pipeliner/pull/251), [#253](https://github.com/brunoga/pipeliner/pull/253)). The validator's single `Certain` set carried an implicit assumption that rejected and failed entries don't flow downstream — every narrowing rule (`condition` accept/reject, `require`, route ports, semantic groups) promoted a field to certain on the basis that "entries lacking the field were rejected, so what flows past has it". The 1.8.0 `swap_state` plugin deliberately broke that invariant by reviving rejected/failed entries, and the validator silently accepted configs where the revived entries lacked fields the narrowing had promoted: `... → require(fields=["video_year"]) → swap_state(swap=["rejected","accepted"]) → consumer(Requires=video_year)` validated as OK even though the new Accepted entries provably lack `video_year` — at runtime the consumer would silently skip every entry, or `pathfmt` would render `{video_year}` as the empty string. The fix is structural. Each node now carries four state buckets — Undecided / Accepted / Rejected / Failed — recording what's certain on entries currently in each state, plus a `populated` bitmask tracking which states actually contain entries at this point in the graph. Source plugins populate Undecided; classifier-shaped processors (with non-empty `Produces` — `series`, `movies`, `premiere`, `dedup`) populate their `EffectiveInputStates` and inherit the upstream Undecided bucket into the freshly-populated Accepted bucket, because matching entries flow Undecided→Accepted carrying whatever certainty they already had. `condition` accept rules go through a new `promoteAccepted` primitive that copies Und into Acc and adds the promoted set (so a downstream sink reading Accepted-only correctly sees the field) — without this, accept rules never populated Accepted and the visual editor's "Fields available at input" preview was wrong for any Accepted-reading consumer. `condition` reject rules and `require` go through `narrowAcceptedUndecided`, which promotes fields on the passing buckets and intersects the Rejected bucket against the certainty of the newly-rejected entries (without the absence-checked field) — so a downstream `swap_state` that revives those rejected entries correctly defeats the narrowing. Route ports apply port-accept narrowing only to the passing buckets. `swap_state` exchanges two buckets and their populated bits. A downstream `Requires` check intersects the buckets named in the consuming plugin's `EffectiveInputStates`, with a fallback to `(Accepted ∪ Undecided) ∩ populated` when none of the requested states are populated upstream — so a structurally unreachable node (the typical "no Accept filter in this pipeline" case) doesn't emit noise warnings. The visual editor mirrors the entire model client-side in `internal/web/ui/visual-editor.js` so the live "Fields available at input" panel, condition-builder hints, and `fieldWarnings()` emit the same answers `pipeliner check` returns — without this the live preview was loose (it propagated every Produces and accept-promoted field as certain regardless of state) and silently disagreed with the server after a `swap_state`, `require`, or merge. `/api/plugins` exposes `input_states` (string[]) so the JS knows which buckets each consuming node reads. All 22 sample configs in `configs/*.star` validate identically to the prior model. New tests in `internal/dag/swap_state_test.go` (require+swap, condition+swap, benign-swap) and `internal/web/ui/tests/state-certainty.test.js` (the same scenarios mirrored client-side) keep the two sides in lockstep.
- **`swap_state` README and `PLUGIN_DEVELOPMENT_GUIDE.md` document the per-state model** ([#254](https://github.com/brunoga/pipeliner/pull/254)). The swap_state README's stale "the DAG validator's Reachable/Certain field analysis does not yet model what swap_state does to the entry population downstream" gotcha is replaced with a description of the actual per-state behaviour and the two patterns that avoid spurious downstream warnings (place the swap right before a no-`Requires` sink — the dedup-cleanup pattern — or add a downstream `require`/`condition` to re-establish the contract on the revived population). `PLUGIN_DEVELOPMENT_GUIDE.md` gains a new "DAG field certainty" subsection covering source vs classifier-shaped population, the five narrowing mechanisms (`condition` accept via `promoteAccepted`, `condition` reject + `require` via `narrowAcceptedUndecided`, route ports, semantic groups, `swap_state`), the `EffectiveInputStates` intersection check and its fallback for structurally unreachable nodes, and the visual editor's client-side mirror. The Requires descriptor-field row is updated to reflect per-state buckets (was previously framed as "in Produces of every upstream path"). The State-mutating plugins section gains a forward note that any new state-mutating plugin must teach the validator about its effect on the buckets in `internal/dag/validate.go`.

### Fixed

- **Visual editor: Copy/Cut toolbar buttons appear after direct-click selection** ([#255](https://github.com/brunoga/pipeliner/pull/255)). `selectNode()` (the direct-click path) set `ve.selectedNodeId` but never called `updateCopyButton()`, so single-click selection left Copy/Cut hidden. Region-select reached them indirectly through `updateExtractButton → updateCopyButton`, which is why the bug only surfaced for the direct-click case. The call now lives inside `renderParamPanel()`; every selection-change path already routes through there (selectNode, toggleMultiSelect, marqueeSelect, the Escape key handler, the empty-canvas-click deselect, drag-start, removeNode, function-editor swap) so the toolbar stays coherent with the panel without scattering `updateCopyButton()` calls across every mutation site. A new `TestE2ECopyButtonAppearsAfterDirectClick` Playwright test guards the regression.
- **Visual editor: pasted nodes land inside the active pipeline's region** ([#256](https://github.com/brunoga/pipeliner/pull/256)). `pasteClipboard()` placed new nodes at the viewport's vertical centre. When the user was working on a pipeline whose region sat below that centre (any second-or-later pipeline in a multi-pipeline config), the pasted node landed above the active region — visually disconnected — and `startNodeDrag`'s `effMinY = g._labelY + 36` floor snapped it downward into the region the instant the user grabbed it to move. That looked like the node "jumping" with no visible cause. The paste y is now clamped to `[g._labelY + 36, g._regionY + g._regionH - NODE_H - 24]` so the new node falls inside the active pipeline's vertical band; the viewport-centre is still honoured when it falls inside the band, so single-pipeline configs are unaffected. A new `TestE2EPasteLandsInsideActivePipelineRegion` Playwright test reproduces the bug with a two-pipeline config (pasted y=269 vs floor=300 in the reproducer) and passes with the clamp.
- **Condition README documents the bool-field comparison pitfall** ([#252](https://github.com/brunoga/pipeliner/pull/252)). Missing fields evaluate to `""`, not the typed zero value, so `bluray_3d_release == false` does not match entries where the upstream plugin never set the field — `compareEq` ends up doing `"" == "false"` (after string coercion), which is false, so the rule never fires. The recommended pattern is `!= true` against the truthy literal — that way both "set to false" and "not set at all" trigger the rule. The same trap applies to `video_is_3d`, `enriched`, and `video_proper`.

## [1.8.0] - 2026-06-05

### Added

- **`swap_state` processor swaps entries between two states** ([#244](https://github.com/brunoga/pipeliner/pull/244)). Motivating use case: a cleanup pipeline that should delete `dedup`'s rejected losers without touching the accepted winners cannot be expressed with the existing plugin set — sinks consume only Accepted entries, `dedup` rejects the losers, so no existing path delivers the losers to a delete sink while still excluding the winners. `swap_state(swap=["accepted", "rejected"])` does this in one node: the bidirectional flip turns losers Accepted (reaching the delete sink) and winners Rejected (filtered out by the sink), so a `filesystem → metainfo_file → dedup → swap_state → exec("rm {file_location}")` chain correctly targets only the duplicates. Other patterns the bidirectional swap unlocks: rescue failed entries through a fallback sink (`swap=["accepted", "failed"]`), re-feed rejected entries through a relaxed downstream filter (`swap=["rejected", "undecided"]`). `AcceptReason` / `RejectReason` / `FailReason` are preserved across the swap as audit history (so notify templates rendering `{{.FailReason}}` still work for rescued failed entries), and a new `Entry.LastStateChange` field — `{From, To, Plugin, Reason, At}` — records the transition itself so consumers can distinguish "always accepted" (`LastStateChange == nil`) from "rescued by a swap". The `Consumed` flag is orthogonal to State and is left alone across the swap; `Entry.Clone` deep-copies `LastStateChange` so per-fan-out clones don't share the pointer. Worked examples in the plugin README cover cleanup, retry/failover, and re-feeding through a relaxed filter; `configs/dedup-cleanup.star` ([#249](https://github.com/brunoga/pipeliner/pull/249)) is the canonical validating sample with a header that walks through *why* the bidirectional swap is what makes a single sink correctly target only the duplicates.
- **Declarative `Descriptor.InputStates` replaces the per-plugin "skip rejected/failed" convention** ([#245](https://github.com/brunoga/pipeliner/pull/245), [#246](https://github.com/brunoga/pipeliner/pull/246), [#247](https://github.com/brunoga/pipeliner/pull/247)). Every processor in the codebase used to open its `Process` method with `if e.IsRejected() || e.IsFailed() { continue }` (23 of 28 carried the canonical form; 3 had non-default hand-rolled variants). It was pure convention — no framework enforcement, no compile-time check, no lint rule — so a new plugin author who forgot the guard would silently operate on rejected entries. Plugins with broader or narrower state needs (`accept_all`, `dedup`, `limit`, the new `swap_state`) had to write a different bespoke guard. `Descriptor.InputStates` (typed `entry.StateSet`, a uint8 bitset over the four states) declares which states the plugin's `Process` or `Consume` method actually acts on; the executor pre-filters upstream entries to this set before calling the plugin, and merges the excluded entries back into the downstream slice so they continue to flow for bookkeeping and downstream visibility. Pre-built named constants cover every common case — `StatesAcceptedOnly`, `StatesUndecidedOnly`, `StatesAcceptedUndecided`, `StatesAllButFailed`, `StatesAll`. `EffectiveInputStates()` returns the declared value or a role-appropriate default (`StatesAcceptedUndecided` for processors, `StatesAcceptedOnly` for sinks); sinks additionally have an always-on consumed-exclusion at the boundary because `consumed` is orthogonal to State. The sweep retired the 23 canonical skip-guards in processors, added explicit declarations on the 3 exception plugins (`accept_all=StatesUndecidedOnly`, `dedup=StatesAcceptedOnly`, `limit=StatesAcceptedOnly`), retired the `entry.FilterAccepted(entries)` wrappers in all 9 production sinks, and removed the chained-sink special case in the executor (the per-sink pre-filter subsumes it). `swap_state` is the canonical example of a non-default declaration with `InputStates: entry.StatesAll`. Behaviour is unchanged for every existing plugin — defaults match what the per-plugin guards already did. The new `notify-on-failure` pattern (a chained sink with `InputStates: StateBit(Accepted) | StateBit(Failed)`) becomes expressible for the first time because `swap_state` cannot sit between sinks (the DAG validator only permits sink → sink chains); a user-facing Starlark config knob is a deferred follow-up but the underlying mechanism ships now.

### Changed

- **`pipeliner check` no longer warns on the FilterAccepted-style per-plugin gate** because that gate is gone — the executor's pre-filter does the same job declaratively. Validator warnings continue to surface stuff that matters: deprecated-field references, accept-only `condition` nodes, merge-gap field-certainty issues, and unsatisfied `Requires` groups.
- **Plugin development docs** ([#245](https://github.com/brunoga/pipeliner/pull/245), [#247](https://github.com/brunoga/pipeliner/pull/247)). `PLUGIN_DEVELOPMENT_GUIDE.md` gains an `InputStates` row in the descriptor-fields table, a new "Declaring InputStates" subsection with a per-set guidance table (when to reach for each named constant, with codebase examples), a new "Sinks specifically" subsection spelling out the always-on consumed exclusion and the notify-on-failure descriptor pattern, and updated `ProcessorPlugin` + `SinkPlugin` "Rules" sections (drop the obsolete "skip rejected/failed yourself" / "call FilterAccepted yourself" bullets; example snippets drop the redundant guards with a one-line comment explaining why they're absent). A new "State-mutating plugins" subsection under the Entry data model documents the contract for `swap_state`-style plugins: declare `InputStates: StatesAll`, populate `LastStateChange` on every transition, preserve `AcceptReason` / `RejectReason` / `FailReason` as audit history.

### Removed

- **Per-plugin skip-guards from 23 processors** ([#246](https://github.com/brunoga/pipeliner/pull/246)) and **`entry.FilterAccepted(entries)` wrappers from 9 sinks** ([#247](https://github.com/brunoga/pipeliner/pull/247)). Both classes of boilerplate are subsumed by the `InputStates` pre-filter and add no value above it. Four plugin-internal tests went away because they were testing the in-plugin guard behaviour — passing pre-rejected/failed entries directly to `Process` and asserting the entry was not mutated. With the new contract, `Process` is only called with entries in the plugin's declared `InputStates`; exercising it with out-of-contract input is non-meaningful. The behaviour they covered is now enforced centrally by the executor and tested in `internal/executor/executor_test.go`.
- **Executor chained-sink special case** ([#247](https://github.com/brunoga/pipeliner/pull/247)). The line `produced = entry.FilterAccepted(upstream)` that hard-coded the "chained sinks only see what the upstream sink accepted" rule is gone — the same effect now falls out of the next sink in the chain pre-filtering its own input via the general `InputStates` mechanism.
- **`entry.FilterAccepted` helper** is kept callable for backward compatibility and for use in tests as a one-line equivalent of "the entries a default sink would actually receive". Its docstring is updated to reflect that it's no longer called by production sinks or by the executor's chained-sink path.
- **Unused `entry.FieldTypeOf` helper** ([#248](https://github.com/brunoga/pipeliner/pull/248)). Leftover from an earlier metadata refactor; no production caller, no test caller, no docstring reference. `WithBaseURL` (test-only) and `RequireAny` (test-only, kept to preserve AND-of-OR Requires semantics for future plugins) remain — both are documented false-positives from `deadcode ./...`.

## [1.7.1] - 2026-06-05

### Added

- **`pipeliner check` warns when a `condition` node has no reject expression** ([#241](https://github.com/brunoga/pipeliner/pull/241), [#242](https://github.com/brunoga/pipeliner/pull/242)). A condition with only `accept` rules — no top-level `reject` in the single-rule form, no item with a `reject` key in the `rules` list — only Accepts matching entries; the non-matching ones stay `Undecided` and `PassThrough` forwards them as-is. The filter therefore silently does nothing for most entries, despite the natural reading of "keep only entries where X". The motivating case: a `movies-3d-discover` pipeline used `condition(accept="bluray_3d_release == 'true'")` after `metainfo_bluray` to keep only releases with a real 3D edition, but every non-3D entry sailed through to the print sink — `in=80 out=80` with zero rejects logged. The new warning fires from `dag.Validate`, names the node, and shows the two correct patterns (`reject="not (X)"` or `rules=[{"accept": X}, {"reject": "true"}]`); it flows through both `pipeliner check` and the web UI's `/api/config` validation endpoint without any plumbing changes since both already consume `warnings` from `dag.Validate`. A second related pitfall is documented alongside in the plugin README and user guide: comparing bool fields with `== false` doesn't match missing fields because the expression evaluator returns `""` for unset identifiers (so `"" == "false"` is false); the recommended pattern is `!= true` against the truthy literal, which correctly rejects both "set to false" and "not set at all". Three bundled sample configs (`bluray-discover.star`, `jackett-tv-transmission.star`, `route-port-contracts.star`) were silently exhibiting the accept-only bug and are rewritten with `reject` so they validate cleanly and now demonstrate the right pattern for anyone copying them.

### Fixed

- **`bluray_releases` strips trailing 3D / 4K format tokens from emitted Title so list= consumers fuzzy-match correctly** ([#238](https://github.com/brunoga/pipeliner/pull/238)). Calendar rows are titled e.g. `"Avatar 3D"` / `"Inception 4K"` on Blu-ray.com, and `entryFromCalendar` / `entriesFromIndex` were passing those tokens through to `Entry.Title` verbatim. When the plugin is used as a list source (`movies.list=["bluray_releases"]`), `ResolveDynamicList` reads `Entry.Title` and feeds it through `match.Normalize` — which lowercases and collapses separators but does *not* strip `3d` / `4k`. An incoming release parsed as `"Avatar"` therefore never fuzzy-matched the `"avatar 3d"` list entry and was silently rejected by the `movies` filter. The two emit sites now use `stripFormatToken(...)` for both `Entry.Title` and `FieldTitle`; format information remains structurally available via `bluray_format` and `bluray_is_3d_edition`, so nothing downstream loses information. The plugin's own `indexKey` already stripped the same tokens, so the cache layout is unchanged.
- **Visual editor renders both search and list badges on palette chips for plugins that advertise both capabilities** ([#239](https://github.com/brunoga/pipeliner/pull/239)). The palette chip render in `visual-editor.js` used a mutually-exclusive ternary — `is_search_plugin ? 'search' : is_list_plugin ? 'list' : ''` — so a plugin (or user function) registered with both `IsSearchPlugin: true` and `IsListPlugin: true` only ever showed the SEARCH badge. `bluray_releases` is the canonical case. The hover-accent CSS class and drag tooltip had the same bug. Both badges, both classes, and both tooltip lines now render side-by-side. Canvas sub-node rendering at L675-679 is unchanged — those badges are driven by how the node was wired in the graph (`isSearchNode` xor `isListNode`), not by the plugin's capability set, so the existing ternary is correct there.
- **`deluge` sink logs the offending URL on failure, tightens URL validation with `net/url.Parse`, and summarizes the cryptic Twisted `Unsupported scheme: b''` traceback into a one-line error** ([#240](https://github.com/brunoga/pipeliner/pull/240)). Two prior fixes ([#201](https://github.com/brunoga/pipeliner/pull/201), [#204](https://github.com/brunoga/pipeliner/pull/204)) tightened source-side URL validation in `rss` and `jackett` and added a `strings.HasPrefix` guard in the deluge sink, but the `Unsupported scheme: b''` failures kept appearing on `tvshows-favorites` runs against Jackett. The reason the third fix was hard was that the deluge error log only included the entry title — the URL bytes actually being passed to the daemon were invisible, so every fix was a guess. Three changes: (1) `validateTorrentURL` replaces the `HasPrefix` check with `net/url.Parse` and rejects URLs whose scheme is anything but `http`/`https`/`magnet`, and additionally requires a non-empty `Host` on http(s) URLs — catching the degenerate-but-prefix-passing shapes (`"http://"`, `"/dl/foo.torrent"`, `":foo"`) that surface in Twisted as the `b''` scheme. (2) The "deluge: add torrent" error log now carries `url` and `link_type` alongside the existing title + err, so the next occurrence finally captures what URL is failing. (3) `summarizeAddError` detects the wall-of-Python-traceback deluge returns for the empty-scheme case (and the named-scheme variant `b'magnet'` etc.) and rewrites it as a one-line message that names the URL and the likely cause (broken indexer redirect Location header). The entry's `FailReason` is no longer a multi-paragraph Python traceback.

## [1.7.0] - 2026-06-04

### Added

- **`bluray_releases` source and `metainfo_bluray` processor scrape Blu-ray.com for catalog-grounded release metadata** ([#234](https://github.com/brunoga/pipeliner/pull/234)). The motivating problem: `metainfo_file` sets `video_is_3d=true` for anything tagged "3D" in a release filename, but a large fraction of those are upscales, conversions, or mis-tagged half-rips rather than real BD3D source material. Without an external ground truth there was no way for a pipeline to tell a genuine BD3D rip apart from a fake. The new plugins introduce that ground truth from Blu-ray.com's release catalog. `bluray_releases` (source) scrapes the monthly release calendar and is also usable as a `SearchPlugin` inside `discover.search` and as a list source inside `series.list` / `movies.list`. `metainfo_bluray` (processor) enriches movie entries with the matching catalog record — release date, studio, country, year, runtime, codec (e.g. `MPEG-4 MVC` = the BD3D codec), resolution, aspect ratio, edition, format (`BD` / `UHD` / `BD3D` / `DVD`) — and the two new 3D booleans: `bluray_3d_release` is true when the *movie* has any 3D release in the catalog, and `bluray_is_3d_edition` is true when *this specific release record* is the 3D edition. The fake-3D filter is then `video_is_3d == true and bluray_3d_release != true`. Three SQLite-backed caches keep request volume low: `cache_bluray_index` (720h, normalised-title → `[]IndexEntry` map, populated by both calendar passes and search fallbacks so it accumulates across runs), `cache_bluray_detail` (168h, full `Release` per ID), and `cache_bluray_search_neg` (168h, "we searched, found nothing" markers that prevent re-hitting `/search/` for known misses). Lookup order is in-memory index → SQLite index → negative cache → `/search/` (write-through). A weekly `bluray_releases` source pass warms the index so per-entry enrichment usually never hits `/search/`. New field constants in `internal/entry/info.go`: `bluray_id`, `bluray_url`, `bluray_format`, `bluray_studio`, `bluray_country`, `bluray_year`, `bluray_release_date`, `bluray_runtime_minutes`, `bluray_codec`, `bluray_resolution`, `bluray_aspect_ratio`, `bluray_edition`, `bluray_3d_release`, `bluray_is_3d_edition`. Sample configs cover each role independently: `configs/bluray-calendar.star` (source), `configs/bluray-enrich.star` (processor + `route()` fake-3D detector), `configs/bluray-discover.star` (search backend inside `discover`). Tier 2/3 catalog data (HDR variants, audio/subtitle tracks, packaging photos, prices, ratings) is deliberately out of scope for v1.
- **`bluray_releases` auto-routes to the dedicated 3D calendar when `formats=["BD3D"]` and supports historical backfill** ([#235](https://github.com/brunoga/pipeliner/pull/235)). Blu-ray.com publishes `/3d/releasedates.php` with the exact same `movies[N] = {…}` JS-array structure as `/movies/releasedates.php` (so the same parser handles both) but server-side filtered to BD3D releases only. For BD3D-only configurations this is dramatically cheaper: a typical recent month has 100+ rows on the generic calendar with only 0-3 BD3D entries, the rest parsed and discarded by the client-side format filter. When the configured format set is exactly `{BD3D}`, `Generate` now hits `List3DMonth` instead — which also forces `Format=BD3D` on every parsed row, fixing edge-case titles like `"Alita: Battle Angel 4K and 3D"` that don't end with the ` 3D` token `FormatFromTitle` expects. Default and multi-format configs still hit `/movies/releasedates.php`, so existing pipelines are unaffected. The `windows()` cap is also lifted from 240 to 600 months (50 years) — it's a malformed-config guard, not a user limit, and 600 months covers the entire BD3D era (2010-09 → today) plus future headroom. With that change a one-shot historical backfill of the BD3D catalog is just `input("bluray_releases", from_year=2010, from_month=9, to_year=…, to_month=…, formats=["BD3D"])` — ~180 small monthly fetches at the default 1 req/sec, ~3 minutes total. After it runs the title index is fully warm and `metainfo_bluray` enrichment for any 3D-era movie hits `cache_bluray_index` without an HTTP round-trip. No new fields, config keys, or descriptors — pure behaviour change inside `Generate()`. Other 3D-related endpoints audited and rejected as not worth wiring: the `/3d/` landing page carries strictly less data than the calendar (no release date, studio, year, edition), `/movies/movies.php?format=3d` silently ignores the format filter and serves the generic catalog, `/search/?section=3d` returns zero rows without a keyword, and sibling `/4k/releasedates.php` / `/dvd/releasedates.php` 404.

### Fixed

- **`movies` tracker tolerates ±1 year release-year drift between theatrical and Blu-ray releases** ([#236](https://github.com/brunoga/pipeliner/pull/236)). The tracker key is `(title, year, is3D)`, but release filenames disagree on which year encodes a film — festival/theatrical year versus Blu-ray release year — depending on the encoder's convention. The motivating case was *Good Boy* (2025 theatrical / 2026 Blu-ray): a 2160p copy was downloaded and stored as `good boy|2026`, then two days later a 1080p H.264 rip with `2025` in the filename arrived through a different pipeline. The exact-key lookup for `good boy|2025` missed, `IsSeen` returned false, and the 1080p got accepted as a brand-new movie with reason `"matched"` instead of `"already downloaded"`. The same brittleness defeated quality-upgrade detection in the reverse direction: a stored 1080p at year=2026 plus a drifted 2160p at year=2025 would skip the upgrade check entirely (since `Latest(...).Year != year` short-circuited it). `IsSeen` now falls back to a year-tolerant scan (`LatestNearYear`) when the exact key misses and `year != 0`, and the `movies` filter calls `LatestNearYear` in place of `Latest + rec.Year == year` so the upgrade decision uses the same window. The tolerance is `±1` year — wide enough to absorb theatrical/home-video drift, narrow enough that genuinely independent films sharing a title stay distinct (e.g. *The Matrix* 1999 vs. a 2021 reboot, ≥2 years apart). The existing `year == 0` fallback (yearless filenames matching previously-enriched real years) is preserved. The fix is independent of the 1.5.0 quality-plugin refactor — the dedup path was unchanged across that refactor — but the year-key brittleness predates it.

## [1.6.0] - 2026-06-03

### Added

- **`trakt_list` and `tvdb_favorites` surface the rich metadata they already fetch** ([#231](https://github.com/brunoga/pipeliner/pull/231)). Both sources were calling APIs that return rating, votes, genres, overview, network, language, country, and more in a single round-trip, then writing only Title / `media_type` / IDs and throwing the rest away. A downstream `trakt_list → condition(accept="video_rating >= 7")` silently passed everything because the field was empty; the same pipeline forced users to chain a redundant `metainfo_trakt` step just to recover data that was already in the original list response. Both sources now feed their full API response through `e.SetVideoInfo` / `e.SetMovieInfo` / `e.SetSeriesInfo` and set `enriched=true`, so list-only pipelines can filter on `video_rating`, `video_genres`, `video_year`, `series_network`, etc. without an extra enrichment node. `trakt_list` surfaces year, rating, votes, genres, overview, and IMDb ID from the basic list response; with the Trakt extended-fields work below it also surfaces runtime, language, country, certification, trailer, homepage, tagline (movies), and network/status/first_aired (shows). `tvdb_favorites` surfaces description, year, language, country, genres, popularity (from TheTVDB's Score), poster, network, and first-air date.
- **Trakt's `extended=full` payload is fully captured** ([#232](https://github.com/brunoga/pipeliner/pull/232)). Both `itrakt.Client.Search` (used by `metainfo_trakt`) and `itrakt.Client.GetList` (used by `trakt_list`) request `extended=full`, which carries runtime, country, language, trailer, homepage, certification for both shows and movies, plus network / status / first_aired for shows and tagline for movies. None of these were being captured on `itrakt.Item`. The struct now declares them, and a new `itrakt.ToVideoInfo` helper maps an `Item` onto `entry.VideoInfo` so `metainfo_trakt` and `trakt_list` emit identical fields from identical input — no drift, no per-call manual copy. ISO 639-1 language and 3166-1 alpha-2 country code → display name lookups move from `plugins/processor/metainfo/tmdb` to a new `internal/locale` package so Trakt and TMDb share them; TVDB keeps its own 3-letter tables in `internal/tvdb/codes.go` because TVDB returns ISO 639-2 / 3166-1 alpha-3.
- **`video_homepage` field** ([#232](https://github.com/brunoga/pipeliner/pull/232)). `VideoInfo.Homepage` (constant: `FieldVideoHomepage` / `"video_homepage"`) is populated by `metainfo_tmdb` (from `detail.Homepage`), `metainfo_trakt`, and `trakt_list` (from `item.Homepage`). The natural use case is a notify template that links straight to the official site: `Watch on: {{index .Fields "video_homepage"}}`.
- **Visual editor migrates function bodies on load** ([#230](https://github.com/brunoga/pipeliner/pull/230)). The legacy-`quality=` migration introduced in 1.5.0 (#227) tags any node it injects with `auto_migrated`, and the visual editor bubbles that flag up to the call-site card so the dashed amber badge already appeared on function calls whose body still used the old form. But `fd._sourceText` is the raw def-block text extracted from the saved config and `dagToStarlark()` re-emits it verbatim — so saving from the visual editor round-tripped the deprecated `quality=` straight back to disk. Users had to open every annotated function manually and hit Save inside the function editor to persistently migrate it. The textToVisualSync load loop now runs a second pass: for each user function, parse the body with `parseFunctionBodyNodes` (which already mirrors the Go-side migration in JS) and, if any internal node carries `autoMigrated`, regenerate `_sourceText` via `nodesToFunctionSource` before any rendering. The text-editor pane now shows the migrated source immediately and a plain Save persists it.

### Changed

- **`metainfo_tvdb` routes TheTVDB's Score to `video_popularity` instead of `video_rating`** ([#231](https://github.com/brunoga/pipeliner/pull/231)). TheTVDB's `Score` field is a popularity ranking, not a 0-10 user rating — see the `// popularity score` comment on `internal/tvdb/client.go`'s `Series.Score`. It was being written into `video_rating` alongside the 0-10 user ratings from TMDb (`vote_average`) and Trakt (`rating`), so a downstream `accept="video_rating >= 7"` rule changed meaning depending on which provider had enriched the entry — fine after TMDb or Trakt (0-10 scale), incoherent after TVDB-only enrichment (ranking with no natural ceiling). The plugin now writes `Score` to `video_popularity` (matching TMDb's `Popularity → video_popularity`), and leaves `video_rating` unset for TVDB-only enrichment. **Behavior change:** a pipeline that enriches with **only** `metainfo_tvdb` and filters on `video_rating` becomes a no-op (the field is empty). The previous value had inconsistent units anyway. Switch to `video_popularity` for the popularity ranking (still produced by TVDB) or chain `metainfo_trakt` / `metainfo_tmdb` downstream for a real user rating. No sample configs use `video_rating` in a TVDB-only context — every one of them has `metainfo_tmdb` or `metainfo_trakt` upstream of the rating check — so they're unaffected.
- **TVDB code-name helpers move to `internal/tvdb`** ([#231](https://github.com/brunoga/pipeliner/pull/231)). `languageName`, `countryName`, and `parseDate` were private to `plugins/processor/metainfo/tvdb` even though they implement standard TVDB-shaped lookups (ISO 639-2 → display name, ISO 3166-1 alpha-3 → display name, TVDB's mixed-format date strings → `time.Time`). With `tvdb_favorites` now wanting the same translations to populate its enrichment fields, the helpers move to `internal/tvdb/codes.go` as exported `LanguageName` / `CountryName` / `ParseDate` so both call sites use the same tables.

## [1.5.0] - 2026-06-03

### Added

- **`limit` filter plugin caps how many accepted entries pass through, optionally taking the top N by a sort field** ([#226](https://github.com/brunoga/pipeliner/pull/226)). Motivated by manually-triggered "go wide" pipelines — e.g. a `discover` over a full Trakt watchlist that yields 70+ candidates the user wants to download a few at a time. With just `n=`, the first N accepted entries in arrival order win and the rest are rejected with `limit: N-entry cap reached`. With `sort=<field>` (and optional `order="asc"|"desc"`, default `desc`), entries are stable-sorted by that field and the top N win — the reject reason becomes `limit: N-entry cap reached (ordered by <field> <order>)` so the log explains *why* a particular release lost its slot. Sort values are typed: numeric (`int`, `int64`, `float64` cross-comparable), strings, `time.Time`, and booleans are all supported, and string-encoded dates from RSS (`published_date` in RFC822/RFC3339/etc.) are promoted to `time.Time` so they sort chronologically rather than lexicographically. Entries missing the sort field are bucketed last regardless of `order`, so a present-value entry always beats a missing-value one. The shared `internal/dateparse` package (RFC3339, RFC822, common feed layouts) is extracted from `age` and reused here, removing its private layouts list.
- **`quality` filter plugin gates entries by parsed `_quality` against a spec** ([#227](https://github.com/brunoga/pipeliner/pull/227)). Spec parsing used to live three times — once each inside `series`, `movies`, and `premiere`. The standalone filter replaces that duplication and turns quality into a normal composable DAG node. Required `spec=`, optional `on_missing` (`pass` default, or `reject` to drop entries without a `_quality`). The reject reason names both the parsed quality and the spec — `quality: 480p WEB-DL does not match spec "720p+"` — so the log makes the gate visible. Sample configs are rewritten to place `process("quality", spec=…)` upstream of the tracker plugins.
- **Visual editor marks auto-migrated nodes** ([#227](https://github.com/brunoga/pipeliner/pull/227)). When a config-load migration injects a node that doesn't exist in the text source, the new `dag.Node.AutoMigrated` field flows through to the editor's JSON response and the node renders with a dashed amber border and an `auto-migrated` badge whose tooltip names the migration. The marker bubbles up to function-call cards too — when the injection lands inside a `# pipeliner`-annotated function body, the parent call site shows the badge so users don't edit a node that doesn't exist on disk. The same migration logic runs inside the function-body editor (a JS-only parse path that bypasses the Go-side Starlark exec), and handles both literal values (`quality="720p+"`) and param references without defaults (`quality=quality`) — saving from the function-body editor persistently migrates the function source to the new form.

### Changed

- **`quality=` config key removed from `series`, `movies`, and `premiere` — quality gating moves to the new `quality` filter** ([#227](https://github.com/brunoga/pipeliner/pull/227)). The three tracker plugins now own *only* identity + tracker logic; spec matching is a separate upstream node. A config-load migration registry (`internal/config/migrations.go`) keeps every legacy config working: when Starlark execution sees `quality=` on one of the three plugins, the key is stripped from the call's config map and an explicit `process("quality", spec=<value>)` node is injected upstream, with a deprecation warning surfaced via `Config.LoadWarnings` (printed by `pipeliner check`). The registry is the surface for future deprecations — each entry is a self-contained `Migration{Name, Apply}` value and adding the next one is a small append. The text source is never rewritten; the in-memory graph carries the injected node tagged so the visual editor can highlight it. Users see the new form in samples and the user guide; existing configs keep running until the user updates them.
- **`series` and `movies` share a single PROPER/REPACK upgrade decision** ([#227](https://github.com/brunoga/pipeliner/pull/227)). Both plugins call `internal/quality.Decide(incoming, stored, properOrRepack, storedIsRepack)` which returns `UpgradeNo`, `UpgradeQuality`, or `UpgradeProperRepack`. The old per-plugin `if betterQuality || (properOrRepack && notDowngrade)` blocks are gone, and the two plugins now agree exactly on what "the same release reappearing in the feed shouldn't re-download forever" means.
- **Shared config-parsing helpers in `internal/plugin`** ([#227](https://github.com/brunoga/pipeliner/pull/227)). `IntVal(any, def) int`, `ToStringSlice(any) []string`, and `OptBool(cfg, key, def) bool` move out of the per-plugin copies in `series`, `movies`, and `premiere` and into `internal/plugin/helpers.go`. Other plugins still keep their own copies for now — out of scope for this refactor; they can migrate incrementally.

### Fixed

- **`series` no longer re-downloads the same PROPER/REPACK release on every run** ([#227](https://github.com/brunoga/pipeliner/pull/227)). `series.Record` had no `Repack` field, and the upgrade check was `betterQuality || (properOrRepack && notDowngrade)` — so the second time a `S01E01.REPACK.720p` release appeared in a feed (with the first already downloaded as the stored record), it satisfied the `notDowngrade` branch and got accepted again. And again. The fix mirrors what `movies` already did: `series.Record` gains a `Repack bool`, populated at commit time from `video_proper`/`video_repack`, and the shared `quality.Decide` adds `!storedIsRepack` to the PROPER/REPACK branch so chaining REPACK → REPACK at the same quality is blocked. Pre-existing records (written before this field existed) decode as `Repack: false`, costing one extra re-download in the worst case before the new record is stamped with the correct flag.
- **Visual editor keeps sub-nodes inside the pipeline region during drag** ([#228](https://github.com/brunoga/pipeliner/pull/228)). Dragging a parent node with an attached `list` or `search` sub-node (or a `route` parent with port children) could push the sub-node outside the pipeline region — most visibly, a `list` card sitting above a `movies` parent ending up above the pipeline label when the parent hit the top boundary. Only the parent's `minDragX` / `minDragY` was being clamped; sub-nodes inherited the same translation delta and slipped through. Both drag paths (single-node and multi-node) now compute the parent's *effective* clamp at drag start by walking the snapshotted sub-node offsets — the parent must stay far enough below/right that every sub also clears the region edge. Layout-agnostic: only subs above or to the left of their parent add a constraint (list plugins usually do); subs below or to the right add none (search plugins usually do) because the region grows downward/rightward to fit them.

## [1.4.0] - 2026-06-02

### Added

- **`trailer` filter plugin drops trailer / teaser / featurette / behind-the-scenes entries (or keeps only them)** ([#222](https://github.com/brunoga/pipeliner/pull/222)). Trackers and discovery feeds occasionally publish trailers alongside the full release — the 3D-movies discover log that motivated #221 surfaced `Avatar: Fire and Ash (2025) IMAX 3D Full SBS Trailer 1` inside what was meant to be a full-movie pipeline, and there was no built-in way to filter it out short of a hand-written `regexp` rule. The new processor matches a small set of short-form-release tokens against the entry title with case-insensitive word boundaries — `trailer`, `teaser`, `sneak peek`, `featurette`, `behind the scenes`, `BTS` — and accepts space, dot, dash, or underscore as token separators so scene-style names like `Sneak.Peek` and `Behind_The_Scenes` still match. A single `mode` config key controls behaviour: `mode="reject"` (default) drops trailer-like entries, while `mode="accept"` rejects everything that is *not* a trailer (suitable for trailer-only feeds). Word boundaries keep movie titles such as "The Greatest Showman" or "Movie Featuring Star" from triggering false positives — `\bfeaturette\b` doesn't match `Featuring`.

### Fixed

- **`quality="3dfull"` no longer accepts half rips, conversions, AI upscales, or plain SBS / OU** ([#221](https://github.com/brunoga/pipeliner/pull/221)). The 3D format parser had three blind spots that all let releases past a `quality="3dfull"` gate which should have been rejected. (1) The compound-marker regex `re3D` only accepted dash-joined half markers — `H-OU`, `Half-SBS` — so the very common space-separated scene forms `H OU` / `Half SBS` matched only the trailing bare `SBS` / `OU` alternative and fell through to the Full case (the title that surfaced the bug was `Ballerina 3D 2016 1080p H OU BluRay x264 DTS 5 1 vice`). (2) Bare `SBS` and `OU` were classified as Full, but scene convention reserves the prefix-less form for half-resolution rips — a "1080p SBS" release cannot physically be full-SBS (which would be 3840×1080); full-resolution rips are explicitly tagged `F` / `Full`. (3) `re3DConv` recognised only `3D-Conv` / `3DConv` and the standalone word `CONVERT`, so the matching space form `3D Conv` (e.g. `Ballerina 2025 3D Conv FSBS DDP 5 1 Atmos AETHER`), bare `Conv` / `Conversion` / `HT Conversion`, `AI Enhanced` / `Upscaled`, and the AI conversion-tool signatures `StereoCrafter` / `DepthCrafter` were all unrecognised. `re3DConv` is now split into a *strong* group (`3D-Conv`, `HT Conversion`, `StereoCrafter`, `DepthCrafter`) that always implies Conv, and a *weak* group (bare `Conv` / `Convert` / `Conversion` / `AI Enhanced` / `AI Upscaled` / `Upscaled`) that only implies Conv when a native 3D marker is also present in the same title — so a non-3D 4K-upscaled SDR remaster with `Upscaled` in the title isn't misclassified as 3D-Conv. `re3D` tolerates space separators in every compound marker (`Full SBS`, `F OU`, `Half SBS`, `H OU`, etc.) and `Parse` normalisation strips spaces too. `parseFormat3D` is updated symmetrically on the spec side (`sbs` / `ou` / `hsbs` / `hou` → Half, `fsbs` / `fou` / `full-sbs` / `full-ou` added as Full, `mvc` accepted as a BD3D spec token). **Breaking change for user specs:** configs that wrote `quality="sbs"` or `quality="ou"` to mean "full SBS / OU" now mean Half. Update them to `quality="fsbs"` / `quality="fou"` if you want full-resolution.

## [1.3.2] - 2026-06-02

### Fixed

- **`discover` caches results within the interval instead of skipping the title entirely** ([#216](https://github.com/brunoga/pipeliner/pull/216)). The per-title cooldown introduced in 1.3.0 was implemented as "skip the title and emit nothing until the TTL expires," so a 24h interval meant ~23h of every day the downstream pipeline saw zero entries for any cooldown-throttled title. The intent was to throttle the indexer re-search, not the downstream flow. The bucket schema gains a `results` field; within the cooldown the cached entries are re-emitted, and after the cooldown a fresh search refills the cache. Legacy pre-1.3.x records (and dry-run-poisoned records from before this fix) decode as `Results == nil` and are treated as a cache miss so they re-search immediately rather than producing empty output until the cooldown elapses. A legitimate "search returned zero results" cache is distinguished from a legacy record by initializing fresh result slices as `[]*entry.Entry{}` (drops `omitempty` so it encodes as `"results":[]` and decodes as a non-nil empty slice). Dry-runs now bypass the cache entirely — read bypass means a dry-run actually hits the search backends so "is jackett returning anything?" debugging works, and write bypass means a dry-run cannot stamp every title as just-searched and silently no-op the next real run within the TTL (the same idempotency principle as the executor commit phase in #209).
- **`Entry.Get` falls back to the matching struct field for `title` / `url` / `original_url` / `task`** ([#217](https://github.com/brunoga/pipeliner/pull/217)). `require(fields=["url"])` silently rejected every entry it saw with `missing required field: url`, even ones with perfectly valid `Entry.URL` values — and the same trap existed for `title`, `original_url`, and `task`. `require` only inspected the `Fields` metadata bag, and nothing in the codebase populates those four well-known names there; they live on the `Entry` struct. Templates and condition expressions already did the right thing because `interp.EntryData` mirrors the four struct fields into the lookup map before merging `Fields` on top, but `require`, the typed `Get*` helpers, and any other name-based consumer of `Fields` did not. `Entry.Get` (and the `GetString` / `GetInt` / `GetBool` / `GetTime` helpers that now delegate to it) now falls back to the struct field when the key isn't in `Fields`, for those four data-bearing names only. `Fields` takes precedence so metainfo plugins that rewrite `Fields["title"]` with a canonical TVDB/TMDb name continue to win over the raw struct title. Pipeline-machinery fields (`State`, `AcceptReason`, `RejectReason`, `FailReason`, `consumed`) stay out of scope.
- **Pipeline source order is preserved across dashboard, visual editor, and text editor** ([#219](https://github.com/brunoga/pipeliner/pull/219)). The text editor showed pipelines in source order (it's literally the file), but the dashboard and visual editor showed them alphabetically: `BuildTasks` iterated `sortedStringKeys(c.Graphs)` so the scheduler/dashboard order was always sorted, and `/api/config/parse` serialized `c.Graphs` (a Go `map`) whose `json` encoder sorts map keys, so the visual editor's `Object.entries(data.graphs)` always returned alphabetical order. The Starlark loader now records each `pipeline("name", …)` call into a `GraphOrder` slice; a repeated `pipeline()` with the same name overwrites the existing graph but keeps the name at its first-seen position so re-declarations don't reshuffle the UI. `BuildTasks` iterates `GraphOrder` (falling back to alphabetical for programmatically constructed configs), and `/api/config/parse` returns `graph_order` alongside the existing `graphs` map for the visual editor to consume.
- **Log-history scrollback no longer duplicates the visible tail or renders archived lines all-white** ([#215](https://github.com/brunoga/pipeliner/pull/215)). Two compounding bugs in the dashboard live-log scrollback from #199 made it look like the log wrapped around when scrolled to the top. First, `/api/logs/history` counts from EOF, so the first chunk a freshly-connected client requests is always the file's tail — exactly the slice the SSE warm-up just showed; the dashboard prepended it unconditionally, duplicating the visible tail. Second, the rotating log writer strips ANSI so on-disk logs stay grep-friendly, but `renderLogLine` only ran `ansiToHtml`, so the file-sourced duplicates (and genuinely-older lines from rotated archives) rendered all-white. `trimHistoryOverlap` now walks both the chunk and the page from their newest end backwards, dropping every matching pair (comparison strips ANSI so SSE-colored lines match their plain file copies); the server-side cursor still advances by the *original* chunk length so subsequent fetches read strictly-older lines. `plainLogToHtml` mirrors `clog/handler.go`'s `renderMsg` + level-color scheme so genuinely-older lines keep the same timestamp-gray + level-color + keyword-highlight look as the live tail; `renderLogLine` dispatches by ESC-byte presence so ANSI-bearing live lines still go through `ansiToHtml` unchanged.
- **Dry-run badge stays on the "Last run" row** ([#218](https://github.com/brunoga/pipeliner/pull/218)). After a dry-run the **DRY** badge was being rendered inside the right-side `<b>` of the "Last run" row, after the relative time and duration (`1m ago · 1.5s DRY`). On narrow task cards the combined string wrapped to a second line, which pushed the stats grid down and made dry-run cards visibly taller than their non-dry siblings. The badge is now anchored to the **"Last run"** label on the left side of the flex row — the right side stays compact, there is no wrap point in the timing string, and the badge ends up next to the label that describes what kind of run it was. `white-space: nowrap` on `.task-timing > span` acts as a safety net so future label/value growth can't reintroduce the wrap.

## [1.3.1] - 2026-06-02

### Fixed

- **`jackett` probes `t=caps` and falls back to `t=search` on Torznab error 201** ([#213](https://github.com/brunoga/pipeliner/pull/213)). After 1.3.0's #208, `jackett` began sending typed Torznab queries (`t=movie` / `t=tvsearch`) whenever the upstream entry had `media_type` set. Indexers that advertise only the generic `t=search` mode — 3dtorrents is the canonical example — reject those with Torznab error 201, so every search through such an indexer returned zero entries and a logged error. Each indexer's `t=caps` response is now fetched once on first use and cached for the lifetime of the process; the chosen search mode and typed params (`year`, `imdbid`, `tmdbid`, `tvdbid`, `season`, `ep`) are filtered against the caps' `available=` and `supportedParams=` lists, so 3dtorrents et al. get a plain `q=` query instead. If an indexer's caps are wrong or unparseable, a single fallback retry to `t=search&q=…` on a 201 response covers the gap. Caps fetch failures are deliberately *not* cached so a transient probe error doesn't permanently disable typed queries for an indexer.

## [1.3.0] - 2026-06-02

### Added

- **Dry-run mode now actually idempotent + UI controls** ([#209](https://github.com/brunoga/pipeliner/pull/209)). The dry-run docstring promised "fully idempotent" runs, but the implementation only skipped sink side effects — the commit phase still fired, so `movies` / `series` / `seen` / `premiere` trackers advanced their state and the *next* real run silently skipped the entries the dry-run had already "processed". The executor now skips the commit phase entirely when `ex.dryRun` is true, so dry-run is finally repeatable for inspection. The dashboard gets per-task **Dry** buttons and a global **Run all (dry)** action that fire dry-run triggers through the existing endpoints (which now accept `{"dry_run": true}` or `?dry_run=true`); runs surfaced as dry-run get a **DRY** badge on the last-run line.
- **`SearchPlugin.Search` receives the query entry, not just a title string** ([#208](https://github.com/brunoga/pipeliner/pull/208)). The string-only signature was a leftover from when `discover` only had a static title list; in a DAG world the upstream entry carries rich metadata that was being thrown away before the backend ever saw it. `Search(ctx, tc, e *entry.Entry)` now hands the full entry to backends, and `discover` forwards the upstream entry (preferring hint-rich entries over bare static titles when both share a title). In source mode, `Generate()` wraps the configured static query in a synthetic title-only entry so backends fall back to a plain title search.
  - **Jackett** translates available hints into typed Torznab params: `media_type` → `t=movie`/`t=tvsearch`/`t=search`, `video_year` → `year=`, `video_imdb_id` / `jackett_imdb_id` / `trakt_imdb_id` → `imdbid=` (canonical `tt` prefix stripped per Torznab convention), `jackett_tmdb_id` / `trakt_tmdb_id` → `tmdbid=`, `jackett_tvdb_id` / `tvdb_id` → `tvdbid=` (tvsearch only), `series_season` → `season=`, `series_episode` → `ep=` (tvsearch only). Server-side filtering is both more accurate ("It" 1990 vs 2017) and lighter on bandwidth than fetching N results and filtering downstream.
  - **RSS** exposes the same hints as new `url_template` variables (`{Year}`, `{IMDbID}`, `{TMDbID}`, `{TVDbID}`, `{Season}`, `{Episode}`, `{MediaType}`) alongside the existing `{Query}` / `{QueryEscaped}`. Integer hints render as empty string when zero so optional segments like `&year={Year}` don't emit `&year=0` in source mode.

### Changed

- **`jackett` emits `jackett_imdb_id` instead of `video_imdb_id`** ([#205](https://github.com/brunoga/pipeliner/pull/205)). `video_imdb_id` is the canonical IMDb ID field produced by metainfo enrichment plugins. Jackett was setting it directly from the Torznab `imdbid` attribute, while sibling indexer-provided IDs (`jackett_tvdb_id`, `jackett_tmdb_id`) followed the documented `jackett_`-prefixed hint pattern — `jackett` was the only source claiming a "canonical" `video_` field for unverified indexer data. The rename keeps `jackett` honest about what it produces (an indexer claim, not an authoritative ID) and lets downstream metainfo plugins promote hints to canonical fields uniformly. Configs that reference `video_imdb_id` immediately after a `jackett` source must rename it to `jackett_imdb_id`.

### Removed

- **`discover` no longer accepts a `list=` port** ([#206](https://github.com/brunoga/pipeliner/pull/206)). The `from=` / `list=` config key was a vestigial second path that did exactly what an upstream DAG connection already does, with worse error reporting (`Generate()` errors were silently dropped). The linear engine that originally required it has long since been removed, no sample configs use it, so the port, the `AcceptsList` flag on `discover`'s descriptor, and the backing parsing in `newPlugin` / `Process` are now gone. `series.list=` and `movies.list=` are untouched — those have a different filter-against-this-title-set semantic that upstream connections don't naturally express.

### Fixed

- **Visual editor preserves zoom and pan across text → visual switches** ([#210](https://github.com/brunoga/pipeliner/pull/210)). `switchView('visual')` unconditionally called `textToVisualSync()`, which resets `ve_panX` / `ve_panY` and runs `zoomToFitHorizontal()` — so flipping to the text editor and back wiped the visual editor's viewport. Visual ↔ dashboard was unaffected because it uses a separate top-level tab handler that doesn't touch canvas state. A `ve_textDirty` flag now tracks edits to the textarea (set by `oninput`, cleared at the end of a successful `textToVisualSync`); the re-sync is gated on the flag, so a clean tab flip preserves zoom and pan while an edited round-trip still re-fits as before.
- **`metainfo_tvdb` now actually sets `video_year` on enriched series** ([#207](https://github.com/brunoga/pipeliner/pull/207)). `metainfo_tvdb` declared `video_year` in `Produces` but never populated it — `SeriesInfo.Year` was always 0 and `SetSeriesInfo` only writes the field when `Year > 0`. Downstream nodes that required `video_year` after a `tvdb` step were treated as "certain" by the DAG validator but the field was missing at runtime. `Year` is now derived from the parsed `FirstAirDate` that TVDB already returns for every enriched series, matching the field's documented "premiere year" semantics.
- **`jackett` drops items whose link, enclosure, or GUID is not a fetchable URL** ([#204](https://github.com/brunoga/pipeliner/pull/204)). The previous guard only required `<guid>` to be a fetchable URL; an empty, whitespace-only, or scheme-less `<enclosure url>` or `<link>` still produced an entry that then surfaced downstream as a sink failure on an unusable URL. The parser now picks the first candidate (enclosure, link, GUID) that is a fetchable URL after whitespace trimming, and skips the item otherwise. Skipped items emit a warning log identifying the indexer and title so operators can see why a feed item went missing instead of it silently disappearing.

## [1.2.1] - 2026-06-01

### Fixed

- **Deluge sink rejects empty / scheme-less URLs locally** ([#201](https://github.com/brunoga/pipeliner/pull/201)). Entries arriving at the `deluge` sink with `e.URL == ""` (or a URL lacking `http://` / `https://` / `magnet:`) surfaced as a cryptic Twisted traceback from `core.add_torrent_url` — `twisted.web.error.SchemeNotSupported: Unsupported scheme: b''` — buried inside the deluge RPC error. The sink now fails fast with `entry has empty URL` or `unsupported URL scheme: "..."` before any RPC is attempted, so the actionable error lands on the entry's `FailReason` instead of in a Python stack trace.
- **`rss` and `jackett` no longer propagate non-URL feed identifiers** ([#201](https://github.com/brunoga/pipeliner/pull/201)). Both parsers fell back to the RSS `<guid>` (or Atom `<id>`) as `e.URL` when no link / enclosure was present. But RSS GUIDs with `isPermaLink="false"` are opaque identifiers (hashes, internal IDs), and Atom `<id>` is an IRI commonly of the form `urn:uuid:…` or `tag:host,date:…` — none of which are fetchable. The GUID / `<id>` fallback is now only accepted when the value actually starts with `http://`, `https://`, or `magnet:`; otherwise the item is dropped, matching the existing behaviour for items with no link at all. This is the root cause for the Deluge failures above.
- **Drag in the visual editor follows attached search / list sub-nodes** ([#202](https://github.com/brunoga/pipeliner/pull/202)). When a parent node owned a search / list sub-node (e.g. `discover` + `rss_search`, `series` + `tvdb_favorites`) or route ports, dragging the parent left the sub-nodes frozen in place — both for plain single-node drags and for multi-selections where the sub-node was visibly highlighted as part of the group. Stale sub-node positions then persisted into the `# pipeliner:pos` comment on save. Both drag paths now translate each attached sub-node by the parent's *post-clamp* effective delta, so they stay anchored to the parent even when the group hits a pipeline region boundary.

## [1.2.0] - 2026-06-01

### Added

- **Persistent rotating log file** ([#199](https://github.com/brunoga/pipeliner/pull/199)). Both `pipeliner run` and `pipeliner daemon` now tee their slog output through a size-based rotating writer in `internal/logfile`, persisting to `pipeliner.log` next to `config.star` and `pipeliner.db`. Defaults are 10 MB × 5 archives (~50 MB disk cap), uncolored so `cat` / `less` / `grep` stay readable. The file is reopened with `O_APPEND` on restart so the prior session's tail survives, and rotation happens on whole-write boundaries — a single slog record never straddles two files.
- **Dashboard log scrollback** ([#199](https://github.com/brunoga/pipeliner/pull/199)). The Live Log on the dashboard now lazy-loads older entries from `pipeliner.log` when the user scrolls within 40 px of the top, prepending them in chronological order while pinning `scrollTop` so the view doesn't jump. Pagination is server-side via `GET /api/logs/history?offset=N&limit=M`: offsets count lines from EOF and the endpoint walks `.1..N` archives in oldest-to-newest order, so a single request can span the current file and any number of archives. A subtle "── start of recorded history ──" separator marks the end of recorded history.
- **Brand-mark SVG favicon** ([#198](https://github.com/brunoga/pipeliner/pull/198)). Replaces the generic `▶` glyph (which read as "play/media") with a small directed-graph mark that mirrors the visual editor's role palette: green source → blue processor → orange sink, joined by two short edges into a directed-arrow shape. The same SVG is served as the browser-tab favicon and used in the dashboard header, the login page, and the user-guide sidebar so the tab and the app read as one product. Served from the unauthenticated route so the login page renders the icon too.

### Fixed

- **`exitFunctionEditor` no longer drifts pipelines down on save** ([#197](https://github.com/brunoga/pipeliner/pull/197)). After editing a function, clicking *Save* inside the function editor, then *Save & Reload* on the config, every pipeline shifted down by ~one region-height — and *Save & Reload* persisted the drifted layout. `openFunctionEditor` stashes the live `ve.graphs` by reference (absolute y, `_regionY` set), and `exitFunctionEditor` called `initLayout()` directly on that restored reference; `initLayout`'s stored-position branch then added `_regionY` *again*. The conversion is now factored into a shared `initLayoutFromAbsolute()` helper used by both `exitFunctionEditor` and `undo()` (the latter already did the right thing manually), so the next call site that needs to restore absolute-coord graphs can't silently reintroduce the drift.
- **Marquee-select highlights owned `list` / `search` sub-nodes** ([#196](https://github.com/brunoga/pipeliner/pull/196)). Ctrl+Click on a parent that owns a list sub-node (e.g. `series` + `tvdb_favorites`) or a search sub-node (e.g. `discover` + `rss_search`) already highlighted both. Marquee-drag was leaving the sub-node un-highlighted until a full re-render fired, even though the parent ended up in the selection. `marqueeSelect` now mirrors the Ctrl+Click path: after adding a main node it walks `searchNodeIds` / `listNodeIds` and toggles the `multi-selected` class on each. Sub-node IDs themselves stay out of `ve.selectedNodeIds` — they ride along with their parent both visually and during "Extract to Function", matching the existing model.
- **Marquee-select activates the pipeline under the drag** ([#195](https://github.com/brunoga/pipeliner/pull/195)). Rubber-banding inside a pipeline that wasn't the active one silently selected nothing — the commit step only scanned `ve.graphs[ve.activeGraph]`. The marquee now picks the graph at the rectangle's centre via `findGraphAtPosition`, activates it through `setActiveGraph`, and only then iterates that graph's nodes. Marquees that don't intersect any pipeline region (the gap between two pipelines, or below all of them) are now a no-op rather than accidentally selecting nodes from whichever pipeline happened to be active.

## [1.1.1] - 2026-05-31

### Fixed

- **Title matching no longer tolerates single-character edits** ([#193](https://github.com/brunoga/pipeliner/pull/193)). `match.Fuzzy` previously accepted any pair within Levenshtein distance 1, which let "Masters of the Universe (2026)" match the unrelated movie "Master of the Universe (2026)" — and similar single-letter title flips elsewhere — causing the wrong content to download silently. Matching is now exact-or-glob only; `Normalize()` still handles realistic variation (case, dots, underscores, hyphens). Watchlist sources provide canonical titles and user-typed lists are short enough to proofread, so a no-match is observable while a wrong-match was not.

## [1.1.0] - 2026-05-31

### Added

- **Touch and pointer-input support in the visual editor** ([#183](https://github.com/brunoga/pipeliner/pull/183)). Two-finger pinch zoom and pan, palette-to-canvas drag via `PointerEvents`, larger touch targets on coarse-pointer devices. The editor is now usable on tablets, foldables, and touch monitors.
- **Field deprecation framework** ([#185](https://github.com/brunoga/pipeliner/pull/185)). `entry.FieldMeta` now carries `Deprecated`, `ReplacedBy`, and `DeprecationNote` flags. The DAG validator emits an advisory warning whenever a deprecated field is referenced statically — in plugin `Requires`, `condition` rules, `route()` port expressions, `require(fields=…)`, or any `FieldTypePattern` config such as `pathfmt path=…`. Warnings flow through `pipeliner check` and the visual editor's inline validation. The condition/route field picker segregates deprecated names into a dedicated optgroup and renders chips with strikethrough.
- **`media_type` is now set by every plugin that knows it** ([#188](https://github.com/brunoga/pipeliner/pull/188), [#189](https://github.com/brunoga/pipeliner/pull/189)). The `series`, `movies`, and `premiere` filters stamp `media_type` on every processed entry (`Produces`); `metainfo_tmdb`, `metainfo_trakt`, and `metainfo_tvdb` set it on successful enrichment (`MayProduce`); `trakt_list` and `tvdb_favorites` set it on every emitted entry (`Produces`). The payoff lands on `dedup`: a realistic `metainfo_file → … → series/movies → dedup` pipeline no longer flashes a `media_type` warning.
- **`series` and `movies` filters now accept an optional title list** ([#190](https://github.com/brunoga/pipeliner/pull/190)). With neither `static` nor `list` set, the filter operates in **accept-all mode**: every classified entry passes the upstream `Requires` and the quality / tracker checks, with no title matching. The tracker still dedups and detects upgrades by series name + episode ID (or movie title), so this is the right configuration for "download every quality-matching episode/movie I find" pipelines.
- **Visual-editor layout diagnostic** ([#191](https://github.com/brunoga/pipeliner/pull/191)). Setting `localStorage.veDebug = '1'` in the browser console enables verbose `console.log` output at every layout-mutating call site (`initLayout`, `pushUndo`, `undo`, `tightenPipeline`, node drag end, `textToVisualSync`), with compact per-graph y / `_regionY` snapshots. No-op when the flag is unset.

### Changed

- **`dedup` now requires `media_type` to be reachable upstream** ([#188](https://github.com/brunoga/pipeliner/pull/188)). The classifier signal is the trigger for both series and movie modes (formerly: `series_episode_id` alone for series, the now-deprecated `movie_title` for movies). For realistic pipelines this is invisible — `metainfo_file`, `metainfo_tmdb`, `metainfo_tvdb`, and the new classifier-filter `Produces` all set `media_type`. Pipelines that ran `dedup` without any metainfo upstream now get a clear validator error pointing at `media_type` instead of silently doing nothing useful.
- **All source plugins now populate `Fields["title"]`** with their raw entry name ([#184](https://github.com/brunoga/pipeliner/pull/184)). Previously `jackett`, `trakt_list`, `tvdb_favorites`, and `html` only set the `e.Title` struct field, so a bare `input → print` pipeline rendered an empty title. The tier model is documented in the user guide: sources fill `title` with raw → `metainfo_file` cleans it → external providers replace it with the canonical name.

### Deprecated

- **`movie_title` is deprecated** in favor of `title` ([#187](https://github.com/brunoga/pipeliner/pull/187)). Every plugin that wrote `movie_title` also wrote the same value to `title`, so the field is redundant. The validator now warns on any static reference to `movie_title`. **Writes are intentionally preserved for now** so existing notify templates referencing `{{index .Fields "movie_title"}}` keep rendering — removal is a future change.

### Fixed

- **`metainfo_torrent` and `metainfo_magnet` no longer clobber a canonical title** ([#184](https://github.com/brunoga/pipeliner/pull/184)). The `.torrent` display name (essentially the raw release filename) was overwriting the cleaned title set by `metainfo_file` or the canonical title set by `metainfo_tmdb` / `metainfo_tvdb` / `metainfo_trakt`. A movie notify template referencing `{{index .Fields "title"}}` ended up rendering the full release string instead of the expected `"Superman"`. Both plugins now only populate `title` when no title has been set yet — they don't have anything better than the raw source title, so they never clobber upstream cleaning or enrichment.
- **Visual-editor undo no longer shifts pipeline nodes down** ([#191](https://github.com/brunoga/pipeliner/pull/191)). The undo path was calling `initLayout` on a snapshot whose nodes held absolute y, but `initLayout`'s stored-position branch treats stored y as relative and adds `_regionY`. Each undo shifted nodes down by `_regionY` pixels and the shift compounded across multiple undos and later pipelines. The fix subtracts `_regionY` from the restored snapshot before letting `initLayout` add it back.

### Build

- Bump `modernc.org/sqlite` to the latest patch in the `all-go-deps` group ([#186](https://github.com/brunoga/pipeliner/pull/186)).

[1.7.0]: https://github.com/brunoga/pipeliner/compare/v1.6.0...v1.7.0
[1.6.0]: https://github.com/brunoga/pipeliner/compare/v1.5.0...v1.6.0
[1.5.0]: https://github.com/brunoga/pipeliner/compare/v1.4.0...v1.5.0
[1.3.0]: https://github.com/brunoga/pipeliner/compare/v1.2.1...v1.3.0
[1.2.1]: https://github.com/brunoga/pipeliner/compare/v1.2.0...v1.2.1
[1.2.0]: https://github.com/brunoga/pipeliner/compare/v1.1.1...v1.2.0
[1.1.1]: https://github.com/brunoga/pipeliner/compare/v1.1.0...v1.1.1
[1.1.0]: https://github.com/brunoga/pipeliner/compare/v1.0.0...v1.1.0
