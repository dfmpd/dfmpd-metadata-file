<!-- SPDX-License-Identifier: AGPL-3.0-or-later -->

# dfmpd-metadata-file

Independent Metadata inspector for original FLAC bytes. It has no mpv, Navidrome
or daemon-internal dependency. The Source owns original-file authorization; Core
provides an ephemeral, one-use, bounded loopback resource. Source credentials and
URLs never enter this plugin. TLS verification remains with the host's Source relay.

```sh
GOWORK=off go build -o dfmpd-metadata-file ./cmd/dfmpd-metadata-file
GOWORK=off go test -race ./...
```

The module pins published SDK `v0.0.0-20261230133754-df96cfdf902a` without a sibling replace.
The GitHub repository is public. stdin/stdout are connector-v2
RPC; stderr must never log resources or media contents. Plugin ID and executable
are `dfmpd-metadata-file`. Initialization settings are currently `{}`.

Capability: metadata v1 `inspect`. It evaluates basic, credits and chapters. The
original FLAC stream header supplies duration; Vorbis comments supply title,
artists, album, composer/performer/lyricist/conductor credits and CHAPTERnnn /
CHAPTERnnnNAME. Chapter sets remain one timeline, with ends inferred from the next
chapter or known original duration. It does not reconstruct missing lyrics or
identify an equivalent recording from titles. Embedded Artwork, CUESHEET blocks,
non-FLAC formats and fingerprinting are not implemented.

Limits: two concurrent inspections, eight seconds, a 16 MiB host prefix, 256
metadata blocks, 4 MiB comment block, 4096 comments, 128 chapters, 64 credits.
No audio frames are decoded. A header larger than the bound or an invalid timeline
fails explicitly; non-FLAC input returns unsupported. No external commands, proxy
or redirects are used by this process. Results never include the private URL.

```toml
[implementations.fileinfo]
kind = "connector"
executable = "/absolute/bin/dfmpd-metadata-file"
expected_name = "dfmpd-metadata-file"
[implementations.fileinfo.categories]
metadata = 1
[instances.file-info]
implementation = "fileinfo"
```

Activate file-info among `connectors` and set
`metadata_providers=["file-info"]` at the top of dfmpd.toml. Core prefers Source
information, fills missing fields from explicit providers, and keeps provenance.
Run `dfmpc chapters` or `dfmpc chapter 2` for the current track. The latter is
one-based and uses boot/generation guards against seeking a different track.

Navidrome supplies a separate source.inspect original-download endpoint; playback
Resolve is not used for metadata inspection. The initial live acceptance used the
authorized Free Stuff EP: 12 chapters were obtained independently of mpv. Tests
also cover empty, truncated, malformed and UTF-8 data. No credentials or lyrics
from the server are committed. See the license notice below.

Repository: https://github.com/dfmpd/dfmpd-metadata-file .

## License

DFMPD-authored software in this repository is licensed under the
GNU Affero General Public License, version 3 or (at your option) any later
version (`AGPL-3.0-or-later`). See [LICENSE](LICENSE) for the version 3 text.

Third-party software and materials retain their own licenses. Running an
external program does not relicense it under this repository's license.

New standalone documentation is intended to use
[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/) and must carry
an explicit license notice. This policy does not retroactively relicense
existing documentation; files without a separate notice retain this
repository's existing license. Source code and code examples remain under
`AGPL-3.0-or-later` unless explicitly stated otherwise.
