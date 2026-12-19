# Third-Party Open-Source Notices

LumaPod is licensed under the **GNU General Public License v3.0 only (`GPL-3.0-only`)**. See [LICENSE](LICENSE) for the full license text and [NOTICE](NOTICE) for top-level copyright and modification notices.

This document lists all third-party open-source projects, runtime libraries, and build/packaging tools used or referenced by LumaPod, together with their authors, licenses, and required verbatim license notices.

---

## 1. Upstream Projects, Ported Code, and References

| Project | Author / Copyright Holder | License | Usage in LumaPod |
| --- | --- | --- | --- |
| [saundo](https://github.com/4202217/saundo) | `daikaiyu` (Copyright 2026 daikaiyu) | GPL-3.0-only | Upstream base for `core/` AirPlay 2 protocol and audio engine |
| [airplay2-sender-cpp](https://github.com/akustikrausch/airplay2-sender-cpp) | Andreas Wendorf (`akustikrausch`) | Apache-2.0 | Ported HomeKit TLV8, uncompressed ALAC frame layout, `core/engine/airplay/crypto/{aead,bplist,digest,kdf,keys,srp}.go`, and sender protocol sequence (`core/engine/airplay/sender/sender.go`) |
| [pyatv](https://github.com/postlund/pyatv) | Pierre Ståhl (`postlund`, Copyright (c) 2020) | MIT | Referenced for AirPlay 2 protocol details, SRP hashing conventions, AEAD nonce layout, NTP/RTP timestamp math, volume dBFS conversion, and macOS receiver profile |
| [AirFlash](https://github.com/Ding-Kyoma/AirFlash) | AirFlash contributors (`Ding-Kyoma`, Copyright (C) 2026) | GPL-3.0-or-later / Commercial (used under GPLv3) | Ported WASAPI shared-mode loopback capture (`core/engine/capture/capture_windows.go`) and AirPlay PTP wire profile / follower / sender master (`core/engine/airplay/ptp/ptp.go`, `master.go`) |
| [now-playing-service](https://github.com/Widdit/now-playing-service) | Widdit (Copyright (c) 2024 Widdit) | MIT | Referenced in `platforms/windows/media/` for Windows desktop music player client identification logic |
| [TaskbarLyrics](https://github.com/ANYNC/TaskbarLyrics) | 陈安阳 (`ANYNC`, Copyright (c) 2026 anync) | MIT | Referenced in `platforms/windows/media/` for Windows SMTC media session and track ID handling |

---

## 2. Go Dependencies

Shared across `core/go.mod`, `platforms/windows/go.mod`, `platforms/android-app/go.mod`, and `platforms/android-magisk-module/go.mod`:

### 2.1 Runtime Dependencies (Linked into Release Binaries)

| Module | Version | Author / Copyright Holder | License | Usage |
| --- | --- | --- | --- | --- |
| [github.com/ebitengine/purego](https://github.com/ebitengine/purego) | `v0.11.1` | The Ebitengine Authors | Apache-2.0 | CGO-free dynamic calls to macOS CoreAudio / Keychain / Objective-C (`darwin` builds only) |
| [github.com/hashicorp/mdns](https://github.com/hashicorp/mdns) | `v1.0.7` | HashiCorp / IBM Corp. (`Copyright IBM Corp. 2014, 2026`) | MIT | LAN mDNS device discovery |
| [github.com/miekg/dns](https://github.com/miekg/dns) | `v1.1.72` | Miek Gieben & The Go Authors | BSD-3-Clause | DNS/mDNS message encoding and unicast discovery queries |
| [golang.org/x/crypto](https://pkg.go.dev/golang.org/x/crypto) | `v0.49.0` | The Go Authors (Google LLC) | BSD-3-Clause | AirPlay 2 / HAP cryptography (`chacha20poly1305`, `curve25519`, `hkdf`) |
| [golang.org/x/image](https://pkg.go.dev/golang.org/x/image) | `v0.37.0` | The Go Authors (Google LLC) | BSD-3-Clause | Custom Sound Glow image decoding & resizing (`bmp`, `webp`, `draw`) |
| [golang.org/x/sys](https://pkg.go.dev/golang.org/x/sys) | `v0.42.0` | The Go Authors (Google LLC) | BSD-3-Clause | Windows Win32/registry APIs (`windows`, `windows/registry`) and Linux/macOS syscalls (`unix`) |
| [golang.org/x/net](https://pkg.go.dev/golang.org/x/net) | `v0.51.0` | The Go Authors (Google LLC) | BSD-3-Clause | Indirect runtime dependency via `hashicorp/mdns` and `miekg/dns` (`ipv4`, `ipv6`, `bpf`, `internal/socket`) |

### 2.2 Indirect Module-Graph Dependencies (Not Linked into Release Binaries)

| Module | Version | Author / Copyright Holder | License | Notes |
| --- | --- | --- | --- | --- |
| [golang.org/x/mod](https://pkg.go.dev/golang.org/x/mod) | `v0.31.0` | The Go Authors (Google LLC) | BSD-3-Clause | Transitive module-graph entry pulled by `miekg/dns` / `hashicorp/mdns` |
| [golang.org/x/sync](https://pkg.go.dev/golang.org/x/sync) | `v0.19.0` | The Go Authors (Google LLC) | BSD-3-Clause | Transitive module-graph entry pulled by `miekg/dns` / `hashicorp/mdns` |
| [golang.org/x/tools](https://pkg.go.dev/golang.org/x/tools) | `v0.40.0` | The Go Authors (Google LLC) | BSD-3-Clause | Transitive module-graph entry pulled by `miekg/dns` / `hashicorp/mdns` |

---

## 3. Android Dependencies (`platforms/android-app`)

### 3.1 Runtime Dependencies (Bundled in APK)

| Dependency | Version | Author / Copyright Holder | License | Usage |
| --- | --- | --- | --- | --- |
| `androidx.core:core-ktx` | `1.13.1` | The Android Open Source Project (Google LLC) | Apache-2.0 | Android compatibility APIs & Kotlin extensions |
| `androidx.lifecycle:lifecycle-runtime-ktx` | `2.8.6` | The Android Open Source Project (Google LLC) | Apache-2.0 | Lifecycle-aware coroutine scopes |
| `androidx.lifecycle:lifecycle-runtime-compose` | `2.8.6` | The Android Open Source Project (Google LLC) | Apache-2.0 | Lifecycle-aware Compose state collection |
| `androidx.activity:activity-compose` | `1.9.2` | The Android Open Source Project (Google LLC) | Apache-2.0 | Compose Activity integration, edge-to-edge, `BackHandler` |
| `androidx.compose:compose-bom` (`ui`, `ui-graphics`, `foundation`, `material3`, and transitive `material-icons-core`) | `2024.09.03` | The Android Open Source Project (Google LLC) | Apache-2.0 | Jetpack Compose declarative UI & Material Design 3 |
| `com.google.android.material:material` | `1.12.0` | Google LLC | Apache-2.0 | Material Design 3 XML themes & base resources |
| `org.jetbrains.kotlinx:kotlinx-coroutines-android` | `1.8.1` | JetBrains s.r.o. | Apache-2.0 | Android asynchronous coroutines & `StateFlow` |
| Kotlin Standard Library & Compose Runtime (via `org.jetbrains.kotlin.android` & `plugin.compose`) | `2.0.21` | JetBrains s.r.o. | Apache-2.0 | Kotlin language runtime & Compose compiler runtime |

### 3.2 Test-Only Dependencies (Not Bundled in APK)

| Dependency | Version | Author / Copyright Holder | License | Usage |
| --- | --- | --- | --- | --- |
| `junit:junit` | `4.13.2` | JUnit Team | EPL-1.0 | Unit testing (`testImplementation` only) |
| `org.hamcrest:hamcrest-core` | `1.3` | Hamcrest Contributors | BSD-3-Clause | Transitive test dependency of JUnit 4 (`testImplementation` only) |

---

## 4. Build Tools, Packaging Tools, and Target Runtime Frameworks

| Tool / Platform | Version | Author / Copyright Holder | License | Usage |
| --- | --- | --- | --- | --- |
| [go-winres](https://github.com/tc-hib/go-winres) | `v0.3.3` | Thomas Combeléran (`tc-hib`) | 0BSD | Embeds `lumapod.ico` as a Windows `.syso` resource in `scripts/build-windows.ps1` |
| [NSIS (Nullsoft Scriptable Install System)](https://nsis.sourceforge.io/) | `3.x` | Nullsoft & NSIS Contributors | zlib/libpng (core); LZMA module used by `lumapod.nsi` is CPL-1.0 | Optional Windows installer packaging (`LumaPod-Setup.exe`) |
| [Go](https://go.dev/) | `1.26+` | The Go Authors | BSD-3-Clause | Compiler toolchain and standard library |
| [Gradle](https://gradle.org/) & Android Gradle Plugin | `8.7+` / `8.5.2` | Gradle Inc. / Google LLC (AOSP) | Apache-2.0 | Android APK compilation and packaging |
| [Magisk](https://github.com/topjohnwu/Magisk) | `—` | John Wu (`topjohnwu`) | GPL-3.0 | Target Android system-module runtime platform for `platforms/android-magisk-module` |

---

## 5. Verbatim License Texts

### GNU General Public License, Version 3 (`GPL-3.0-only`)

Applies to LumaPod, `saundo`, `AirFlash` (used under the GPLv3 option), and `Magisk`.  
Full verbatim text: [LICENSE](LICENSE) (also copied in [core/LICENSE](core/LICENSE)).

---

### Apache License, Version 2.0 (`Apache-2.0`)

Applies to `airplay2-sender-cpp`, `github.com/ebitengine/purego`, AndroidX / Jetpack Compose, Material Components for Android, Kotlin / `kotlinx.coroutines`, Gradle, and Android Gradle Plugin.  
Full verbatim text: [core/LICENSES/Apache-2.0.txt](core/LICENSES/Apache-2.0.txt).

---

### MIT License — `github.com/hashicorp/mdns`

```text
Copyright IBM Corp. 2014, 2026

Permission is hereby granted, free of charge, to any person obtaining a copy of
this software and associated documentation files (the "Software"), to deal in
the Software without restriction, including without limitation the rights to
use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies of
the Software, and to permit persons to whom the Software is furnished to do so,
subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY, FITNESS
FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR
COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER
IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN
CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.
```

---

### MIT License — `pyatv`

Full file also preserved in [core/LICENSES/MIT-pyatv.txt](core/LICENSES/MIT-pyatv.txt).

```text
Copyright (c) 2020 Pierre Ståhl

Permission is hereby granted, free of charge, to any person obtaining a copy of
this software and associated documentation files (the "Software"), to deal in
the Software without restriction, including without limitation the rights to
use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies of
the Software, and to permit persons to whom the Software is furnished to do so,
subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY, FITNESS
FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR
COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER
IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN
CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.
```

---

### MIT License — `now-playing-service` & `TaskbarLyrics` (Design References)

```text
now-playing-service: Copyright (c) 2024 Widdit
TaskbarLyrics: Copyright (c) 2026 anync

Permission is hereby granted, free of charge, to any person obtaining a copy of
this software and associated documentation files (the "Software"), to deal in
the Software without restriction, including without limitation the rights to
use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies of
the Software, and to permit persons to whom the Software is furnished to do so,
subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY, FITNESS
FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR
COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER
IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN
CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.
```

---

### BSD 3-Clause License — `github.com/miekg/dns`

```text
BSD 3-Clause License

Copyright (c) 2009, The Go Authors. Extensions copyright (c) 2011, Miek Gieben.
All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are met:

1. Redistributions of source code must retain the above copyright notice, this
   list of conditions and the following disclaimer.

2. Redistributions in binary form must reproduce the above copyright notice,
   this list of conditions and the following disclaimer in the documentation
   and/or other materials provided with the distribution.

3. Neither the name of the copyright holder nor the names of its
   contributors may be used to endorse or promote products derived from
   this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS "AS IS"
AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE
IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR PURPOSE ARE
DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT HOLDER OR CONTRIBUTORS BE LIABLE
FOR ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL
DAMAGES (INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR
SERVICES; LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER
CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY,
OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
```

---

### BSD 3-Clause License — Go Standard Library & `golang.org/x/*`

Applies to `golang.org/x/crypto`, `golang.org/x/image`, `golang.org/x/sys`, `golang.org/x/net`, `golang.org/x/mod`, `golang.org/x/sync`, `golang.org/x/tools`, and the Go standard library.

```text
Copyright 2009 The Go Authors.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are
met:

   * Redistributions of source code must retain the above copyright
notice, this list of conditions and the following disclaimer.
   * Redistributions in binary form must reproduce the above
copyright notice, this list of conditions and the following disclaimer
in the documentation and/or other materials provided with the
distribution.
   * Neither the name of Google LLC nor the names of its
contributors may be used to endorse or promote products derived from
this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
```

---

### Zero-Clause BSD License (`0BSD`) — `github.com/tc-hib/go-winres`

```text
Copyright (c) 2021 Thomas Combeléran

Permission to use, copy, modify, and/or distribute this software for any
purpose with or without fee is hereby granted.

THE SOFTWARE IS PROVIDED "AS IS" AND THE AUTHOR DISCLAIMS ALL WARRANTIES WITH
REGARD TO THIS SOFTWARE INCLUDING ALL IMPLIED WARRANTIES OF MERCHANTABILITY
AND FITNESS. IN NO EVENT SHALL THE AUTHOR BE LIABLE FOR ANY SPECIAL, DIRECT,
INDIRECT, OR CONSEQUENTIAL DAMAGES OR ANY DAMAGES WHATSOEVER RESULTING FROM
LOSS OF USE, DATA OR PROFITS, WHETHER IN AN ACTION OF CONTRACT, NEGLIGENCE OR
OTHER TORTIOUS ACTION, ARISING OUT OF OR IN CONNECTION WITH THE USE OR
PERFORMANCE OF THIS SOFTWARE.
```
