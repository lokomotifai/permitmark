# SQLite dependency license inventory

This is the reviewed runtime graph introduced by `modernc.org/sqlite` v1.56.0.
Versions are pinned in `go.mod`/`go.sum`; no module outside this graph was
authorized for WP-04.

| Module | Version | License |
| --- | --- | --- |
| `modernc.org/sqlite` | v1.56.0 | BSD-3-Clause (`modernc-sqlite.txt`) |
| `modernc.org/libc` | v1.74.4 | BSD-3-Clause (`modernc-libc.txt`) |
| `github.com/dustin/go-humanize` | v1.0.1 | MIT |
| `github.com/google/uuid` | v1.6.0 | BSD-3-Clause |
| `github.com/mattn/go-isatty` | v0.0.24 | MIT |
| `github.com/ncruces/go-strftime` | v1.0.0 | MIT |
| `github.com/remyoudompheng/bigfft` | v0.0.0-20230129092748-24d4a6f8daec | BSD-3-Clause |
| `golang.org/x/sys` | v0.47.0 | BSD-3-Clause |
| `modernc.org/mathutil` | v1.7.1 | BSD-3-Clause |
| `modernc.org/memory` | v1.11.0 | BSD-3-Clause |

The unmodified license text for every indirect module is distributed in its
module source archive and was inspected from the offline authorized module
cache. The applicable copyright notices are retained in those sources. The
MIT license text is already distributed in `LICENSES/yaml-v3.txt`; the
BSD-3-Clause terms are reproduced in `modernc-sqlite.txt` and
`modernc-libc.txt` with their respective copyright notices.
