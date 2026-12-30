# Third-party notices

EOS CLI is distributed under the EOS Non-Commercial License v1.1 in `LICENSE`.
This file lists third-party software that is actually shipped with the CLI
binary and the vendored EOS Core sidecar.

`third_party/eos-core-protocol/` is an internal protocol snapshot. It is not a
third-party notice.

Regenerate with:

```
python3 scripts/generate_third_party_notices.py --cargo-lock <eos-core Cargo.lock>
```

## Go modules linked into the CLI

These modules are the union of packages linked into `eos` / `eos.exe` for the
release targets linux/amd64, linux/arm64, darwin/amd64, darwin/arm64 and
windows/amd64. Direct `go.mod` requirements that are not imported by the CLI
binary are omitted.

| Name | Version | License | Copyright | Text |
|---|---|---|---|---|
| `charm.land/bubbles/v2` | `v2.2.1` | MIT | Copyright (c) 2020-2026 Charmbracelet, Inc. | [licenses/go/charm.land_bubbles_v2@v2.2.1.txt](licenses/go/charm.land_bubbles_v2@v2.2.1.txt) |
| `charm.land/bubbletea/v2` | `v2.0.9` | MIT | Copyright (c) 2020-2026 Charmbracelet, Inc. | [licenses/go/charm.land_bubbletea_v2@v2.0.9.txt](licenses/go/charm.land_bubbletea_v2@v2.0.9.txt) |
| `charm.land/lipgloss/v2` | `v2.0.6` | MIT | Copyright (c) 2021-2026 Charmbracelet, Inc. | [licenses/go/charm.land_lipgloss_v2@v2.0.6.txt](licenses/go/charm.land_lipgloss_v2@v2.0.6.txt) |
| `github.com/UserExistsError/conpty` | `v0.1.4` | MIT | Copyright (c) 2020 UserExistsError | [licenses/go/github.com_UserExistsError_conpty@v0.1.4.txt](licenses/go/github.com_UserExistsError_conpty@v0.1.4.txt) |
| `github.com/alecthomas/chroma/v2` | `v2.23.1` | MIT | Copyright (C) 2017 Alec Thomas | [licenses/go/github.com_alecthomas_chroma_v2@v2.23.1.txt](licenses/go/github.com_alecthomas_chroma_v2@v2.23.1.txt) |
| `github.com/atotto/clipboard` | `v0.1.4` | BSD | Copyright (c) 2013 Ato Araki. All rights reserved. | [licenses/go/github.com_atotto_clipboard@v0.1.4.txt](licenses/go/github.com_atotto_clipboard@v0.1.4.txt) |
| `github.com/aymanbagabas/go-osc52/v2` | `v2.0.1` | MIT | Copyright (c) 2022 Ayman Bagabas | [licenses/go/github.com_aymanbagabas_go-osc52_v2@v2.0.1.txt](licenses/go/github.com_aymanbagabas_go-osc52_v2@v2.0.1.txt) |
| `github.com/aymerick/douceur` | `v0.2.0` | MIT | Copyright (c) 2015 Aymerick JEHANNE | [licenses/go/github.com_aymerick_douceur@v0.2.0.txt](licenses/go/github.com_aymerick_douceur@v0.2.0.txt) |
| `github.com/charmbracelet/colorprofile` | `v0.4.3` | MIT | Copyright (c) 2020-2024 Charmbracelet, Inc | [licenses/go/github.com_charmbracelet_colorprofile@v0.4.3.txt](licenses/go/github.com_charmbracelet_colorprofile@v0.4.3.txt) |
| `github.com/charmbracelet/glamour` | `v0.10.0` | MIT | Copyright (c) 2019-2023 Charmbracelet, Inc | [licenses/go/github.com_charmbracelet_glamour@v0.10.0.txt](licenses/go/github.com_charmbracelet_glamour@v0.10.0.txt) |
| `github.com/charmbracelet/lipgloss` | `v1.1.1-0.20250404203927-76690c660834` | MIT | Copyright (c) 2021-2023 Charmbracelet, Inc | [licenses/go/github.com_charmbracelet_lipgloss@v1.1.1-0.20250404203927-76690c660834.txt](licenses/go/github.com_charmbracelet_lipgloss@v1.1.1-0.20250404203927-76690c660834.txt) |
| `github.com/charmbracelet/ultraviolet` | `v0.0.0-20260811164956-006e29f97886` | MIT | Copyright (c) 2025 Charmbracelet, Inc | [licenses/go/github.com_charmbracelet_ultraviolet@v0.0.0-20260811164956-006e29f97886.txt](licenses/go/github.com_charmbracelet_ultraviolet@v0.0.0-20260811164956-006e29f97886.txt) |
| `github.com/charmbracelet/x/ansi` | `v0.11.8` | MIT | Copyright (c) 2023 Charmbracelet, Inc. | [licenses/go/github.com_charmbracelet_x_ansi@v0.11.8.txt](licenses/go/github.com_charmbracelet_x_ansi@v0.11.8.txt) |
| `github.com/charmbracelet/x/cellbuf` | `v0.0.15` | MIT | Copyright (c) 2023 Charmbracelet, Inc. | [licenses/go/github.com_charmbracelet_x_cellbuf@v0.0.15.txt](licenses/go/github.com_charmbracelet_x_cellbuf@v0.0.15.txt) |
| `github.com/charmbracelet/x/exp/slice` | `v0.0.0-20250327172914-2fdc97757edf` | MIT | Copyright (c) 2023 Charmbracelet, Inc. | [licenses/go/github.com_charmbracelet_x_exp_slice@v0.0.0-20250327172914-2fdc97757edf.txt](licenses/go/github.com_charmbracelet_x_exp_slice@v0.0.0-20250327172914-2fdc97757edf.txt) |
| `github.com/charmbracelet/x/term` | `v0.2.2` | MIT | Copyright (c) 2023 Charmbracelet, Inc. | [licenses/go/github.com_charmbracelet_x_term@v0.2.2.txt](licenses/go/github.com_charmbracelet_x_term@v0.2.2.txt) |
| `github.com/charmbracelet/x/termios` | `v0.1.1` | MIT | Copyright (c) 2023 Charmbracelet, Inc. | [licenses/go/github.com_charmbracelet_x_termios@v0.1.1.txt](licenses/go/github.com_charmbracelet_x_termios@v0.1.1.txt) |
| `github.com/charmbracelet/x/windows` | `v0.2.2` | MIT | Copyright (c) 2023 Charmbracelet, Inc. | [licenses/go/github.com_charmbracelet_x_windows@v0.2.2.txt](licenses/go/github.com_charmbracelet_x_windows@v0.2.2.txt) |
| `github.com/clipperhouse/displaywidth` | `v0.11.0` | MIT | Copyright (c) 2025 Matt Sherman | [licenses/go/github.com_clipperhouse_displaywidth@v0.11.0.txt](licenses/go/github.com_clipperhouse_displaywidth@v0.11.0.txt) |
| `github.com/clipperhouse/uax29/v2` | `v2.7.0` | MIT | Copyright (c) 2020 Matt Sherman | [licenses/go/github.com_clipperhouse_uax29_v2@v2.7.0.txt](licenses/go/github.com_clipperhouse_uax29_v2@v2.7.0.txt) |
| `github.com/coder/websocket` | `v1.8.14` | see license text | Copyright (c) 2025 Coder | [licenses/go/github.com_coder_websocket@v1.8.14.txt](licenses/go/github.com_coder_websocket@v1.8.14.txt) |
| `github.com/coreos/go-oidc/v3` | `v3.21.0` | Apache-2.0 | copyright notice that is included in or attached to the work | [licenses/go/github.com_coreos_go-oidc_v3@v3.21.0.txt](licenses/go/github.com_coreos_go-oidc_v3@v3.21.0.txt) |
| `github.com/creack/pty` | `v1.1.24` | MIT | Copyright (c) 2011 Keith Rarick | [licenses/go/github.com_creack_pty@v1.1.24.txt](licenses/go/github.com_creack_pty@v1.1.24.txt) |
| `github.com/dlclark/regexp2` | `v1.11.5` | MIT | Copyright (c) Doug Clark | [licenses/go/github.com_dlclark_regexp2@v1.11.5.txt](licenses/go/github.com_dlclark_regexp2@v1.11.5.txt) |
| `github.com/fsnotify/fsnotify` | `v1.10.1` | BSD | Copyright © 2012 The Go Authors. All rights reserved. | [licenses/go/github.com_fsnotify_fsnotify@v1.10.1.txt](licenses/go/github.com_fsnotify_fsnotify@v1.10.1.txt) |
| `github.com/go-jose/go-jose/v4` | `v4.1.4` | Apache-2.0 / BSD | copyright notice that is included in or attached to the work | [licenses/go/github.com_go-jose_go-jose_v4@v4.1.4.txt](licenses/go/github.com_go-jose_go-jose_v4@v4.1.4.txt) |
| `github.com/go-pdf/fpdf` | `v0.9.0` | MIT | Copyright (c) 2021 The Go-PDF authors | [licenses/go/github.com_go-pdf_fpdf@v0.9.0.txt](licenses/go/github.com_go-pdf_fpdf@v0.9.0.txt) |
| `github.com/google/jsonschema-go` | `v0.4.2` | MIT | Copyright (c) 2025 JSON Schema Go Project Authors | [licenses/go/github.com_google_jsonschema-go@v0.4.2.txt](licenses/go/github.com_google_jsonschema-go@v0.4.2.txt) |
| `github.com/google/uuid` | `v1.6.0` | BSD | Copyright (c) 2009,2014 Google Inc. All rights reserved. | [licenses/go/github.com_google_uuid@v1.6.0.txt](licenses/go/github.com_google_uuid@v1.6.0.txt) |
| `github.com/gorilla/css` | `v1.0.1` | BSD | Copyright (c) 2023 The Gorilla Authors. All rights reserved. | [licenses/go/github.com_gorilla_css@v1.0.1.txt](licenses/go/github.com_gorilla_css@v1.0.1.txt) |
| `github.com/inconshreveable/mousetrap` | `v1.1.0` | Apache-2.0 | copyright notice that is included in or attached to the work | [licenses/go/github.com_inconshreveable_mousetrap@v1.1.0.txt](licenses/go/github.com_inconshreveable_mousetrap@v1.1.0.txt) |
| `github.com/ledongthuc/pdf` | `v0.0.0-20250511090121-5959a4027728` | BSD | Copyright (c) 2009 The Go Authors. All rights reserved. | [licenses/go/github.com_ledongthuc_pdf@v0.0.0-20250511090121-5959a4027728.txt](licenses/go/github.com_ledongthuc_pdf@v0.0.0-20250511090121-5959a4027728.txt) |
| `github.com/lucasb-eyer/go-colorful` | `v1.4.1` | MIT | Copyright (c) 2013 Lucas Beyer | [licenses/go/github.com_lucasb-eyer_go-colorful@v1.4.1.txt](licenses/go/github.com_lucasb-eyer_go-colorful@v1.4.1.txt) |
| `github.com/mark3labs/mcp-go` | `v0.57.0` | MIT | Copyright (c) 2024 Anthropic, PBC | [licenses/go/github.com_mark3labs_mcp-go@v0.57.0.txt](licenses/go/github.com_mark3labs_mcp-go@v0.57.0.txt) |
| `github.com/mattn/go-isatty` | `v0.0.20` | MIT | Copyright (c) Yasuhiro MATSUMOTO <mattn.jp@gmail.com> | [licenses/go/github.com_mattn_go-isatty@v0.0.20.txt](licenses/go/github.com_mattn_go-isatty@v0.0.20.txt) |
| `github.com/mattn/go-runewidth` | `v0.0.27` | MIT | Copyright (c) 2016 Yasuhiro Matsumoto | [licenses/go/github.com_mattn_go-runewidth@v0.0.27.txt](licenses/go/github.com_mattn_go-runewidth@v0.0.27.txt) |
| `github.com/microcosm-cc/bluemonday` | `v1.0.27` | BSD | Copyright (c) 2014, David Kitchen <david@buro9.com> | [licenses/go/github.com_microcosm-cc_bluemonday@v1.0.27.txt](licenses/go/github.com_microcosm-cc_bluemonday@v1.0.27.txt) |
| `github.com/muesli/cancelreader` | `v0.2.2` | MIT | Copyright (c) 2022 Erik Geiser and Christian Muehlhaeuser | [licenses/go/github.com_muesli_cancelreader@v0.2.2.txt](licenses/go/github.com_muesli_cancelreader@v0.2.2.txt) |
| `github.com/muesli/reflow` | `v0.3.0` | MIT | Copyright (c) 2019 Christian Muehlhaeuser | [licenses/go/github.com_muesli_reflow@v0.3.0.txt](licenses/go/github.com_muesli_reflow@v0.3.0.txt) |
| `github.com/muesli/termenv` | `v0.16.0` | MIT | Copyright (c) 2019 Christian Muehlhaeuser | [licenses/go/github.com_muesli_termenv@v0.16.0.txt](licenses/go/github.com_muesli_termenv@v0.16.0.txt) |
| `github.com/richardlehane/mscfb` | `v1.0.6` | Apache-2.0 | copyright notice that is included in or attached to the work | [licenses/go/github.com_richardlehane_mscfb@v1.0.6.txt](licenses/go/github.com_richardlehane_mscfb@v1.0.6.txt) |
| `github.com/richardlehane/msoleps` | `v1.0.6` | Apache-2.0 | copyright notice that is included in or attached to the work | [licenses/go/github.com_richardlehane_msoleps@v1.0.6.txt](licenses/go/github.com_richardlehane_msoleps@v1.0.6.txt) |
| `github.com/rivo/uniseg` | `v0.4.7` | MIT | Copyright (c) 2019 Oliver Kuederle | [licenses/go/github.com_rivo_uniseg@v0.4.7.txt](licenses/go/github.com_rivo_uniseg@v0.4.7.txt) |
| `github.com/robfig/cron/v3` | `v3.0.1` | MIT | Copyright (C) 2012 Rob Figueiredo | [licenses/go/github.com_robfig_cron_v3@v3.0.1.txt](licenses/go/github.com_robfig_cron_v3@v3.0.1.txt) |
| `github.com/sahilm/fuzzy` | `v0.1.3` | MIT | Copyright (c) 2017 Sahil Muthoo | [licenses/go/github.com_sahilm_fuzzy@v0.1.3.txt](licenses/go/github.com_sahilm_fuzzy@v0.1.3.txt) |
| `github.com/santhosh-tekuri/jsonschema/v6` | `v6.0.2` | Apache-2.0 | copyright notice that is included in or attached to the work | [licenses/go/github.com_santhosh-tekuri_jsonschema_v6@v6.0.2.txt](licenses/go/github.com_santhosh-tekuri_jsonschema_v6@v6.0.2.txt) |
| `github.com/spf13/cast` | `v1.7.1` | MIT | Copyright (c) 2014 Steve Francia | [licenses/go/github.com_spf13_cast@v1.7.1.txt](licenses/go/github.com_spf13_cast@v1.7.1.txt) |
| `github.com/spf13/cobra` | `v1.8.0` | Apache-2.0 | copyright notice that is included in or attached to the work | [licenses/go/github.com_spf13_cobra@v1.8.0.txt](licenses/go/github.com_spf13_cobra@v1.8.0.txt) |
| `github.com/spf13/pflag` | `v1.0.5` | BSD | Copyright (c) 2012 Alex Ogier. All rights reserved. | [licenses/go/github.com_spf13_pflag@v1.0.5.txt](licenses/go/github.com_spf13_pflag@v1.0.5.txt) |
| `github.com/tiendc/go-deepcopy` | `v1.7.2` | MIT | Copyright (c) 2023 tiendc | [licenses/go/github.com_tiendc_go-deepcopy@v1.7.2.txt](licenses/go/github.com_tiendc_go-deepcopy@v1.7.2.txt) |
| `github.com/xo/terminfo` | `v0.0.0-20220910002029-abceb7e1c41e` | MIT | Copyright (c) 2016 Anmol Sethi | [licenses/go/github.com_xo_terminfo@v0.0.0-20220910002029-abceb7e1c41e.txt](licenses/go/github.com_xo_terminfo@v0.0.0-20220910002029-abceb7e1c41e.txt) |
| `github.com/xuri/efp` | `v0.0.1` | BSD | Copyright (c) 2017 - 2025 Ri Xu All rights reserved. | [licenses/go/github.com_xuri_efp@v0.0.1.txt](licenses/go/github.com_xuri_efp@v0.0.1.txt) |
| `github.com/xuri/excelize/v2` | `v2.10.1` | BSD | Copyright (c) 2016-2026 The excelize Authors. | [licenses/go/github.com_xuri_excelize_v2@v2.10.1.txt](licenses/go/github.com_xuri_excelize_v2@v2.10.1.txt) |
| `github.com/xuri/nfp` | `v0.0.2-0.20250530014748-2ddeb826f9a9` | BSD | Copyright (c) 2022-2025 Ri Xu All rights reserved. | [licenses/go/github.com_xuri_nfp@v0.0.2-0.20250530014748-2ddeb826f9a9.txt](licenses/go/github.com_xuri_nfp@v0.0.2-0.20250530014748-2ddeb826f9a9.txt) |
| `github.com/yosida95/uritemplate/v3` | `v3.0.2` | BSD | Copyright (C) 2016, Kohei YOSHIDA <https://yosida95.com/>. All rights reserved. | [licenses/go/github.com_yosida95_uritemplate_v3@v3.0.2.txt](licenses/go/github.com_yosida95_uritemplate_v3@v3.0.2.txt) |
| `github.com/yuin/goldmark` | `v1.7.8` | MIT | Copyright (c) 2019 Yusuke Inuzuka | [licenses/go/github.com_yuin_goldmark@v1.7.8.txt](licenses/go/github.com_yuin_goldmark@v1.7.8.txt) |
| `github.com/yuin/goldmark-emoji` | `v1.0.5` | MIT | Copyright (c) 2020 Yusuke Inuzuka | [licenses/go/github.com_yuin_goldmark-emoji@v1.0.5.txt](licenses/go/github.com_yuin_goldmark-emoji@v1.0.5.txt) |
| `golang.design/x/clipboard` | `v0.7.1` | MIT | Copyright (c) 2021 Changkun Ou <contact@changkun.de> | [licenses/go/golang.design_x_clipboard@v0.7.1.txt](licenses/go/golang.design_x_clipboard@v0.7.1.txt) |
| `golang.org/x/crypto` | `v0.48.0` | BSD | Copyright 2009 The Go Authors. | [licenses/go/golang.org_x_crypto@v0.48.0.txt](licenses/go/golang.org_x_crypto@v0.48.0.txt) |
| `golang.org/x/image` | `v0.28.0` | BSD | Copyright 2009 The Go Authors. | [licenses/go/golang.org_x_image@v0.28.0.txt](licenses/go/golang.org_x_image@v0.28.0.txt) |
| `golang.org/x/net` | `v0.50.0` | BSD | Copyright 2009 The Go Authors. | [licenses/go/golang.org_x_net@v0.50.0.txt](licenses/go/golang.org_x_net@v0.50.0.txt) |
| `golang.org/x/oauth2` | `v0.36.0` | BSD | Copyright 2009 The Go Authors. | [licenses/go/golang.org_x_oauth2@v0.36.0.txt](licenses/go/golang.org_x_oauth2@v0.36.0.txt) |
| `golang.org/x/sync` | `v0.22.0` | BSD | Copyright 2009 The Go Authors. | [licenses/go/golang.org_x_sync@v0.22.0.txt](licenses/go/golang.org_x_sync@v0.22.0.txt) |
| `golang.org/x/sys` | `v0.47.0` | BSD | Copyright 2009 The Go Authors. | [licenses/go/golang.org_x_sys@v0.47.0.txt](licenses/go/golang.org_x_sys@v0.47.0.txt) |
| `golang.org/x/term` | `v0.40.0` | BSD | Copyright 2009 The Go Authors. | [licenses/go/golang.org_x_term@v0.40.0.txt](licenses/go/golang.org_x_term@v0.40.0.txt) |
| `golang.org/x/text` | `v0.34.0` | BSD | Copyright 2009 The Go Authors. | [licenses/go/golang.org_x_text@v0.34.0.txt](licenses/go/golang.org_x_text@v0.34.0.txt) |
| `gopkg.in/natefinch/lumberjack.v2` | `v2.2.1` | MIT | Copyright (c) 2014 Nate Finch | [licenses/go/gopkg.in_natefinch_lumberjack.v2@v2.2.1.txt](licenses/go/gopkg.in_natefinch_lumberjack.v2@v2.2.1.txt) |

## EOS Core sidecar

Release archives and the Windows installer ship a signed `eos-core` sidecar
built from `eosaios/eos-core-rs` commit `a11be267b990d500d8f18ca599fb7640ab2a0b11`. The sidecar itself
is EOS software under `LICENSE`. The crates below are the crates.io packages
recorded in that commit's `Cargo.lock`. Workspace path crates owned by EOS are
omitted.

| Name | Version | License | Copyright | Text |
|---|---|---|---|---|
| `addr2line` | `0.26.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/addr2line-0.26.1.txt](licenses/sidecar/addr2line-0.26.1.txt) |
| `adler2` | `2.0.1` | Apache-2.0 / MIT | Copyright (C) Jonas Schievink <jonasschievink@gmail.com> | [licenses/sidecar/adler2-2.0.1.txt](licenses/sidecar/adler2-2.0.1.txt) |
| `adobe-cmap-parser` | `0.4.1` | MIT | Copyright (c) <year> <copyright holders> | [licenses/sidecar/adobe-cmap-parser-0.4.1.txt](licenses/sidecar/adobe-cmap-parser-0.4.1.txt) |
| `aead` | `0.5.2` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/aead-0.5.2.txt](licenses/sidecar/aead-0.5.2.txt) |
| `aes` | `0.8.4` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/aes-0.8.4.txt](licenses/sidecar/aes-0.8.4.txt) |
| `aes-gcm` | `0.10.3` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/aes-gcm-0.10.3.txt](licenses/sidecar/aes-gcm-0.10.3.txt) |
| `ahash` | `0.8.12` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/ahash-0.8.12.txt](licenses/sidecar/ahash-0.8.12.txt) |
| `aho-corasick` | `1.1.4` | MIT / Unlicense | Copyright (c) 2015 Andrew Gallant | [licenses/sidecar/aho-corasick-1.1.4.txt](licenses/sidecar/aho-corasick-1.1.4.txt) |
| `allocator-api2` | `0.2.21` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/allocator-api2-0.2.21.txt](licenses/sidecar/allocator-api2-0.2.21.txt) |
| `anes` | `0.1.6` | Apache-2.0 / MIT | Copyright (c) <year> <copyright holders> | [licenses/sidecar/anes-0.1.6.txt](licenses/sidecar/anes-0.1.6.txt) |
| `annotate-snippets` | `0.11.5` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/annotate-snippets-0.11.5.txt](licenses/sidecar/annotate-snippets-0.11.5.txt) |
| `anstyle` | `1.0.14` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/anstyle-1.0.14.txt](licenses/sidecar/anstyle-1.0.14.txt) |
| `anyhow` | `1.0.102` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/anyhow-1.0.102.txt](licenses/sidecar/anyhow-1.0.102.txt) |
| `apple-native-keyring-store` | `1.0.2` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/apple-native-keyring-store-1.0.2.txt](licenses/sidecar/apple-native-keyring-store-1.0.2.txt) |
| `arbitrary` | `1.4.2` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/arbitrary-1.4.2.txt](licenses/sidecar/arbitrary-1.4.2.txt) |
| `async-broadcast` | `0.7.2` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/async-broadcast-0.7.2.txt](licenses/sidecar/async-broadcast-0.7.2.txt) |
| `async-channel` | `2.5.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/async-channel-2.5.0.txt](licenses/sidecar/async-channel-2.5.0.txt) |
| `async-compression` | `0.4.54` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/async-compression-0.4.54.txt](licenses/sidecar/async-compression-0.4.54.txt) |
| `async-executor` | `1.14.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/async-executor-1.14.0.txt](licenses/sidecar/async-executor-1.14.0.txt) |
| `async-io` | `2.6.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/async-io-2.6.0.txt](licenses/sidecar/async-io-2.6.0.txt) |
| `async-lock` | `3.4.2` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/async-lock-3.4.2.txt](licenses/sidecar/async-lock-3.4.2.txt) |
| `async-process` | `2.5.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/async-process-2.5.0.txt](licenses/sidecar/async-process-2.5.0.txt) |
| `async-recursion` | `1.1.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/async-recursion-1.1.1.txt](licenses/sidecar/async-recursion-1.1.1.txt) |
| `async-signal` | `0.2.14` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/async-signal-0.2.14.txt](licenses/sidecar/async-signal-0.2.14.txt) |
| `async-stream` | `0.3.6` | MIT | Copyright (c) 2019 Carl Lerche | [licenses/sidecar/async-stream-0.3.6.txt](licenses/sidecar/async-stream-0.3.6.txt) |
| `async-stream-impl` | `0.3.6` | MIT | Copyright (c) 2019 Carl Lerche | [licenses/sidecar/async-stream-impl-0.3.6.txt](licenses/sidecar/async-stream-impl-0.3.6.txt) |
| `async-task` | `4.7.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/async-task-4.7.1.txt](licenses/sidecar/async-task-4.7.1.txt) |
| `async-trait` | `0.1.91` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/async-trait-0.1.91.txt](licenses/sidecar/async-trait-0.1.91.txt) |
| `atomic-waker` | `1.1.2` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/atomic-waker-1.1.2.txt](licenses/sidecar/atomic-waker-1.1.2.txt) |
| `auto_generate_cdp` | `0.4.6` | GPL | Copyright (C) 2007 Free Software Foundation, Inc. <https://fsf.org/> | [licenses/sidecar/auto_generate_cdp-0.4.6.txt](licenses/sidecar/auto_generate_cdp-0.4.6.txt) |
| `autocfg` | `1.5.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/autocfg-1.5.1.txt](licenses/sidecar/autocfg-1.5.1.txt) |
| `aws-lc-rs` | `1.19.0` | Apache-2.0 / ISC | copyright notice that is included in or attached to the work | [licenses/sidecar/aws-lc-rs-1.19.0.txt](licenses/sidecar/aws-lc-rs-1.19.0.txt) |
| `aws-lc-sys` | `0.47.0` | Apache-2.0 / MIT / BSD / ISC / GPL | Copyright Amazon.com, Inc. or its affiliates. All Rights Reserved. | [licenses/sidecar/aws-lc-sys-0.47.0.txt](licenses/sidecar/aws-lc-sys-0.47.0.txt) |
| `base64` | `0.21.7` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/base64-0.21.7.txt](licenses/sidecar/base64-0.21.7.txt) |
| `base64` | `0.22.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/base64-0.22.1.txt](licenses/sidecar/base64-0.22.1.txt) |
| `bindgen` | `0.72.1` | BSD | Copyright (c) 2013, Jyun-Yan You | [licenses/sidecar/bindgen-0.72.1.txt](licenses/sidecar/bindgen-0.72.1.txt) |
| `bit-set` | `0.5.3` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/bit-set-0.5.3.txt](licenses/sidecar/bit-set-0.5.3.txt) |
| `bit-set` | `0.8.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/bit-set-0.8.0.txt](licenses/sidecar/bit-set-0.8.0.txt) |
| `bit-vec` | `0.6.3` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/bit-vec-0.6.3.txt](licenses/sidecar/bit-vec-0.6.3.txt) |
| `bit-vec` | `0.8.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/bit-vec-0.8.0.txt](licenses/sidecar/bit-vec-0.8.0.txt) |
| `bitflags` | `1.3.2` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/bitflags-1.3.2.txt](licenses/sidecar/bitflags-1.3.2.txt) |
| `bitflags` | `2.11.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/bitflags-2.11.1.txt](licenses/sidecar/bitflags-2.11.1.txt) |
| `block-buffer` | `0.10.4` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/block-buffer-0.10.4.txt](licenses/sidecar/block-buffer-0.10.4.txt) |
| `block-padding` | `0.3.3` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/block-padding-0.3.3.txt](licenses/sidecar/block-padding-0.3.3.txt) |
| `block2` | `0.6.2` | MIT | Copyright (c) <year> <copyright holders> | [licenses/sidecar/block2-0.6.2.txt](licenses/sidecar/block2-0.6.2.txt) |
| `blocking` | `1.6.2` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/blocking-1.6.2.txt](licenses/sidecar/blocking-1.6.2.txt) |
| `borrow-or-share` | `0.2.4` | MIT | Copyright 2024 Scallop Ye | [licenses/sidecar/borrow-or-share-0.2.4.txt](licenses/sidecar/borrow-or-share-0.2.4.txt) |
| `bstr` | `1.12.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/bstr-1.12.1.txt](licenses/sidecar/bstr-1.12.1.txt) |
| `bumpalo` | `3.20.3` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/bumpalo-3.20.3.txt](licenses/sidecar/bumpalo-3.20.3.txt) |
| `bytecount` | `0.6.9` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/bytecount-0.6.9.txt](licenses/sidecar/bytecount-0.6.9.txt) |
| `bytemuck` | `1.25.2` | Apache-2.0 / MIT | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/bytemuck-1.25.2.txt](licenses/sidecar/bytemuck-1.25.2.txt) |
| `bytemuck_derive` | `1.12.0` | Apache-2.0 / MIT | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/bytemuck_derive-1.12.0.txt](licenses/sidecar/bytemuck_derive-1.12.0.txt) |
| `byteorder` | `1.5.0` | MIT / Unlicense | Copyright (c) 2015 Andrew Gallant | [licenses/sidecar/byteorder-1.5.0.txt](licenses/sidecar/byteorder-1.5.0.txt) |
| `byteorder-lite` | `0.1.0` | MIT / Unlicense | Copyright (c) 2015 Andrew Gallant | [licenses/sidecar/byteorder-lite-0.1.0.txt](licenses/sidecar/byteorder-lite-0.1.0.txt) |
| `bytes` | `1.12.0` | MIT | Copyright (c) 2018 Carl Lerche | [licenses/sidecar/bytes-1.12.0.txt](licenses/sidecar/bytes-1.12.0.txt) |
| `bzip2` | `0.5.2` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/bzip2-0.5.2.txt](licenses/sidecar/bzip2-0.5.2.txt) |
| `bzip2-sys` | `0.1.13+1.0.8` | Apache-2.0 / MIT / BSD | copyright notice that is included in or attached to the work | [licenses/sidecar/bzip2-sys-0.1.13+1.0.8.txt](licenses/sidecar/bzip2-sys-0.1.13+1.0.8.txt) |
| `calamine` | `0.26.1` | MIT | Copyright (c) 2016 Johann Tuffe | [licenses/sidecar/calamine-0.26.1.txt](licenses/sidecar/calamine-0.26.1.txt) |
| `cast` | `0.3.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/cast-0.3.0.txt](licenses/sidecar/cast-0.3.0.txt) |
| `cbc` | `0.1.2` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/cbc-0.1.2.txt](licenses/sidecar/cbc-0.1.2.txt) |
| `cc` | `1.2.62` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/cc-1.2.62.txt](licenses/sidecar/cc-1.2.62.txt) |
| `cexpr` | `0.6.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/cexpr-0.6.0.txt](licenses/sidecar/cexpr-0.6.0.txt) |
| `cfg-expr` | `0.20.8` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/cfg-expr-0.20.8.txt](licenses/sidecar/cfg-expr-0.20.8.txt) |
| `cfg-if` | `1.0.4` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/cfg-if-1.0.4.txt](licenses/sidecar/cfg-if-1.0.4.txt) |
| `cfg_aliases` | `0.2.2` | MIT | Copyright (c) 2020 Katharos Technology | [licenses/sidecar/cfg_aliases-0.2.2.txt](licenses/sidecar/cfg_aliases-0.2.2.txt) |
| `chacha20` | `0.10.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/chacha20-0.10.1.txt](licenses/sidecar/chacha20-0.10.1.txt) |
| `ciborium` | `0.2.2` | Apache-2.0 | copyright notice that is included in or attached to the work | [licenses/sidecar/ciborium-0.2.2.txt](licenses/sidecar/ciborium-0.2.2.txt) |
| `ciborium-io` | `0.2.2` | Apache-2.0 | copyright notice that is included in or attached to the work | [licenses/sidecar/ciborium-io-0.2.2.txt](licenses/sidecar/ciborium-io-0.2.2.txt) |
| `ciborium-ll` | `0.2.2` | Apache-2.0 | copyright notice that is included in or attached to the work | [licenses/sidecar/ciborium-ll-0.2.2.txt](licenses/sidecar/ciborium-ll-0.2.2.txt) |
| `cipher` | `0.4.4` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/cipher-0.4.4.txt](licenses/sidecar/cipher-0.4.4.txt) |
| `clang-sys` | `1.9.1` | Apache-2.0 | copyright notice that is included in or attached to the work | [licenses/sidecar/clang-sys-1.9.1.txt](licenses/sidecar/clang-sys-1.9.1.txt) |
| `clap` | `4.6.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/clap-4.6.1.txt](licenses/sidecar/clap-4.6.1.txt) |
| `clap_builder` | `4.6.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/clap_builder-4.6.0.txt](licenses/sidecar/clap_builder-4.6.0.txt) |
| `clap_lex` | `1.1.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/clap_lex-1.1.0.txt](licenses/sidecar/clap_lex-1.1.0.txt) |
| `cmake` | `0.1.58` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/cmake-0.1.58.txt](licenses/sidecar/cmake-0.1.58.txt) |
| `cobs` | `0.3.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/cobs-0.3.0.txt](licenses/sidecar/cobs-0.3.0.txt) |
| `codepage` | `0.1.2` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/codepage-0.1.2.txt](licenses/sidecar/codepage-0.1.2.txt) |
| `compression-codecs` | `0.4.49` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/compression-codecs-0.4.49.txt](licenses/sidecar/compression-codecs-0.4.49.txt) |
| `compression-core` | `0.4.34` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/compression-core-0.4.34.txt](licenses/sidecar/compression-core-0.4.34.txt) |
| `concurrent-queue` | `2.5.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/concurrent-queue-2.5.0.txt](licenses/sidecar/concurrent-queue-2.5.0.txt) |
| `constant_time_eq` | `0.3.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/constant_time_eq-0.3.1.txt](licenses/sidecar/constant_time_eq-0.3.1.txt) |
| `convert_case` | `0.8.0` | MIT | Copyright (c) 2025 rutrum | [licenses/sidecar/convert_case-0.8.0.txt](licenses/sidecar/convert_case-0.8.0.txt) |
| `cookie-factory` | `0.3.3` | MIT | Copyright (c) <year> <copyright holders> | [licenses/sidecar/cookie-factory-0.3.3.txt](licenses/sidecar/cookie-factory-0.3.3.txt) |
| `core-foundation` | `0.10.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/core-foundation-0.10.1.txt](licenses/sidecar/core-foundation-0.10.1.txt) |
| `core-foundation` | `0.9.4` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/core-foundation-0.9.4.txt](licenses/sidecar/core-foundation-0.9.4.txt) |
| `core-foundation-sys` | `0.8.7` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/core-foundation-sys-0.8.7.txt](licenses/sidecar/core-foundation-sys-0.8.7.txt) |
| `cpp_demangle` | `0.4.5` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/cpp_demangle-0.4.5.txt](licenses/sidecar/cpp_demangle-0.4.5.txt) |
| `cpufeatures` | `0.2.17` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/cpufeatures-0.2.17.txt](licenses/sidecar/cpufeatures-0.2.17.txt) |
| `cpufeatures` | `0.3.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/cpufeatures-0.3.0.txt](licenses/sidecar/cpufeatures-0.3.0.txt) |
| `cranelift-assembler-x64` | `0.132.3` | Apache-2.0 | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/cranelift-assembler-x64-0.132.3.txt](licenses/sidecar/cranelift-assembler-x64-0.132.3.txt) |
| `cranelift-assembler-x64-meta` | `0.132.3` | Apache-2.0 | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/cranelift-assembler-x64-meta-0.132.3.txt](licenses/sidecar/cranelift-assembler-x64-meta-0.132.3.txt) |
| `cranelift-bforest` | `0.132.3` | Apache-2.0 | copyright notice that is included in or attached to the work | [licenses/sidecar/cranelift-bforest-0.132.3.txt](licenses/sidecar/cranelift-bforest-0.132.3.txt) |
| `cranelift-bitset` | `0.132.3` | Apache-2.0 | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/cranelift-bitset-0.132.3.txt](licenses/sidecar/cranelift-bitset-0.132.3.txt) |
| `cranelift-codegen` | `0.132.3` | Apache-2.0 | copyright notice that is included in or attached to the work | [licenses/sidecar/cranelift-codegen-0.132.3.txt](licenses/sidecar/cranelift-codegen-0.132.3.txt) |
| `cranelift-codegen-meta` | `0.132.3` | Apache-2.0 | copyright notice that is included in or attached to the work | [licenses/sidecar/cranelift-codegen-meta-0.132.3.txt](licenses/sidecar/cranelift-codegen-meta-0.132.3.txt) |
| `cranelift-codegen-shared` | `0.132.3` | Apache-2.0 | copyright notice that is included in or attached to the work | [licenses/sidecar/cranelift-codegen-shared-0.132.3.txt](licenses/sidecar/cranelift-codegen-shared-0.132.3.txt) |
| `cranelift-control` | `0.132.3` | Apache-2.0 | copyright notice that is included in or attached to the work | [licenses/sidecar/cranelift-control-0.132.3.txt](licenses/sidecar/cranelift-control-0.132.3.txt) |
| `cranelift-entity` | `0.132.3` | Apache-2.0 | copyright notice that is included in or attached to the work | [licenses/sidecar/cranelift-entity-0.132.3.txt](licenses/sidecar/cranelift-entity-0.132.3.txt) |
| `cranelift-frontend` | `0.132.3` | Apache-2.0 | copyright notice that is included in or attached to the work | [licenses/sidecar/cranelift-frontend-0.132.3.txt](licenses/sidecar/cranelift-frontend-0.132.3.txt) |
| `cranelift-isle` | `0.132.3` | Apache-2.0 | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/cranelift-isle-0.132.3.txt](licenses/sidecar/cranelift-isle-0.132.3.txt) |
| `cranelift-native` | `0.132.3` | Apache-2.0 | copyright notice that is included in or attached to the work | [licenses/sidecar/cranelift-native-0.132.3.txt](licenses/sidecar/cranelift-native-0.132.3.txt) |
| `cranelift-srcgen` | `0.132.3` | Apache-2.0 | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/cranelift-srcgen-0.132.3.txt](licenses/sidecar/cranelift-srcgen-0.132.3.txt) |
| `crc` | `3.4.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/crc-3.4.0.txt](licenses/sidecar/crc-3.4.0.txt) |
| `crc-catalog` | `2.5.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/crc-catalog-2.5.0.txt](licenses/sidecar/crc-catalog-2.5.0.txt) |
| `crc32fast` | `1.5.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/crc32fast-1.5.0.txt](licenses/sidecar/crc32fast-1.5.0.txt) |
| `criterion` | `0.5.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/criterion-0.5.1.txt](licenses/sidecar/criterion-0.5.1.txt) |
| `criterion-plot` | `0.5.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/criterion-plot-0.5.0.txt](licenses/sidecar/criterion-plot-0.5.0.txt) |
| `crossbeam-deque` | `0.8.6` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/crossbeam-deque-0.8.6.txt](licenses/sidecar/crossbeam-deque-0.8.6.txt) |
| `crossbeam-epoch` | `0.9.18` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/crossbeam-epoch-0.9.18.txt](licenses/sidecar/crossbeam-epoch-0.9.18.txt) |
| `crossbeam-utils` | `0.8.21` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/crossbeam-utils-0.8.21.txt](licenses/sidecar/crossbeam-utils-0.8.21.txt) |
| `crunchy` | `0.2.4` | MIT | Copyright 2017-2023 Eira Fransham. | [licenses/sidecar/crunchy-0.2.4.txt](licenses/sidecar/crunchy-0.2.4.txt) |
| `crypto-common` | `0.1.7` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/crypto-common-0.1.7.txt](licenses/sidecar/crypto-common-0.1.7.txt) |
| `cssparser` | `0.31.2` | MPL-2.0 / GPL | see license text | [licenses/sidecar/cssparser-0.31.2.txt](licenses/sidecar/cssparser-0.31.2.txt) |
| `cssparser-macros` | `0.6.1` | MPL-2.0 / GPL | see license text | [licenses/sidecar/cssparser-macros-0.6.1.txt](licenses/sidecar/cssparser-macros-0.6.1.txt) |
| `ctr` | `0.9.2` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/ctr-0.9.2.txt](licenses/sidecar/ctr-0.9.2.txt) |
| `darling` | `0.20.11` | MIT | Copyright (c) 2017 Ted Driggs | [licenses/sidecar/darling-0.20.11.txt](licenses/sidecar/darling-0.20.11.txt) |
| `darling_core` | `0.20.11` | MIT | Copyright (c) 2017 Ted Driggs | [licenses/sidecar/darling_core-0.20.11.txt](licenses/sidecar/darling_core-0.20.11.txt) |
| `darling_macro` | `0.20.11` | MIT | Copyright (c) 2017 Ted Driggs | [licenses/sidecar/darling_macro-0.20.11.txt](licenses/sidecar/darling_macro-0.20.11.txt) |
| `data-encoding` | `2.11.0` | MIT | Copyright (c) 2015-2020 Julien Cretin | [licenses/sidecar/data-encoding-2.11.0.txt](licenses/sidecar/data-encoding-2.11.0.txt) |
| `debugid` | `0.8.0` | Apache-2.0 | copyright notice that is included in or attached to the work | [licenses/sidecar/debugid-0.8.0.txt](licenses/sidecar/debugid-0.8.0.txt) |
| `deflate64` | `0.1.12` | MIT | Copyright (c) .NET Foundation and Contributors | [licenses/sidecar/deflate64-0.1.12.txt](licenses/sidecar/deflate64-0.1.12.txt) |
| `defmt` | `1.2.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/defmt-1.2.0.txt](licenses/sidecar/defmt-1.2.0.txt) |
| `defmt-macros` | `1.2.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/defmt-macros-1.2.0.txt](licenses/sidecar/defmt-macros-1.2.0.txt) |
| `defmt-parser` | `1.1.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/defmt-parser-1.1.0.txt](licenses/sidecar/defmt-parser-1.1.0.txt) |
| `deranged` | `0.5.8` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/deranged-0.5.8.txt](licenses/sidecar/deranged-0.5.8.txt) |
| `derive_arbitrary` | `1.4.2` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/derive_arbitrary-1.4.2.txt](licenses/sidecar/derive_arbitrary-1.4.2.txt) |
| `derive_builder` | `0.20.2` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/derive_builder-0.20.2.txt](licenses/sidecar/derive_builder-0.20.2.txt) |
| `derive_builder_core` | `0.20.2` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/derive_builder_core-0.20.2.txt](licenses/sidecar/derive_builder_core-0.20.2.txt) |
| `derive_builder_macro` | `0.20.2` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/derive_builder_macro-0.20.2.txt](licenses/sidecar/derive_builder_macro-0.20.2.txt) |
| `derive_more` | `0.99.20` | MIT | Copyright (c) 2016 Jelte Fennema | [licenses/sidecar/derive_more-0.99.20.txt](licenses/sidecar/derive_more-0.99.20.txt) |
| `digest` | `0.10.7` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/digest-0.10.7.txt](licenses/sidecar/digest-0.10.7.txt) |
| `directories-next` | `2.0.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/directories-next-2.0.0.txt](licenses/sidecar/directories-next-2.0.0.txt) |
| `dirs` | `5.0.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/dirs-5.0.1.txt](licenses/sidecar/dirs-5.0.1.txt) |
| `dirs-sys` | `0.4.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/dirs-sys-0.4.1.txt](licenses/sidecar/dirs-sys-0.4.1.txt) |
| `dirs-sys-next` | `0.1.2` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/dirs-sys-next-0.1.2.txt](licenses/sidecar/dirs-sys-next-0.1.2.txt) |
| `dispatch2` | `0.3.1` | Apache-2.0 / MIT | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/dispatch2-0.3.1.txt](licenses/sidecar/dispatch2-0.3.1.txt) |
| `displaydoc` | `0.2.5` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/displaydoc-0.2.5.txt](licenses/sidecar/displaydoc-0.2.5.txt) |
| `dlib` | `0.5.3` | MIT | Copyright (c) 2015 Victor Berger | [licenses/sidecar/dlib-0.5.3.txt](licenses/sidecar/dlib-0.5.3.txt) |
| `downcast-rs` | `1.2.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/downcast-rs-1.2.1.txt](licenses/sidecar/downcast-rs-1.2.1.txt) |
| `drm` | `0.14.1` | MIT | see license text | [licenses/sidecar/drm-0.14.1.txt](licenses/sidecar/drm-0.14.1.txt) |
| `drm` | `0.15.0` | MIT | see license text | [licenses/sidecar/drm-0.15.0.txt](licenses/sidecar/drm-0.15.0.txt) |
| `drm-ffi` | `0.9.1` | MIT | see license text | [licenses/sidecar/drm-ffi-0.9.1.txt](licenses/sidecar/drm-ffi-0.9.1.txt) |
| `drm-fourcc` | `2.2.0` | MIT | Copyright (c) <year> <copyright holders> | [licenses/sidecar/drm-fourcc-2.2.0.txt](licenses/sidecar/drm-fourcc-2.2.0.txt) |
| `drm-sys` | `0.8.1` | MIT | see license text | [licenses/sidecar/drm-sys-0.8.1.txt](licenses/sidecar/drm-sys-0.8.1.txt) |
| `dtoa` | `1.0.11` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/dtoa-1.0.11.txt](licenses/sidecar/dtoa-1.0.11.txt) |
| `dtoa-short` | `0.3.5` | MPL-2.0 / GPL | see license text | [licenses/sidecar/dtoa-short-0.3.5.txt](licenses/sidecar/dtoa-short-0.3.5.txt) |
| `dunce` | `1.0.5` | see license text | see license text | [licenses/sidecar/dunce-1.0.5.txt](licenses/sidecar/dunce-1.0.5.txt) |
| `dyn-clone` | `1.0.20` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/dyn-clone-1.0.20.txt](licenses/sidecar/dyn-clone-1.0.20.txt) |
| `ego-tree` | `0.6.3` | see license text | Copyright © 2016, June McEnroe <june@causal.agency> | [licenses/sidecar/ego-tree-0.6.3.txt](licenses/sidecar/ego-tree-0.6.3.txt) |
| `either` | `1.16.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/either-1.16.0.txt](licenses/sidecar/either-1.16.0.txt) |
| `email_address` | `0.2.9` | MIT | Copyright (c) 2019 Simon Johnston | [licenses/sidecar/email_address-0.2.9.txt](licenses/sidecar/email_address-0.2.9.txt) |
| `embedded-io` | `0.4.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/embedded-io-0.4.0.txt](licenses/sidecar/embedded-io-0.4.0.txt) |
| `embedded-io` | `0.6.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/embedded-io-0.6.1.txt](licenses/sidecar/embedded-io-0.6.1.txt) |
| `encoding_rs` | `0.8.35` | Apache-2.0 / MIT / BSD | copyright notice that is included in or attached to the work | [licenses/sidecar/encoding_rs-0.8.35.txt](licenses/sidecar/encoding_rs-0.8.35.txt) |
| `endi` | `1.1.1` | MIT | see license text | [licenses/sidecar/endi-1.1.1.txt](licenses/sidecar/endi-1.1.1.txt) |
| `enumflags2` | `0.7.12` | Apache-2.0 / MIT | Copyright 2017-2023 Maik Klein, Maja Kądziołka | [licenses/sidecar/enumflags2-0.7.12.txt](licenses/sidecar/enumflags2-0.7.12.txt) |
| `enumflags2_derive` | `0.7.12` | Apache-2.0 / MIT | Copyright [2017] [Maik Klein] | [licenses/sidecar/enumflags2_derive-0.7.12.txt](licenses/sidecar/enumflags2_derive-0.7.12.txt) |
| `equivalent` | `1.0.2` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/equivalent-1.0.2.txt](licenses/sidecar/equivalent-1.0.2.txt) |
| `errno` | `0.3.14` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/errno-0.3.14.txt](licenses/sidecar/errno-0.3.14.txt) |
| `euclid` | `0.20.14` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/euclid-0.20.14.txt](licenses/sidecar/euclid-0.20.14.txt) |
| `event-listener` | `5.4.2` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/event-listener-5.4.2.txt](licenses/sidecar/event-listener-5.4.2.txt) |
| `event-listener-strategy` | `0.5.4` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/event-listener-strategy-0.5.4.txt](licenses/sidecar/event-listener-strategy-0.5.4.txt) |
| `fancy-regex` | `0.13.0` | MIT | Copyright 2015 The Fancy Regex Authors. | [licenses/sidecar/fancy-regex-0.13.0.txt](licenses/sidecar/fancy-regex-0.13.0.txt) |
| `fancy-regex` | `0.16.2` | MIT | Copyright 2015 The Fancy Regex Authors. | [licenses/sidecar/fancy-regex-0.16.2.txt](licenses/sidecar/fancy-regex-0.16.2.txt) |
| `fastrand` | `2.4.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/fastrand-2.4.1.txt](licenses/sidecar/fastrand-2.4.1.txt) |
| `fdeflate` | `0.3.7` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/fdeflate-0.3.7.txt](licenses/sidecar/fdeflate-0.3.7.txt) |
| `filetime` | `0.2.29` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/filetime-0.2.29.txt](licenses/sidecar/filetime-0.2.29.txt) |
| `find-msvc-tools` | `0.1.9` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/find-msvc-tools-0.1.9.txt](licenses/sidecar/find-msvc-tools-0.1.9.txt) |
| `fixedbitset` | `0.4.2` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/fixedbitset-0.4.2.txt](licenses/sidecar/fixedbitset-0.4.2.txt) |
| `flate2` | `1.1.9` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/flate2-1.1.9.txt](licenses/sidecar/flate2-1.1.9.txt) |
| `fluent-uri` | `0.3.2` | MIT | Copyright (c) 2024 Scallop Ye | [licenses/sidecar/fluent-uri-0.3.2.txt](licenses/sidecar/fluent-uri-0.3.2.txt) |
| `fnv` | `1.0.7` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/fnv-1.0.7.txt](licenses/sidecar/fnv-1.0.7.txt) |
| `foldhash` | `0.1.5` | see license text | Copyright (c) 2024 Orson Peters | [licenses/sidecar/foldhash-0.1.5.txt](licenses/sidecar/foldhash-0.1.5.txt) |
| `foldhash` | `0.2.0` | see license text | Copyright (c) 2024 Orson Peters | [licenses/sidecar/foldhash-0.2.0.txt](licenses/sidecar/foldhash-0.2.0.txt) |
| `form_urlencoded` | `1.2.2` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/form_urlencoded-1.2.2.txt](licenses/sidecar/form_urlencoded-1.2.2.txt) |
| `fraction` | `0.15.4` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/fraction-0.15.4.txt](licenses/sidecar/fraction-0.15.4.txt) |
| `fs2` | `0.4.3` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/fs2-0.4.3.txt](licenses/sidecar/fs2-0.4.3.txt) |
| `fs_extra` | `1.3.0` | MIT | Copyright (c) 2017 Denis Kurilenko | [licenses/sidecar/fs_extra-1.3.0.txt](licenses/sidecar/fs_extra-1.3.0.txt) |
| `futf` | `0.1.5` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/futf-0.1.5.txt](licenses/sidecar/futf-0.1.5.txt) |
| `futures` | `0.3.32` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/futures-0.3.32.txt](licenses/sidecar/futures-0.3.32.txt) |
| `futures-channel` | `0.3.32` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/futures-channel-0.3.32.txt](licenses/sidecar/futures-channel-0.3.32.txt) |
| `futures-core` | `0.3.32` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/futures-core-0.3.32.txt](licenses/sidecar/futures-core-0.3.32.txt) |
| `futures-executor` | `0.3.32` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/futures-executor-0.3.32.txt](licenses/sidecar/futures-executor-0.3.32.txt) |
| `futures-io` | `0.3.32` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/futures-io-0.3.32.txt](licenses/sidecar/futures-io-0.3.32.txt) |
| `futures-lite` | `2.6.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/futures-lite-2.6.1.txt](licenses/sidecar/futures-lite-2.6.1.txt) |
| `futures-macro` | `0.3.32` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/futures-macro-0.3.32.txt](licenses/sidecar/futures-macro-0.3.32.txt) |
| `futures-sink` | `0.3.32` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/futures-sink-0.3.32.txt](licenses/sidecar/futures-sink-0.3.32.txt) |
| `futures-task` | `0.3.32` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/futures-task-0.3.32.txt](licenses/sidecar/futures-task-0.3.32.txt) |
| `futures-util` | `0.3.32` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/futures-util-0.3.32.txt](licenses/sidecar/futures-util-0.3.32.txt) |
| `fxhash` | `0.2.1` | Apache-2.0 / MIT | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/fxhash-0.2.1.txt](licenses/sidecar/fxhash-0.2.1.txt) |
| `fxprof-processed-profile` | `0.8.1` | Apache-2.0 / MIT | Copyright (c) <year> <copyright holders> | [licenses/sidecar/fxprof-processed-profile-0.8.1.txt](licenses/sidecar/fxprof-processed-profile-0.8.1.txt) |
| `gbm` | `0.18.0` | MIT | Copyright (c) 2017 Victor Brekenfeld | [licenses/sidecar/gbm-0.18.0.txt](licenses/sidecar/gbm-0.18.0.txt) |
| `gbm-sys` | `0.4.0` | MIT | Copyright (c) <year> <copyright holders> | [licenses/sidecar/gbm-sys-0.4.0.txt](licenses/sidecar/gbm-sys-0.4.0.txt) |
| `generic-array` | `0.14.7` | MIT | Copyright (c) 2015 Bartłomiej Kamiński | [licenses/sidecar/generic-array-0.14.7.txt](licenses/sidecar/generic-array-0.14.7.txt) |
| `getopts` | `0.2.24` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/getopts-0.2.24.txt](licenses/sidecar/getopts-0.2.24.txt) |
| `getrandom` | `0.2.17` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/getrandom-0.2.17.txt](licenses/sidecar/getrandom-0.2.17.txt) |
| `getrandom` | `0.3.4` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/getrandom-0.3.4.txt](licenses/sidecar/getrandom-0.3.4.txt) |
| `getrandom` | `0.4.2` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/getrandom-0.4.2.txt](licenses/sidecar/getrandom-0.4.2.txt) |
| `ghash` | `0.5.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/ghash-0.5.1.txt](licenses/sidecar/ghash-0.5.1.txt) |
| `gimli` | `0.33.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/gimli-0.33.0.txt](licenses/sidecar/gimli-0.33.0.txt) |
| `gl` | `0.14.0` | Apache-2.0 | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/gl-0.14.0.txt](licenses/sidecar/gl-0.14.0.txt) |
| `gl_generator` | `0.14.0` | Apache-2.0 | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/gl_generator-0.14.0.txt](licenses/sidecar/gl_generator-0.14.0.txt) |
| `glob` | `0.3.4` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/glob-0.3.4.txt](licenses/sidecar/glob-0.3.4.txt) |
| `globset` | `0.4.18` | MIT / Unlicense | Copyright (c) 2015 Andrew Gallant | [licenses/sidecar/globset-0.4.18.txt](licenses/sidecar/globset-0.4.18.txt) |
| `h2` | `0.4.15` | MIT | Copyright (c) 2017 h2 authors | [licenses/sidecar/h2-0.4.15.txt](licenses/sidecar/h2-0.4.15.txt) |
| `half` | `2.7.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/half-2.7.1.txt](licenses/sidecar/half-2.7.1.txt) |
| `hashbrown` | `0.15.5` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/hashbrown-0.15.5.txt](licenses/sidecar/hashbrown-0.15.5.txt) |
| `hashbrown` | `0.16.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/hashbrown-0.16.1.txt](licenses/sidecar/hashbrown-0.16.1.txt) |
| `hashbrown` | `0.17.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/hashbrown-0.17.1.txt](licenses/sidecar/hashbrown-0.17.1.txt) |
| `headless_chrome` | `1.0.21` | MIT | Copyright © 2022 headless_chrome contributors | [licenses/sidecar/headless_chrome-1.0.21.txt](licenses/sidecar/headless_chrome-1.0.21.txt) |
| `heck` | `0.5.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/heck-0.5.0.txt](licenses/sidecar/heck-0.5.0.txt) |
| `hermit-abi` | `0.5.2` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/hermit-abi-0.5.2.txt](licenses/sidecar/hermit-abi-0.5.2.txt) |
| `hex` | `0.4.3` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/hex-0.4.3.txt](licenses/sidecar/hex-0.4.3.txt) |
| `hkdf` | `0.12.4` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/hkdf-0.12.4.txt](licenses/sidecar/hkdf-0.12.4.txt) |
| `hmac` | `0.12.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/hmac-0.12.1.txt](licenses/sidecar/hmac-0.12.1.txt) |
| `html5ever` | `0.27.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/html5ever-0.27.0.txt](licenses/sidecar/html5ever-0.27.0.txt) |
| `http` | `1.4.2` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/http-1.4.2.txt](licenses/sidecar/http-1.4.2.txt) |
| `http-body` | `1.0.1` | MIT | Copyright (c) 2019-2024 Sean McArthur & Hyper Contributors | [licenses/sidecar/http-body-1.0.1.txt](licenses/sidecar/http-body-1.0.1.txt) |
| `http-body-util` | `0.1.3` | MIT | Copyright (c) 2019-2025 Sean McArthur & Hyper Contributors | [licenses/sidecar/http-body-util-0.1.3.txt](licenses/sidecar/http-body-util-0.1.3.txt) |
| `httparse` | `1.10.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/httparse-1.10.1.txt](licenses/sidecar/httparse-1.10.1.txt) |
| `hyper` | `1.10.1` | MIT | Copyright (c) 2014-2026 Sean McArthur | [licenses/sidecar/hyper-1.10.1.txt](licenses/sidecar/hyper-1.10.1.txt) |
| `hyper-rustls` | `0.27.9` | Apache-2.0 / MIT / ISC | copyright notice that is included in or attached to the work | [licenses/sidecar/hyper-rustls-0.27.9.txt](licenses/sidecar/hyper-rustls-0.27.9.txt) |
| `hyper-timeout` | `0.5.2` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/hyper-timeout-0.5.2.txt](licenses/sidecar/hyper-timeout-0.5.2.txt) |
| `hyper-util` | `0.1.20` | MIT | Copyright (c) 2023-2025 Sean McArthur | [licenses/sidecar/hyper-util-0.1.20.txt](licenses/sidecar/hyper-util-0.1.20.txt) |
| `icu_collections` | `2.2.0` | MIT | COPYRIGHT AND PERMISSION NOTICE | [licenses/sidecar/icu_collections-2.2.0.txt](licenses/sidecar/icu_collections-2.2.0.txt) |
| `icu_locale_core` | `2.2.0` | MIT | COPYRIGHT AND PERMISSION NOTICE | [licenses/sidecar/icu_locale_core-2.2.0.txt](licenses/sidecar/icu_locale_core-2.2.0.txt) |
| `icu_normalizer` | `2.2.0` | MIT | COPYRIGHT AND PERMISSION NOTICE | [licenses/sidecar/icu_normalizer-2.2.0.txt](licenses/sidecar/icu_normalizer-2.2.0.txt) |
| `icu_normalizer_data` | `2.2.0` | MIT | COPYRIGHT AND PERMISSION NOTICE | [licenses/sidecar/icu_normalizer_data-2.2.0.txt](licenses/sidecar/icu_normalizer_data-2.2.0.txt) |
| `icu_properties` | `2.2.0` | MIT | COPYRIGHT AND PERMISSION NOTICE | [licenses/sidecar/icu_properties-2.2.0.txt](licenses/sidecar/icu_properties-2.2.0.txt) |
| `icu_properties_data` | `2.2.0` | MIT | COPYRIGHT AND PERMISSION NOTICE | [licenses/sidecar/icu_properties_data-2.2.0.txt](licenses/sidecar/icu_properties_data-2.2.0.txt) |
| `icu_provider` | `2.2.0` | MIT | COPYRIGHT AND PERMISSION NOTICE | [licenses/sidecar/icu_provider-2.2.0.txt](licenses/sidecar/icu_provider-2.2.0.txt) |
| `id-arena` | `2.3.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/id-arena-2.3.0.txt](licenses/sidecar/id-arena-2.3.0.txt) |
| `ident_case` | `1.0.1` | MIT | see license text | [licenses/sidecar/ident_case-1.0.1.txt](licenses/sidecar/ident_case-1.0.1.txt) |
| `idna` | `1.1.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/idna-1.1.0.txt](licenses/sidecar/idna-1.1.0.txt) |
| `idna_adapter` | `1.2.2` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/idna_adapter-1.2.2.txt](licenses/sidecar/idna_adapter-1.2.2.txt) |
| `ignore` | `0.4.26` | MIT / Unlicense | Copyright (c) 2015 Andrew Gallant | [licenses/sidecar/ignore-0.4.26.txt](licenses/sidecar/ignore-0.4.26.txt) |
| `image` | `0.25.10` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/image-0.25.10.txt](licenses/sidecar/image-0.25.10.txt) |
| `indexmap` | `2.14.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/indexmap-2.14.0.txt](licenses/sidecar/indexmap-2.14.0.txt) |
| `inout` | `0.1.4` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/inout-0.1.4.txt](licenses/sidecar/inout-0.1.4.txt) |
| `ipnet` | `2.12.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/ipnet-2.12.0.txt](licenses/sidecar/ipnet-2.12.0.txt) |
| `ipnetwork` | `0.20.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/ipnetwork-0.20.0.txt](licenses/sidecar/ipnetwork-0.20.0.txt) |
| `is-terminal` | `0.4.17` | MIT | copyright notice and permission notice: | [licenses/sidecar/is-terminal-0.4.17.txt](licenses/sidecar/is-terminal-0.4.17.txt) |
| `itertools` | `0.10.5` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/itertools-0.10.5.txt](licenses/sidecar/itertools-0.10.5.txt) |
| `itertools` | `0.14.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/itertools-0.14.0.txt](licenses/sidecar/itertools-0.14.0.txt) |
| `itoa` | `1.0.18` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/itoa-1.0.18.txt](licenses/sidecar/itoa-1.0.18.txt) |
| `ittapi` | `0.4.0` | BSD / GPL | Copyright (C) 1989, 1991 Free Software Foundation, Inc. | [licenses/sidecar/ittapi-0.4.0.txt](licenses/sidecar/ittapi-0.4.0.txt) |
| `ittapi-sys` | `0.4.0` | BSD / GPL | Copyright (c) 2019 Intel Corporation. All rights reserved. | [licenses/sidecar/ittapi-sys-0.4.0.txt](licenses/sidecar/ittapi-sys-0.4.0.txt) |
| `jiff` | `0.2.39` | MIT / Unlicense | Copyright (c) 2015 Andrew Gallant | [licenses/sidecar/jiff-0.2.39.txt](licenses/sidecar/jiff-0.2.39.txt) |
| `jiff-core` | `0.1.2` | MIT / Unlicense | Copyright (c) 2015 Andrew Gallant | [licenses/sidecar/jiff-core-0.1.2.txt](licenses/sidecar/jiff-core-0.1.2.txt) |
| `jiff-static` | `0.2.39` | MIT / Unlicense | Copyright (c) 2015 Andrew Gallant | [licenses/sidecar/jiff-static-0.2.39.txt](licenses/sidecar/jiff-static-0.2.39.txt) |
| `jiff-tzdb` | `0.1.9` | MIT / Unlicense | Copyright (c) 2015 Andrew Gallant | [licenses/sidecar/jiff-tzdb-0.1.9.txt](licenses/sidecar/jiff-tzdb-0.1.9.txt) |
| `jiff-tzdb-platform` | `0.1.3` | MIT / Unlicense | Copyright (c) 2015 Andrew Gallant | [licenses/sidecar/jiff-tzdb-platform-0.1.3.txt](licenses/sidecar/jiff-tzdb-platform-0.1.3.txt) |
| `jobserver` | `0.1.34` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/jobserver-0.1.34.txt](licenses/sidecar/jobserver-0.1.34.txt) |
| `js-sys` | `0.3.99` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/js-sys-0.3.99.txt](licenses/sidecar/js-sys-0.3.99.txt) |
| `jsonschema` | `0.33.0` | MIT | Copyright (c) 2020-2025 Dmitry Dygalo | [licenses/sidecar/jsonschema-0.33.0.txt](licenses/sidecar/jsonschema-0.33.0.txt) |
| `keyring` | `4.1.6` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/keyring-4.1.6.txt](licenses/sidecar/keyring-4.1.6.txt) |
| `keyring-core` | `1.0.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/keyring-core-1.0.0.txt](licenses/sidecar/keyring-core-1.0.0.txt) |
| `khronos-egl` | `6.0.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/khronos-egl-6.0.0.txt](licenses/sidecar/khronos-egl-6.0.0.txt) |
| `khronos_api` | `3.1.0` | Apache-2.0 | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/khronos_api-3.1.0.txt](licenses/sidecar/khronos_api-3.1.0.txt) |
| `landlock` | `0.4.7` | Apache-2.0 / MIT | Copyright 2020 Mickaël Salaün | [licenses/sidecar/landlock-0.4.7.txt](licenses/sidecar/landlock-0.4.7.txt) |
| `lazy_static` | `1.5.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/lazy_static-1.5.0.txt](licenses/sidecar/lazy_static-1.5.0.txt) |
| `leb128fmt` | `0.1.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/leb128fmt-0.1.0.txt](licenses/sidecar/leb128fmt-0.1.0.txt) |
| `libc` | `0.2.186` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/libc-0.2.186.txt](licenses/sidecar/libc-0.2.186.txt) |
| `libloading` | `0.8.9` | see license text | Copyright © 2015, Simonas Kazlauskas | [licenses/sidecar/libloading-0.8.9.txt](licenses/sidecar/libloading-0.8.9.txt) |
| `libm` | `0.2.16` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/libm-0.2.16.txt](licenses/sidecar/libm-0.2.16.txt) |
| `libredox` | `0.1.17` | MIT | Copyright (c) 2023 4lDO2 | [licenses/sidecar/libredox-0.1.17.txt](licenses/sidecar/libredox-0.1.17.txt) |
| `libspa` | `0.10.0` | MIT | Copyright The pipewire-rs Contributors. | [licenses/sidecar/libspa-0.10.0.txt](licenses/sidecar/libspa-0.10.0.txt) |
| `libspa-sys` | `0.10.0` | MIT | Copyright The pipewire-rs Contributors. | [licenses/sidecar/libspa-sys-0.10.0.txt](licenses/sidecar/libspa-sys-0.10.0.txt) |
| `libwayshot-xcap` | `0.3.3` | BSD | Copyright (c) <year> <owner> | [licenses/sidecar/libwayshot-xcap-0.3.3.txt](licenses/sidecar/libwayshot-xcap-0.3.3.txt) |
| `linux-raw-sys` | `0.12.1` | Apache-2.0 / MIT | Copyrights in the `linux-raw-sys` project are retained by their contributors. | [licenses/sidecar/linux-raw-sys-0.12.1.txt](licenses/sidecar/linux-raw-sys-0.12.1.txt) |
| `linux-raw-sys` | `0.4.15` | Apache-2.0 / MIT | Copyrights in the `linux-raw-sys` project are retained by their contributors. | [licenses/sidecar/linux-raw-sys-0.4.15.txt](licenses/sidecar/linux-raw-sys-0.4.15.txt) |
| `linux-raw-sys` | `0.9.4` | Apache-2.0 / MIT | Copyrights in the `linux-raw-sys` project are retained by their contributors. | [licenses/sidecar/linux-raw-sys-0.9.4.txt](licenses/sidecar/linux-raw-sys-0.9.4.txt) |
| `litemap` | `0.8.2` | MIT | COPYRIGHT AND PERMISSION NOTICE | [licenses/sidecar/litemap-0.8.2.txt](licenses/sidecar/litemap-0.8.2.txt) |
| `lock_api` | `0.4.14` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/lock_api-0.4.14.txt](licenses/sidecar/lock_api-0.4.14.txt) |
| `log` | `0.4.29` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/log-0.4.29.txt](licenses/sidecar/log-0.4.29.txt) |
| `lopdf` | `0.34.0` | MIT | Copyright (c) 2016 Junfeng Liu | [licenses/sidecar/lopdf-0.34.0.txt](licenses/sidecar/lopdf-0.34.0.txt) |
| `lru-slab` | `0.1.2` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/lru-slab-0.1.2.txt](licenses/sidecar/lru-slab-0.1.2.txt) |
| `lzma-rs` | `0.3.0` | MIT | Copyright (c) 2017 - 2018  Guillaume Endignoux | [licenses/sidecar/lzma-rs-0.3.0.txt](licenses/sidecar/lzma-rs-0.3.0.txt) |
| `lzma-sys` | `0.1.20` | Apache-2.0 / MIT / GPL | copyright notice that is included in or attached to the work | [licenses/sidecar/lzma-sys-0.1.20.txt](licenses/sidecar/lzma-sys-0.1.20.txt) |
| `mac` | `0.1.1` | Apache-2.0 / MIT | Copyright (c) <year> <copyright holders> | [licenses/sidecar/mac-0.1.1.txt](licenses/sidecar/mac-0.1.1.txt) |
| `mach2` | `0.4.3` | Apache-2.0 / MIT / BSD | copyright notice that is included in or attached to the work | [licenses/sidecar/mach2-0.4.3.txt](licenses/sidecar/mach2-0.4.3.txt) |
| `markup5ever` | `0.12.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/markup5ever-0.12.1.txt](licenses/sidecar/markup5ever-0.12.1.txt) |
| `matchers` | `0.2.0` | MIT | Copyright (c) 2019 Eliza Weisman | [licenses/sidecar/matchers-0.2.0.txt](licenses/sidecar/matchers-0.2.0.txt) |
| `md-5` | `0.10.6` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/md-5-0.10.6.txt](licenses/sidecar/md-5-0.10.6.txt) |
| `memchr` | `2.8.0` | MIT / Unlicense | Copyright (c) 2015 Andrew Gallant | [licenses/sidecar/memchr-2.8.0.txt](licenses/sidecar/memchr-2.8.0.txt) |
| `memfd` | `0.6.5` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/memfd-0.6.5.txt](licenses/sidecar/memfd-0.6.5.txt) |
| `memmap2` | `0.9.11` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/memmap2-0.9.11.txt](licenses/sidecar/memmap2-0.9.11.txt) |
| `memoffset` | `0.9.1` | MIT | Copyright (c) 2017 Gilad Naaman | [licenses/sidecar/memoffset-0.9.1.txt](licenses/sidecar/memoffset-0.9.1.txt) |
| `minimal-lexical` | `0.2.1` | Apache-2.0 / MIT / BSD | copyright notice that is included in or attached to the work | [licenses/sidecar/minimal-lexical-0.2.1.txt](licenses/sidecar/minimal-lexical-0.2.1.txt) |
| `miniz_oxide` | `0.8.9` | Apache-2.0 / MIT | Copyright 2013-2014 RAD Game Tools and Valve Software | [licenses/sidecar/miniz_oxide-0.8.9.txt](licenses/sidecar/miniz_oxide-0.8.9.txt) |
| `mio` | `1.2.1` | MIT | Copyright (c) 2014 Carl Lerche and other MIO contributors | [licenses/sidecar/mio-1.2.1.txt](licenses/sidecar/mio-1.2.1.txt) |
| `moxcms` | `0.8.1` | Apache-2.0 / BSD | copyright notice that is included in or attached to the work | [licenses/sidecar/moxcms-0.8.1.txt](licenses/sidecar/moxcms-0.8.1.txt) |
| `new_debug_unreachable` | `1.0.6` | MIT | Copyright (c) 2015 Jonathan Reem | [licenses/sidecar/new_debug_unreachable-1.0.6.txt](licenses/sidecar/new_debug_unreachable-1.0.6.txt) |
| `no-std-net` | `0.6.0` | MIT | Copyright (c) 2018 M@ | [licenses/sidecar/no-std-net-0.6.0.txt](licenses/sidecar/no-std-net-0.6.0.txt) |
| `nom` | `7.1.3` | MIT | Copyright (c) 2014-2019 Geoffroy Couprie | [licenses/sidecar/nom-7.1.3.txt](licenses/sidecar/nom-7.1.3.txt) |
| `nom` | `8.0.0` | MIT | Copyright (c) 2014-2019 Geoffroy Couprie | [licenses/sidecar/nom-8.0.0.txt](licenses/sidecar/nom-8.0.0.txt) |
| `nu-ansi-term` | `0.50.3` | MIT | Copyright (c) 2014 Benjamin Sago | [licenses/sidecar/nu-ansi-term-0.50.3.txt](licenses/sidecar/nu-ansi-term-0.50.3.txt) |
| `num` | `0.4.3` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/num-0.4.3.txt](licenses/sidecar/num-0.4.3.txt) |
| `num-bigint` | `0.4.8` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/num-bigint-0.4.8.txt](licenses/sidecar/num-bigint-0.4.8.txt) |
| `num-cmp` | `0.1.0` | Apache-2.0 / MIT | Copyright (c) 2017, Kang Seonghoon. | [licenses/sidecar/num-cmp-0.1.0.txt](licenses/sidecar/num-cmp-0.1.0.txt) |
| `num-complex` | `0.4.6` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/num-complex-0.4.6.txt](licenses/sidecar/num-complex-0.4.6.txt) |
| `num-conv` | `0.2.2` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/num-conv-0.2.2.txt](licenses/sidecar/num-conv-0.2.2.txt) |
| `num-integer` | `0.1.46` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/num-integer-0.1.46.txt](licenses/sidecar/num-integer-0.1.46.txt) |
| `num-iter` | `0.1.46` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/num-iter-0.1.46.txt](licenses/sidecar/num-iter-0.1.46.txt) |
| `num-rational` | `0.4.2` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/num-rational-0.4.2.txt](licenses/sidecar/num-rational-0.4.2.txt) |
| `num-traits` | `0.2.19` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/num-traits-0.2.19.txt](licenses/sidecar/num-traits-0.2.19.txt) |
| `objc2` | `0.6.4` | MIT | Copyright (c) <year> <copyright holders> | [licenses/sidecar/objc2-0.6.4.txt](licenses/sidecar/objc2-0.6.4.txt) |
| `objc2-app-kit` | `0.3.2` | Apache-2.0 / MIT | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/objc2-app-kit-0.3.2.txt](licenses/sidecar/objc2-app-kit-0.3.2.txt) |
| `objc2-av-foundation` | `0.3.2` | Apache-2.0 / MIT | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/objc2-av-foundation-0.3.2.txt](licenses/sidecar/objc2-av-foundation-0.3.2.txt) |
| `objc2-avf-audio` | `0.3.2` | Apache-2.0 / MIT | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/objc2-avf-audio-0.3.2.txt](licenses/sidecar/objc2-avf-audio-0.3.2.txt) |
| `objc2-cloud-kit` | `0.3.2` | Apache-2.0 / MIT | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/objc2-cloud-kit-0.3.2.txt](licenses/sidecar/objc2-cloud-kit-0.3.2.txt) |
| `objc2-core-audio` | `0.3.2` | Apache-2.0 / MIT | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/objc2-core-audio-0.3.2.txt](licenses/sidecar/objc2-core-audio-0.3.2.txt) |
| `objc2-core-audio-types` | `0.3.2` | Apache-2.0 / MIT | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/objc2-core-audio-types-0.3.2.txt](licenses/sidecar/objc2-core-audio-types-0.3.2.txt) |
| `objc2-core-data` | `0.3.2` | Apache-2.0 / MIT | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/objc2-core-data-0.3.2.txt](licenses/sidecar/objc2-core-data-0.3.2.txt) |
| `objc2-core-foundation` | `0.3.2` | Apache-2.0 / MIT | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/objc2-core-foundation-0.3.2.txt](licenses/sidecar/objc2-core-foundation-0.3.2.txt) |
| `objc2-core-graphics` | `0.3.2` | Apache-2.0 / MIT | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/objc2-core-graphics-0.3.2.txt](licenses/sidecar/objc2-core-graphics-0.3.2.txt) |
| `objc2-core-image` | `0.3.2` | Apache-2.0 / MIT | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/objc2-core-image-0.3.2.txt](licenses/sidecar/objc2-core-image-0.3.2.txt) |
| `objc2-core-media` | `0.3.2` | Apache-2.0 / MIT | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/objc2-core-media-0.3.2.txt](licenses/sidecar/objc2-core-media-0.3.2.txt) |
| `objc2-core-text` | `0.3.2` | Apache-2.0 / MIT | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/objc2-core-text-0.3.2.txt](licenses/sidecar/objc2-core-text-0.3.2.txt) |
| `objc2-core-video` | `0.3.2` | Apache-2.0 / MIT | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/objc2-core-video-0.3.2.txt](licenses/sidecar/objc2-core-video-0.3.2.txt) |
| `objc2-encode` | `4.1.0` | MIT | Copyright (c) <year> <copyright holders> | [licenses/sidecar/objc2-encode-4.1.0.txt](licenses/sidecar/objc2-encode-4.1.0.txt) |
| `objc2-foundation` | `0.3.2` | see license text | see license text | [licenses/sidecar/objc2-foundation-0.3.2.txt](licenses/sidecar/objc2-foundation-0.3.2.txt) |
| `objc2-image-io` | `0.3.2` | Apache-2.0 / MIT | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/objc2-image-io-0.3.2.txt](licenses/sidecar/objc2-image-io-0.3.2.txt) |
| `objc2-io-surface` | `0.3.2` | Apache-2.0 / MIT | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/objc2-io-surface-0.3.2.txt](licenses/sidecar/objc2-io-surface-0.3.2.txt) |
| `objc2-media-toolbox` | `0.3.2` | Apache-2.0 / MIT | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/objc2-media-toolbox-0.3.2.txt](licenses/sidecar/objc2-media-toolbox-0.3.2.txt) |
| `objc2-metal` | `0.3.2` | Apache-2.0 / MIT | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/objc2-metal-0.3.2.txt](licenses/sidecar/objc2-metal-0.3.2.txt) |
| `objc2-quartz-core` | `0.3.2` | Apache-2.0 / MIT | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/objc2-quartz-core-0.3.2.txt](licenses/sidecar/objc2-quartz-core-0.3.2.txt) |
| `object` | `0.39.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/object-0.39.1.txt](licenses/sidecar/object-0.39.1.txt) |
| `olpc-cjson` | `0.1.4` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/olpc-cjson-0.1.4.txt](licenses/sidecar/olpc-cjson-0.1.4.txt) |
| `once_cell` | `1.21.4` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/once_cell-1.21.4.txt](licenses/sidecar/once_cell-1.21.4.txt) |
| `oorandom` | `11.1.5` | MIT | Copyright (c) 2019 Simon Heath | [licenses/sidecar/oorandom-11.1.5.txt](licenses/sidecar/oorandom-11.1.5.txt) |
| `opaque-debug` | `0.3.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/opaque-debug-0.3.1.txt](licenses/sidecar/opaque-debug-0.3.1.txt) |
| `opentelemetry` | `0.31.0` | Apache-2.0 | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/opentelemetry-0.31.0.txt](licenses/sidecar/opentelemetry-0.31.0.txt) |
| `opentelemetry-http` | `0.31.0` | Apache-2.0 | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/opentelemetry-http-0.31.0.txt](licenses/sidecar/opentelemetry-http-0.31.0.txt) |
| `opentelemetry-otlp` | `0.31.1` | Apache-2.0 | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/opentelemetry-otlp-0.31.1.txt](licenses/sidecar/opentelemetry-otlp-0.31.1.txt) |
| `opentelemetry-proto` | `0.31.0` | Apache-2.0 | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/opentelemetry-proto-0.31.0.txt](licenses/sidecar/opentelemetry-proto-0.31.0.txt) |
| `opentelemetry_sdk` | `0.31.0` | Apache-2.0 | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/opentelemetry_sdk-0.31.0.txt](licenses/sidecar/opentelemetry_sdk-0.31.0.txt) |
| `option-ext` | `0.2.0` | MPL-2.0 / GPL | see license text | [licenses/sidecar/option-ext-0.2.0.txt](licenses/sidecar/option-ext-0.2.0.txt) |
| `ordered-stream` | `0.2.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/ordered-stream-0.2.0.txt](licenses/sidecar/ordered-stream-0.2.0.txt) |
| `outref` | `0.5.2` | MIT | Copyright (c) 2022 Nugine | [licenses/sidecar/outref-0.5.2.txt](licenses/sidecar/outref-0.5.2.txt) |
| `parking` | `2.2.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/parking-2.2.1.txt](licenses/sidecar/parking-2.2.1.txt) |
| `parking_lot` | `0.12.5` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/parking_lot-0.12.5.txt](licenses/sidecar/parking_lot-0.12.5.txt) |
| `parking_lot_core` | `0.9.12` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/parking_lot_core-0.9.12.txt](licenses/sidecar/parking_lot_core-0.9.12.txt) |
| `pbkdf2` | `0.12.2` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/pbkdf2-0.12.2.txt](licenses/sidecar/pbkdf2-0.12.2.txt) |
| `pdf-extract` | `0.7.12` | MIT | Copyright (c) <year> <copyright holders> | [licenses/sidecar/pdf-extract-0.7.12.txt](licenses/sidecar/pdf-extract-0.7.12.txt) |
| `pem` | `3.0.6` | MIT | Copyright (c) 2016 Jonathan Creekmore | [licenses/sidecar/pem-3.0.6.txt](licenses/sidecar/pem-3.0.6.txt) |
| `percent-encoding` | `2.3.2` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/percent-encoding-2.3.2.txt](licenses/sidecar/percent-encoding-2.3.2.txt) |
| `petgraph` | `0.6.5` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/petgraph-0.6.5.txt](licenses/sidecar/petgraph-0.6.5.txt) |
| `phf` | `0.10.1` | MIT | Copyright (c) <year> <copyright holders> | [licenses/sidecar/phf-0.10.1.txt](licenses/sidecar/phf-0.10.1.txt) |
| `phf` | `0.11.3` | MIT | Copyright (c) 2014-2022 Steven Fackler, Yuki Okushi | [licenses/sidecar/phf-0.11.3.txt](licenses/sidecar/phf-0.11.3.txt) |
| `phf_codegen` | `0.10.0` | MIT | Copyright (c) <year> <copyright holders> | [licenses/sidecar/phf_codegen-0.10.0.txt](licenses/sidecar/phf_codegen-0.10.0.txt) |
| `phf_codegen` | `0.11.3` | MIT | Copyright (c) 2014-2022 Steven Fackler, Yuki Okushi | [licenses/sidecar/phf_codegen-0.11.3.txt](licenses/sidecar/phf_codegen-0.11.3.txt) |
| `phf_generator` | `0.10.0` | MIT | Copyright (c) <year> <copyright holders> | [licenses/sidecar/phf_generator-0.10.0.txt](licenses/sidecar/phf_generator-0.10.0.txt) |
| `phf_generator` | `0.11.3` | MIT | Copyright (c) 2014-2022 Steven Fackler, Yuki Okushi | [licenses/sidecar/phf_generator-0.11.3.txt](licenses/sidecar/phf_generator-0.11.3.txt) |
| `phf_macros` | `0.11.3` | MIT | Copyright (c) 2014-2022 Steven Fackler, Yuki Okushi | [licenses/sidecar/phf_macros-0.11.3.txt](licenses/sidecar/phf_macros-0.11.3.txt) |
| `phf_shared` | `0.10.0` | MIT | Copyright (c) <year> <copyright holders> | [licenses/sidecar/phf_shared-0.10.0.txt](licenses/sidecar/phf_shared-0.10.0.txt) |
| `phf_shared` | `0.11.3` | MIT | Copyright (c) 2014-2022 Steven Fackler, Yuki Okushi | [licenses/sidecar/phf_shared-0.11.3.txt](licenses/sidecar/phf_shared-0.11.3.txt) |
| `pin-project` | `1.1.13` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/pin-project-1.1.13.txt](licenses/sidecar/pin-project-1.1.13.txt) |
| `pin-project-internal` | `1.1.13` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/pin-project-internal-1.1.13.txt](licenses/sidecar/pin-project-internal-1.1.13.txt) |
| `pin-project-lite` | `0.2.17` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/pin-project-lite-0.2.17.txt](licenses/sidecar/pin-project-lite-0.2.17.txt) |
| `piper` | `0.2.5` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/piper-0.2.5.txt](licenses/sidecar/piper-0.2.5.txt) |
| `pipewire` | `0.10.0` | MIT | Copyright The pipewire-rs Contributors. | [licenses/sidecar/pipewire-0.10.0.txt](licenses/sidecar/pipewire-0.10.0.txt) |
| `pipewire-sys` | `0.10.0` | MIT | Copyright The pipewire-rs Contributors. | [licenses/sidecar/pipewire-sys-0.10.0.txt](licenses/sidecar/pipewire-sys-0.10.0.txt) |
| `pkg-config` | `0.3.33` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/pkg-config-0.3.33.txt](licenses/sidecar/pkg-config-0.3.33.txt) |
| `plotters` | `0.3.7` | see license text | see license text | [licenses/sidecar/plotters-0.3.7.txt](licenses/sidecar/plotters-0.3.7.txt) |
| `plotters-backend` | `0.3.7` | see license text | see license text | [licenses/sidecar/plotters-backend-0.3.7.txt](licenses/sidecar/plotters-backend-0.3.7.txt) |
| `plotters-svg` | `0.3.7` | see license text | see license text | [licenses/sidecar/plotters-svg-0.3.7.txt](licenses/sidecar/plotters-svg-0.3.7.txt) |
| `pnet_base` | `0.35.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/pnet_base-0.35.0.txt](licenses/sidecar/pnet_base-0.35.0.txt) |
| `pnet_datalink` | `0.35.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/pnet_datalink-0.35.0.txt](licenses/sidecar/pnet_datalink-0.35.0.txt) |
| `pnet_sys` | `0.35.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/pnet_sys-0.35.0.txt](licenses/sidecar/pnet_sys-0.35.0.txt) |
| `png` | `0.18.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/png-0.18.1.txt](licenses/sidecar/png-0.18.1.txt) |
| `polling` | `3.11.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/polling-3.11.0.txt](licenses/sidecar/polling-3.11.0.txt) |
| `polyval` | `0.6.2` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/polyval-0.6.2.txt](licenses/sidecar/polyval-0.6.2.txt) |
| `pom` | `1.1.0` | MIT | Copyright (c) 2016 Junfeng Liu | [licenses/sidecar/pom-1.1.0.txt](licenses/sidecar/pom-1.1.0.txt) |
| `portable-atomic` | `1.15.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/portable-atomic-1.15.0.txt](licenses/sidecar/portable-atomic-1.15.0.txt) |
| `portable-atomic-util` | `0.2.8` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/portable-atomic-util-0.2.8.txt](licenses/sidecar/portable-atomic-util-0.2.8.txt) |
| `postcard` | `1.1.3` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/postcard-1.1.3.txt](licenses/sidecar/postcard-1.1.3.txt) |
| `postscript` | `0.14.1` | Apache-2.0 / MIT | Copyright 2015–2022 The postscript Developers | [licenses/sidecar/postscript-0.14.1.txt](licenses/sidecar/postscript-0.14.1.txt) |
| `potential_utf` | `0.1.5` | MIT | COPYRIGHT AND PERMISSION NOTICE | [licenses/sidecar/potential_utf-0.1.5.txt](licenses/sidecar/potential_utf-0.1.5.txt) |
| `powerfmt` | `0.2.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/powerfmt-0.2.0.txt](licenses/sidecar/powerfmt-0.2.0.txt) |
| `ppv-lite86` | `0.2.21` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/ppv-lite86-0.2.21.txt](licenses/sidecar/ppv-lite86-0.2.21.txt) |
| `precomputed-hash` | `0.1.1` | MIT | Copyright (c) 2017 Emilio Cobos Álvarez | [licenses/sidecar/precomputed-hash-0.1.1.txt](licenses/sidecar/precomputed-hash-0.1.1.txt) |
| `prettyplease` | `0.2.37` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/prettyplease-0.2.37.txt](licenses/sidecar/prettyplease-0.2.37.txt) |
| `proc-macro-crate` | `3.5.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/proc-macro-crate-3.5.0.txt](licenses/sidecar/proc-macro-crate-3.5.0.txt) |
| `proc-macro2` | `1.0.106` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/proc-macro2-1.0.106.txt](licenses/sidecar/proc-macro2-1.0.106.txt) |
| `prost` | `0.14.4` | Apache-2.0 | copyright notice that is included in or attached to the work | [licenses/sidecar/prost-0.14.4.txt](licenses/sidecar/prost-0.14.4.txt) |
| `prost-derive` | `0.14.4` | Apache-2.0 | copyright notice that is included in or attached to the work | [licenses/sidecar/prost-derive-0.14.4.txt](licenses/sidecar/prost-derive-0.14.4.txt) |
| `pulley-interpreter` | `45.0.3` | Apache-2.0 | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/pulley-interpreter-45.0.3.txt](licenses/sidecar/pulley-interpreter-45.0.3.txt) |
| `pulley-macros` | `45.0.3` | Apache-2.0 | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/pulley-macros-45.0.3.txt](licenses/sidecar/pulley-macros-45.0.3.txt) |
| `pxfm` | `0.1.30` | Apache-2.0 / BSD | copyright notice that is included in or attached to the work | [licenses/sidecar/pxfm-0.1.30.txt](licenses/sidecar/pxfm-0.1.30.txt) |
| `quick-xml` | `0.30.0` | MIT | Copyright (c) 2016 Johann Tuffe | [licenses/sidecar/quick-xml-0.30.0.txt](licenses/sidecar/quick-xml-0.30.0.txt) |
| `quick-xml` | `0.31.0` | MIT | Copyright (c) 2016 Johann Tuffe | [licenses/sidecar/quick-xml-0.31.0.txt](licenses/sidecar/quick-xml-0.31.0.txt) |
| `quick-xml` | `0.36.2` | MIT | Copyright (c) 2016 Johann Tuffe | [licenses/sidecar/quick-xml-0.36.2.txt](licenses/sidecar/quick-xml-0.36.2.txt) |
| `quick-xml` | `0.41.0` | MIT | Copyright (c) 2016 Johann Tuffe | [licenses/sidecar/quick-xml-0.41.0.txt](licenses/sidecar/quick-xml-0.41.0.txt) |
| `quinn` | `0.11.11` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/quinn-0.11.11.txt](licenses/sidecar/quinn-0.11.11.txt) |
| `quinn-proto` | `0.11.16` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/quinn-proto-0.11.16.txt](licenses/sidecar/quinn-proto-0.11.16.txt) |
| `quinn-udp` | `0.5.15` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/quinn-udp-0.5.15.txt](licenses/sidecar/quinn-udp-0.5.15.txt) |
| `quote` | `1.0.45` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/quote-1.0.45.txt](licenses/sidecar/quote-1.0.45.txt) |
| `r-efi` | `5.3.0` | Apache-2.0 / MIT / GPL | COPYRIGHT: (ordered alphabetically) | [licenses/sidecar/r-efi-5.3.0.txt](licenses/sidecar/r-efi-5.3.0.txt) |
| `r-efi` | `6.0.0` | Apache-2.0 / MIT / GPL | COPYRIGHT: (ordered alphabetically) | [licenses/sidecar/r-efi-6.0.0.txt](licenses/sidecar/r-efi-6.0.0.txt) |
| `rand` | `0.10.2` | Apache-2.0 / MIT | Copyrights in the Rand project are retained by their contributors. No | [licenses/sidecar/rand-0.10.2.txt](licenses/sidecar/rand-0.10.2.txt) |
| `rand` | `0.8.6` | Apache-2.0 / MIT | Copyrights in the Rand project are retained by their contributors. No | [licenses/sidecar/rand-0.8.6.txt](licenses/sidecar/rand-0.8.6.txt) |
| `rand` | `0.9.4` | Apache-2.0 / MIT | Copyrights in the Rand project are retained by their contributors. No | [licenses/sidecar/rand-0.9.4.txt](licenses/sidecar/rand-0.9.4.txt) |
| `rand_chacha` | `0.3.1` | Apache-2.0 / MIT | Copyrights in the Rand project are retained by their contributors. No | [licenses/sidecar/rand_chacha-0.3.1.txt](licenses/sidecar/rand_chacha-0.3.1.txt) |
| `rand_chacha` | `0.9.0` | Apache-2.0 / MIT | Copyrights in the Rand project are retained by their contributors. No | [licenses/sidecar/rand_chacha-0.9.0.txt](licenses/sidecar/rand_chacha-0.9.0.txt) |
| `rand_core` | `0.10.1` | Apache-2.0 / MIT | Copyrights in the Rand project are retained by their contributors. No | [licenses/sidecar/rand_core-0.10.1.txt](licenses/sidecar/rand_core-0.10.1.txt) |
| `rand_core` | `0.6.4` | Apache-2.0 / MIT | Copyrights in the Rand project are retained by their contributors. No | [licenses/sidecar/rand_core-0.6.4.txt](licenses/sidecar/rand_core-0.6.4.txt) |
| `rand_core` | `0.9.5` | Apache-2.0 / MIT | Copyrights in the Rand project are retained by their contributors. No | [licenses/sidecar/rand_core-0.9.5.txt](licenses/sidecar/rand_core-0.9.5.txt) |
| `rand_pcg` | `0.10.2` | Apache-2.0 / MIT | Copyrights in the Rand project are retained by their contributors. No | [licenses/sidecar/rand_pcg-0.10.2.txt](licenses/sidecar/rand_pcg-0.10.2.txt) |
| `rangemap` | `1.7.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/rangemap-1.7.1.txt](licenses/sidecar/rangemap-1.7.1.txt) |
| `rayon` | `1.12.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/rayon-1.12.0.txt](licenses/sidecar/rayon-1.12.0.txt) |
| `rayon-core` | `1.13.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/rayon-core-1.13.0.txt](licenses/sidecar/rayon-core-1.13.0.txt) |
| `redox_syscall` | `0.5.18` | MIT | Copyright (c) 2017 Redox OS Developers | [licenses/sidecar/redox_syscall-0.5.18.txt](licenses/sidecar/redox_syscall-0.5.18.txt) |
| `redox_users` | `0.4.6` | MIT | Copyright (c) 2017 Jose Narvaez | [licenses/sidecar/redox_users-0.4.6.txt](licenses/sidecar/redox_users-0.4.6.txt) |
| `ref-cast` | `1.0.27` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/ref-cast-1.0.27.txt](licenses/sidecar/ref-cast-1.0.27.txt) |
| `ref-cast-impl` | `1.0.27` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/ref-cast-impl-1.0.27.txt](licenses/sidecar/ref-cast-impl-1.0.27.txt) |
| `referencing` | `0.33.0` | MIT | Copyright (c) 2020-2025 Dmitry Dygalo | [licenses/sidecar/referencing-0.33.0.txt](licenses/sidecar/referencing-0.33.0.txt) |
| `regalloc2` | `0.15.2` | Apache-2.0 | copyright notice that is included in or attached to the work | [licenses/sidecar/regalloc2-0.15.2.txt](licenses/sidecar/regalloc2-0.15.2.txt) |
| `regex` | `1.12.3` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/regex-1.12.3.txt](licenses/sidecar/regex-1.12.3.txt) |
| `regex-automata` | `0.4.14` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/regex-automata-0.4.14.txt](licenses/sidecar/regex-automata-0.4.14.txt) |
| `regex-syntax` | `0.8.10` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/regex-syntax-0.8.10.txt](licenses/sidecar/regex-syntax-0.8.10.txt) |
| `reqwest` | `0.12.28` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/reqwest-0.12.28.txt](licenses/sidecar/reqwest-0.12.28.txt) |
| `ring` | `0.17.14` | Apache-2.0 / MIT / BSD | copyright notice that is included in or attached to the work | [licenses/sidecar/ring-0.17.14.txt](licenses/sidecar/ring-0.17.14.txt) |
| `rustc-demangle` | `0.1.28` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/rustc-demangle-0.1.28.txt](licenses/sidecar/rustc-demangle-0.1.28.txt) |
| `rustc-hash` | `1.1.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/rustc-hash-1.1.0.txt](licenses/sidecar/rustc-hash-1.1.0.txt) |
| `rustc-hash` | `2.1.3` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/rustc-hash-2.1.3.txt](licenses/sidecar/rustc-hash-2.1.3.txt) |
| `rustix` | `0.38.44` | Apache-2.0 / MIT | Copyrights in the `rustix` project are retained by their contributors. | [licenses/sidecar/rustix-0.38.44.txt](licenses/sidecar/rustix-0.38.44.txt) |
| `rustix` | `1.1.4` | Apache-2.0 / MIT | Copyrights in the `rustix` project are retained by their contributors. | [licenses/sidecar/rustix-1.1.4.txt](licenses/sidecar/rustix-1.1.4.txt) |
| `rustls` | `0.23.40` | Apache-2.0 / MIT / ISC | copyright notice that is included in or attached to the work | [licenses/sidecar/rustls-0.23.40.txt](licenses/sidecar/rustls-0.23.40.txt) |
| `rustls-pki-types` | `1.14.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/rustls-pki-types-1.14.1.txt](licenses/sidecar/rustls-pki-types-1.14.1.txt) |
| `rustls-webpki` | `0.103.13` | see license text | Copyright 2015 Brian Smith. | [licenses/sidecar/rustls-webpki-0.103.13.txt](licenses/sidecar/rustls-webpki-0.103.13.txt) |
| `rustversion` | `1.0.22` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/rustversion-1.0.22.txt](licenses/sidecar/rustversion-1.0.22.txt) |
| `ryu` | `1.0.23` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/ryu-1.0.23.txt](licenses/sidecar/ryu-1.0.23.txt) |
| `same-file` | `1.0.6` | MIT / Unlicense | Copyright (c) 2017 Andrew Gallant | [licenses/sidecar/same-file-1.0.6.txt](licenses/sidecar/same-file-1.0.6.txt) |
| `scoped-tls` | `1.0.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/scoped-tls-1.0.1.txt](licenses/sidecar/scoped-tls-1.0.1.txt) |
| `scopeguard` | `1.2.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/scopeguard-1.2.0.txt](licenses/sidecar/scopeguard-1.2.0.txt) |
| `scraper` | `0.20.0` | see license text | Copyright © 2016, June McEnroe <june@causal.agency> | [licenses/sidecar/scraper-0.20.0.txt](licenses/sidecar/scraper-0.20.0.txt) |
| `seccompiler` | `0.5.0` | Apache-2.0 / BSD | copyright notice that is included in or attached to the work | [licenses/sidecar/seccompiler-0.5.0.txt](licenses/sidecar/seccompiler-0.5.0.txt) |
| `secret-service` | `5.1.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/secret-service-5.1.0.txt](licenses/sidecar/secret-service-5.1.0.txt) |
| `security-framework` | `3.7.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/security-framework-3.7.0.txt](licenses/sidecar/security-framework-3.7.0.txt) |
| `security-framework-sys` | `2.17.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/security-framework-sys-2.17.0.txt](licenses/sidecar/security-framework-sys-2.17.0.txt) |
| `selectors` | `0.25.0` | MPL-2.0 / GPL | see license text | [licenses/sidecar/selectors-0.25.0.txt](licenses/sidecar/selectors-0.25.0.txt) |
| `semver` | `1.0.28` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/semver-1.0.28.txt](licenses/sidecar/semver-1.0.28.txt) |
| `serde` | `1.0.228` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/serde-1.0.228.txt](licenses/sidecar/serde-1.0.228.txt) |
| `serde_core` | `1.0.228` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/serde_core-1.0.228.txt](licenses/sidecar/serde_core-1.0.228.txt) |
| `serde_derive` | `1.0.228` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/serde_derive-1.0.228.txt](licenses/sidecar/serde_derive-1.0.228.txt) |
| `serde_json` | `1.0.150` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/serde_json-1.0.150.txt](licenses/sidecar/serde_json-1.0.150.txt) |
| `serde_plain` | `1.0.2` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/serde_plain-1.0.2.txt](licenses/sidecar/serde_plain-1.0.2.txt) |
| `serde_repr` | `0.1.21` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/serde_repr-0.1.21.txt](licenses/sidecar/serde_repr-0.1.21.txt) |
| `serde_spanned` | `0.6.9` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/serde_spanned-0.6.9.txt](licenses/sidecar/serde_spanned-0.6.9.txt) |
| `serde_spanned` | `1.1.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/serde_spanned-1.1.1.txt](licenses/sidecar/serde_spanned-1.1.1.txt) |
| `serde_urlencoded` | `0.7.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/serde_urlencoded-0.7.1.txt](licenses/sidecar/serde_urlencoded-0.7.1.txt) |
| `servo_arc` | `0.3.0` | Apache-2.0 / MIT | Copyright (c) <year> <copyright holders> | [licenses/sidecar/servo_arc-0.3.0.txt](licenses/sidecar/servo_arc-0.3.0.txt) |
| `sha1` | `0.10.6` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/sha1-0.10.6.txt](licenses/sidecar/sha1-0.10.6.txt) |
| `sha2` | `0.10.9` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/sha2-0.10.9.txt](licenses/sidecar/sha2-0.10.9.txt) |
| `sharded-slab` | `0.1.7` | MIT | Copyright (c) 2019 Eliza Weisman | [licenses/sidecar/sharded-slab-0.1.7.txt](licenses/sidecar/sharded-slab-0.1.7.txt) |
| `shlex` | `1.3.0` | Apache-2.0 / MIT | Copyright 2015 Nicholas Allegra (comex). | [licenses/sidecar/shlex-1.3.0.txt](licenses/sidecar/shlex-1.3.0.txt) |
| `signal-hook-registry` | `1.4.8` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/signal-hook-registry-1.4.8.txt](licenses/sidecar/signal-hook-registry-1.4.8.txt) |
| `simd-adler32` | `0.3.9` | MIT | Copyright (c) [2021] [Marvin Countryman] | [licenses/sidecar/simd-adler32-0.3.9.txt](licenses/sidecar/simd-adler32-0.3.9.txt) |
| `siphasher` | `0.3.11` | Apache-2.0 / MIT | Copyright 2012-2016 The Rust Project Developers. | [licenses/sidecar/siphasher-0.3.11.txt](licenses/sidecar/siphasher-0.3.11.txt) |
| `siphasher` | `1.0.3` | Apache-2.0 / MIT | Copyright 2012-2016 The Rust Project Developers. | [licenses/sidecar/siphasher-1.0.3.txt](licenses/sidecar/siphasher-1.0.3.txt) |
| `slab` | `0.4.12` | MIT | Copyright (c) 2019 Carl Lerche | [licenses/sidecar/slab-0.4.12.txt](licenses/sidecar/slab-0.4.12.txt) |
| `smallvec` | `1.15.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/smallvec-1.15.1.txt](licenses/sidecar/smallvec-1.15.1.txt) |
| `snafu` | `0.8.9` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/snafu-0.8.9.txt](licenses/sidecar/snafu-0.8.9.txt) |
| `snafu-derive` | `0.8.9` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/snafu-derive-0.8.9.txt](licenses/sidecar/snafu-derive-0.8.9.txt) |
| `socket2` | `0.6.4` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/socket2-0.6.4.txt](licenses/sidecar/socket2-0.6.4.txt) |
| `socks` | `0.3.4` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/socks-0.3.4.txt](licenses/sidecar/socks-0.3.4.txt) |
| `stable_deref_trait` | `1.2.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/stable_deref_trait-1.2.1.txt](licenses/sidecar/stable_deref_trait-1.2.1.txt) |
| `string_cache` | `0.8.9` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/string_cache-0.8.9.txt](licenses/sidecar/string_cache-0.8.9.txt) |
| `string_cache_codegen` | `0.5.4` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/string_cache_codegen-0.5.4.txt](licenses/sidecar/string_cache_codegen-0.5.4.txt) |
| `strsim` | `0.11.1` | MIT | Copyright (c) 2015 Danny Guo | [licenses/sidecar/strsim-0.11.1.txt](licenses/sidecar/strsim-0.11.1.txt) |
| `subtle` | `2.6.1` | BSD | Copyright (c) 2016-2017 Isis Agora Lovecruft, Henry de Valence. All rights reserved. | [licenses/sidecar/subtle-2.6.1.txt](licenses/sidecar/subtle-2.6.1.txt) |
| `syn` | `2.0.117` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/syn-2.0.117.txt](licenses/sidecar/syn-2.0.117.txt) |
| `syn` | `3.0.3` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/syn-3.0.3.txt](licenses/sidecar/syn-3.0.3.txt) |
| `sync_wrapper` | `1.0.2` | Apache-2.0 | copyright notice that is included in or attached to the work | [licenses/sidecar/sync_wrapper-1.0.2.txt](licenses/sidecar/sync_wrapper-1.0.2.txt) |
| `synstructure` | `0.13.2` | MIT | Copyright 2016 Nika Layzell | [licenses/sidecar/synstructure-0.13.2.txt](licenses/sidecar/synstructure-0.13.2.txt) |
| `system-configuration` | `0.7.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/system-configuration-0.7.0.txt](licenses/sidecar/system-configuration-0.7.0.txt) |
| `system-configuration-sys` | `0.6.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/system-configuration-sys-0.6.0.txt](licenses/sidecar/system-configuration-sys-0.6.0.txt) |
| `system-deps` | `7.0.8` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/system-deps-7.0.8.txt](licenses/sidecar/system-deps-7.0.8.txt) |
| `tar` | `0.4.46` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/tar-0.4.46.txt](licenses/sidecar/tar-0.4.46.txt) |
| `target-lexicon` | `0.13.5` | Apache-2.0 | copyright notice that is included in or attached to the work | [licenses/sidecar/target-lexicon-0.13.5.txt](licenses/sidecar/target-lexicon-0.13.5.txt) |
| `tempfile` | `3.27.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/tempfile-3.27.0.txt](licenses/sidecar/tempfile-3.27.0.txt) |
| `tendril` | `0.4.3` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/tendril-0.4.3.txt](licenses/sidecar/tendril-0.4.3.txt) |
| `termcolor` | `1.4.1` | MIT / Unlicense | Copyright (c) 2015 Andrew Gallant | [licenses/sidecar/termcolor-1.4.1.txt](licenses/sidecar/termcolor-1.4.1.txt) |
| `thiserror` | `1.0.69` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/thiserror-1.0.69.txt](licenses/sidecar/thiserror-1.0.69.txt) |
| `thiserror` | `2.0.18` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/thiserror-2.0.18.txt](licenses/sidecar/thiserror-2.0.18.txt) |
| `thiserror-impl` | `1.0.69` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/thiserror-impl-1.0.69.txt](licenses/sidecar/thiserror-impl-1.0.69.txt) |
| `thiserror-impl` | `2.0.18` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/thiserror-impl-2.0.18.txt](licenses/sidecar/thiserror-impl-2.0.18.txt) |
| `thread_local` | `1.1.9` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/thread_local-1.1.9.txt](licenses/sidecar/thread_local-1.1.9.txt) |
| `tiktoken-rs` | `0.6.0` | MIT | Copyright (c) <year> <copyright holders> | [licenses/sidecar/tiktoken-rs-0.6.0.txt](licenses/sidecar/tiktoken-rs-0.6.0.txt) |
| `time` | `0.3.49` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/time-0.3.49.txt](licenses/sidecar/time-0.3.49.txt) |
| `time-core` | `0.1.9` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/time-core-0.1.9.txt](licenses/sidecar/time-core-0.1.9.txt) |
| `time-macros` | `0.2.29` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/time-macros-0.2.29.txt](licenses/sidecar/time-macros-0.2.29.txt) |
| `tinystr` | `0.8.3` | MIT | COPYRIGHT AND PERMISSION NOTICE | [licenses/sidecar/tinystr-0.8.3.txt](licenses/sidecar/tinystr-0.8.3.txt) |
| `tinytemplate` | `1.2.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/tinytemplate-1.2.1.txt](licenses/sidecar/tinytemplate-1.2.1.txt) |
| `tinyvec` | `1.11.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/tinyvec-1.11.0.txt](licenses/sidecar/tinyvec-1.11.0.txt) |
| `tinyvec_macros` | `0.1.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/tinyvec_macros-0.1.1.txt](licenses/sidecar/tinyvec_macros-0.1.1.txt) |
| `tokio` | `1.52.3` | MIT | Copyright (c) Tokio Contributors | [licenses/sidecar/tokio-1.52.3.txt](licenses/sidecar/tokio-1.52.3.txt) |
| `tokio-macros` | `2.7.0` | MIT | Copyright (c) 2019 Yoshua Wuyts | [licenses/sidecar/tokio-macros-2.7.0.txt](licenses/sidecar/tokio-macros-2.7.0.txt) |
| `tokio-rustls` | `0.26.4` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/tokio-rustls-0.26.4.txt](licenses/sidecar/tokio-rustls-0.26.4.txt) |
| `tokio-stream` | `0.1.19` | MIT | Copyright (c) Tokio Contributors | [licenses/sidecar/tokio-stream-0.1.19.txt](licenses/sidecar/tokio-stream-0.1.19.txt) |
| `tokio-util` | `0.7.18` | MIT | Copyright (c) Tokio Contributors | [licenses/sidecar/tokio-util-0.7.18.txt](licenses/sidecar/tokio-util-0.7.18.txt) |
| `toml` | `0.8.23` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/toml-0.8.23.txt](licenses/sidecar/toml-0.8.23.txt) |
| `toml` | `0.9.12+spec-1.1.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/toml-0.9.12+spec-1.1.0.txt](licenses/sidecar/toml-0.9.12+spec-1.1.0.txt) |
| `toml` | `1.1.4+spec-1.1.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/toml-1.1.4+spec-1.1.0.txt](licenses/sidecar/toml-1.1.4+spec-1.1.0.txt) |
| `toml_datetime` | `0.6.11` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/toml_datetime-0.6.11.txt](licenses/sidecar/toml_datetime-0.6.11.txt) |
| `toml_datetime` | `0.7.5+spec-1.1.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/toml_datetime-0.7.5+spec-1.1.0.txt](licenses/sidecar/toml_datetime-0.7.5+spec-1.1.0.txt) |
| `toml_datetime` | `1.1.1+spec-1.1.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/toml_datetime-1.1.1+spec-1.1.0.txt](licenses/sidecar/toml_datetime-1.1.1+spec-1.1.0.txt) |
| `toml_edit` | `0.22.27` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/toml_edit-0.22.27.txt](licenses/sidecar/toml_edit-0.22.27.txt) |
| `toml_edit` | `0.25.13+spec-1.1.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/toml_edit-0.25.13+spec-1.1.0.txt](licenses/sidecar/toml_edit-0.25.13+spec-1.1.0.txt) |
| `toml_parser` | `1.1.3+spec-1.1.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/toml_parser-1.1.3+spec-1.1.0.txt](licenses/sidecar/toml_parser-1.1.3+spec-1.1.0.txt) |
| `toml_write` | `0.1.2` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/toml_write-0.1.2.txt](licenses/sidecar/toml_write-0.1.2.txt) |
| `toml_writer` | `1.1.2+spec-1.1.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/toml_writer-1.1.2+spec-1.1.0.txt](licenses/sidecar/toml_writer-1.1.2+spec-1.1.0.txt) |
| `tonic` | `0.14.6` | MIT | Copyright (c) 2025 Lucio Franco | [licenses/sidecar/tonic-0.14.6.txt](licenses/sidecar/tonic-0.14.6.txt) |
| `tonic-prost` | `0.14.6` | MIT | Copyright (c) <year> <copyright holders> | [licenses/sidecar/tonic-prost-0.14.6.txt](licenses/sidecar/tonic-prost-0.14.6.txt) |
| `tough` | `0.24.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/tough-0.24.0.txt](licenses/sidecar/tough-0.24.0.txt) |
| `tower` | `0.5.3` | MIT | Copyright (c) 2019 Tower Contributors | [licenses/sidecar/tower-0.5.3.txt](licenses/sidecar/tower-0.5.3.txt) |
| `tower-http` | `0.6.11` | MIT | Copyright (c) 2019-2021 Tower Contributors | [licenses/sidecar/tower-http-0.6.11.txt](licenses/sidecar/tower-http-0.6.11.txt) |
| `tower-layer` | `0.3.3` | MIT | Copyright (c) 2019 Tower Contributors | [licenses/sidecar/tower-layer-0.3.3.txt](licenses/sidecar/tower-layer-0.3.3.txt) |
| `tower-service` | `0.3.3` | MIT | Copyright (c) 2019 Tower Contributors | [licenses/sidecar/tower-service-0.3.3.txt](licenses/sidecar/tower-service-0.3.3.txt) |
| `tracing` | `0.1.44` | MIT | Copyright (c) 2019 Tokio Contributors | [licenses/sidecar/tracing-0.1.44.txt](licenses/sidecar/tracing-0.1.44.txt) |
| `tracing-attributes` | `0.1.31` | MIT | Copyright (c) 2019 Tokio Contributors | [licenses/sidecar/tracing-attributes-0.1.31.txt](licenses/sidecar/tracing-attributes-0.1.31.txt) |
| `tracing-core` | `0.1.36` | MIT | Copyright (c) 2019 Tokio Contributors | [licenses/sidecar/tracing-core-0.1.36.txt](licenses/sidecar/tracing-core-0.1.36.txt) |
| `tracing-log` | `0.2.0` | MIT | Copyright (c) 2019 Tokio Contributors | [licenses/sidecar/tracing-log-0.2.0.txt](licenses/sidecar/tracing-log-0.2.0.txt) |
| `tracing-subscriber` | `0.3.23` | MIT | Copyright (c) 2019 Tokio Contributors | [licenses/sidecar/tracing-subscriber-0.3.23.txt](licenses/sidecar/tracing-subscriber-0.3.23.txt) |
| `try-lock` | `0.2.5` | MIT | Copyright (c) 2018-2023 Sean McArthur | [licenses/sidecar/try-lock-0.2.5.txt](licenses/sidecar/try-lock-0.2.5.txt) |
| `tungstenite` | `0.28.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/tungstenite-0.28.0.txt](licenses/sidecar/tungstenite-0.28.0.txt) |
| `type1-encoding-parser` | `0.1.1` | MIT | Copyright (c) <year> <copyright holders> | [licenses/sidecar/type1-encoding-parser-0.1.1.txt](licenses/sidecar/type1-encoding-parser-0.1.1.txt) |
| `typed-path` | `0.9.3` | Apache-2.0 / MIT | Copyright (c) <year> <copyright holders> | [licenses/sidecar/typed-path-0.9.3.txt](licenses/sidecar/typed-path-0.9.3.txt) |
| `typenum` | `1.20.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/typenum-1.20.1.txt](licenses/sidecar/typenum-1.20.1.txt) |
| `uds_windows` | `1.2.1` | MIT | Copyright (c) Microsoft Corporation. All rights reserved. | [licenses/sidecar/uds_windows-1.2.1.txt](licenses/sidecar/uds_windows-1.2.1.txt) |
| `unicode-ident` | `1.0.24` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/unicode-ident-1.0.24.txt](licenses/sidecar/unicode-ident-1.0.24.txt) |
| `unicode-normalization` | `0.1.25` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/unicode-normalization-0.1.25.txt](licenses/sidecar/unicode-normalization-0.1.25.txt) |
| `unicode-segmentation` | `1.13.3` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/unicode-segmentation-1.13.3.txt](licenses/sidecar/unicode-segmentation-1.13.3.txt) |
| `unicode-width` | `0.2.2` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/unicode-width-0.2.2.txt](licenses/sidecar/unicode-width-0.2.2.txt) |
| `unicode-xid` | `0.2.6` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/unicode-xid-0.2.6.txt](licenses/sidecar/unicode-xid-0.2.6.txt) |
| `universal-hash` | `0.5.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/universal-hash-0.5.1.txt](licenses/sidecar/universal-hash-0.5.1.txt) |
| `untrusted` | `0.7.1` | see license text | see license text | [licenses/sidecar/untrusted-0.7.1.txt](licenses/sidecar/untrusted-0.7.1.txt) |
| `untrusted` | `0.9.0` | see license text | see license text | [licenses/sidecar/untrusted-0.9.0.txt](licenses/sidecar/untrusted-0.9.0.txt) |
| `ureq` | `2.12.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/ureq-2.12.1.txt](licenses/sidecar/ureq-2.12.1.txt) |
| `ureq` | `3.3.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/ureq-3.3.0.txt](licenses/sidecar/ureq-3.3.0.txt) |
| `ureq-proto` | `0.6.0` | MIT | Copyright 2022 Martin Algesten | [licenses/sidecar/ureq-proto-0.6.0.txt](licenses/sidecar/ureq-proto-0.6.0.txt) |
| `url` | `2.5.8` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/url-2.5.8.txt](licenses/sidecar/url-2.5.8.txt) |
| `utf-8` | `0.7.6` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/utf-8-0.7.6.txt](licenses/sidecar/utf-8-0.7.6.txt) |
| `utf8-zero` | `0.8.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/utf8-zero-0.8.1.txt](licenses/sidecar/utf8-zero-0.8.1.txt) |
| `utf8_iter` | `1.0.4` | Apache-2.0 / MIT | Copyright Mozilla Foundation | [licenses/sidecar/utf8_iter-1.0.4.txt](licenses/sidecar/utf8_iter-1.0.4.txt) |
| `uuid` | `1.24.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/uuid-1.24.0.txt](licenses/sidecar/uuid-1.24.0.txt) |
| `uuid-simd` | `0.8.0` | MIT | Copyright (c) <year> <copyright holders> | [licenses/sidecar/uuid-simd-0.8.0.txt](licenses/sidecar/uuid-simd-0.8.0.txt) |
| `valuable` | `0.1.1` | MIT | Copyright (c) <year> <copyright holders> | [licenses/sidecar/valuable-0.1.1.txt](licenses/sidecar/valuable-0.1.1.txt) |
| `version-compare` | `0.2.1` | MIT | Copyright (c) 2017 Tim Visée | [licenses/sidecar/version-compare-0.2.1.txt](licenses/sidecar/version-compare-0.2.1.txt) |
| `version_check` | `0.9.5` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/version_check-0.9.5.txt](licenses/sidecar/version_check-0.9.5.txt) |
| `vsimd` | `0.8.0` | MIT | Copyright (c) <year> <copyright holders> | [licenses/sidecar/vsimd-0.8.0.txt](licenses/sidecar/vsimd-0.8.0.txt) |
| `walkdir` | `2.5.0` | MIT / Unlicense | Copyright (c) 2015 Andrew Gallant | [licenses/sidecar/walkdir-2.5.0.txt](licenses/sidecar/walkdir-2.5.0.txt) |
| `want` | `0.3.1` | MIT | Copyright (c) 2018-2019 Sean McArthur | [licenses/sidecar/want-0.3.1.txt](licenses/sidecar/want-0.3.1.txt) |
| `wasi` | `0.11.1+wasi-snapshot-preview1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/wasi-0.11.1+wasi-snapshot-preview1.txt](licenses/sidecar/wasi-0.11.1+wasi-snapshot-preview1.txt) |
| `wasip2` | `1.0.3+wasi-0.2.9` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/wasip2-1.0.3+wasi-0.2.9.txt](licenses/sidecar/wasip2-1.0.3+wasi-0.2.9.txt) |
| `wasip3` | `0.4.0+wasi-0.3.0-rc-2026-01-06` | Apache-2.0 / MIT | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/wasip3-0.4.0+wasi-0.3.0-rc-2026-01-06.txt](licenses/sidecar/wasip3-0.4.0+wasi-0.3.0-rc-2026-01-06.txt) |
| `wasm-bindgen` | `0.2.122` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/wasm-bindgen-0.2.122.txt](licenses/sidecar/wasm-bindgen-0.2.122.txt) |
| `wasm-bindgen-futures` | `0.4.72` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/wasm-bindgen-futures-0.4.72.txt](licenses/sidecar/wasm-bindgen-futures-0.4.72.txt) |
| `wasm-bindgen-macro` | `0.2.122` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/wasm-bindgen-macro-0.2.122.txt](licenses/sidecar/wasm-bindgen-macro-0.2.122.txt) |
| `wasm-bindgen-macro-support` | `0.2.122` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/wasm-bindgen-macro-support-0.2.122.txt](licenses/sidecar/wasm-bindgen-macro-support-0.2.122.txt) |
| `wasm-bindgen-shared` | `0.2.122` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/wasm-bindgen-shared-0.2.122.txt](licenses/sidecar/wasm-bindgen-shared-0.2.122.txt) |
| `wasm-compose` | `0.248.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/wasm-compose-0.248.0.txt](licenses/sidecar/wasm-compose-0.248.0.txt) |
| `wasm-encoder` | `0.244.0` | Apache-2.0 / MIT | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/wasm-encoder-0.244.0.txt](licenses/sidecar/wasm-encoder-0.244.0.txt) |
| `wasm-encoder` | `0.248.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/wasm-encoder-0.248.0.txt](licenses/sidecar/wasm-encoder-0.248.0.txt) |
| `wasm-encoder` | `0.256.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/wasm-encoder-0.256.0.txt](licenses/sidecar/wasm-encoder-0.256.0.txt) |
| `wasm-metadata` | `0.244.0` | Apache-2.0 / MIT | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/wasm-metadata-0.244.0.txt](licenses/sidecar/wasm-metadata-0.244.0.txt) |
| `wasm-streams` | `0.4.2` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/wasm-streams-0.4.2.txt](licenses/sidecar/wasm-streams-0.4.2.txt) |
| `wasmparser` | `0.244.0` | Apache-2.0 / MIT | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/wasmparser-0.244.0.txt](licenses/sidecar/wasmparser-0.244.0.txt) |
| `wasmparser` | `0.248.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/wasmparser-0.248.0.txt](licenses/sidecar/wasmparser-0.248.0.txt) |
| `wasmparser` | `0.256.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/wasmparser-0.256.0.txt](licenses/sidecar/wasmparser-0.256.0.txt) |
| `wasmprinter` | `0.248.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/wasmprinter-0.248.0.txt](licenses/sidecar/wasmprinter-0.248.0.txt) |
| `wasmtime` | `45.0.3` | Apache-2.0 | copyright notice that is included in or attached to the work | [licenses/sidecar/wasmtime-45.0.3.txt](licenses/sidecar/wasmtime-45.0.3.txt) |
| `wasmtime-environ` | `45.0.3` | Apache-2.0 | copyright notice that is included in or attached to the work | [licenses/sidecar/wasmtime-environ-45.0.3.txt](licenses/sidecar/wasmtime-environ-45.0.3.txt) |
| `wasmtime-internal-cache` | `45.0.3` | Apache-2.0 | copyright notice that is included in or attached to the work | [licenses/sidecar/wasmtime-internal-cache-45.0.3.txt](licenses/sidecar/wasmtime-internal-cache-45.0.3.txt) |
| `wasmtime-internal-component-macro` | `45.0.3` | Apache-2.0 | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/wasmtime-internal-component-macro-45.0.3.txt](licenses/sidecar/wasmtime-internal-component-macro-45.0.3.txt) |
| `wasmtime-internal-component-util` | `45.0.3` | Apache-2.0 | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/wasmtime-internal-component-util-45.0.3.txt](licenses/sidecar/wasmtime-internal-component-util-45.0.3.txt) |
| `wasmtime-internal-core` | `45.0.3` | Apache-2.0 | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/wasmtime-internal-core-45.0.3.txt](licenses/sidecar/wasmtime-internal-core-45.0.3.txt) |
| `wasmtime-internal-cranelift` | `45.0.3` | Apache-2.0 | copyright notice that is included in or attached to the work | [licenses/sidecar/wasmtime-internal-cranelift-45.0.3.txt](licenses/sidecar/wasmtime-internal-cranelift-45.0.3.txt) |
| `wasmtime-internal-fiber` | `45.0.3` | Apache-2.0 | copyright notice that is included in or attached to the work | [licenses/sidecar/wasmtime-internal-fiber-45.0.3.txt](licenses/sidecar/wasmtime-internal-fiber-45.0.3.txt) |
| `wasmtime-internal-jit-debug` | `45.0.3` | Apache-2.0 | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/wasmtime-internal-jit-debug-45.0.3.txt](licenses/sidecar/wasmtime-internal-jit-debug-45.0.3.txt) |
| `wasmtime-internal-jit-icache-coherence` | `45.0.3` | Apache-2.0 | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/wasmtime-internal-jit-icache-coherence-45.0.3.txt](licenses/sidecar/wasmtime-internal-jit-icache-coherence-45.0.3.txt) |
| `wasmtime-internal-unwinder` | `45.0.3` | Apache-2.0 | copyright notice that is included in or attached to the work | [licenses/sidecar/wasmtime-internal-unwinder-45.0.3.txt](licenses/sidecar/wasmtime-internal-unwinder-45.0.3.txt) |
| `wasmtime-internal-versioned-export-macros` | `45.0.3` | Apache-2.0 | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/wasmtime-internal-versioned-export-macros-45.0.3.txt](licenses/sidecar/wasmtime-internal-versioned-export-macros-45.0.3.txt) |
| `wasmtime-internal-winch` | `45.0.3` | Apache-2.0 | copyright notice that is included in or attached to the work | [licenses/sidecar/wasmtime-internal-winch-45.0.3.txt](licenses/sidecar/wasmtime-internal-winch-45.0.3.txt) |
| `wasmtime-internal-wit-bindgen` | `45.0.3` | Apache-2.0 | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/wasmtime-internal-wit-bindgen-45.0.3.txt](licenses/sidecar/wasmtime-internal-wit-bindgen-45.0.3.txt) |
| `wast` | `256.0.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/wast-256.0.0.txt](licenses/sidecar/wast-256.0.0.txt) |
| `wat` | `1.256.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/wat-1.256.0.txt](licenses/sidecar/wat-1.256.0.txt) |
| `wayland-backend` | `0.3.17` | MIT | Copyright (c) 2015 Elinor Berger | [licenses/sidecar/wayland-backend-0.3.17.txt](licenses/sidecar/wayland-backend-0.3.17.txt) |
| `wayland-client` | `0.31.15` | MIT | Copyright (c) 2015 Elinor Berger | [licenses/sidecar/wayland-client-0.31.15.txt](licenses/sidecar/wayland-client-0.31.15.txt) |
| `wayland-protocols` | `0.32.13` | MIT | Copyright (c) 2015 Elinor Berger | [licenses/sidecar/wayland-protocols-0.32.13.txt](licenses/sidecar/wayland-protocols-0.32.13.txt) |
| `wayland-protocols-wlr` | `0.3.12` | MIT | Copyright (c) 2015 Elinor Berger | [licenses/sidecar/wayland-protocols-wlr-0.3.12.txt](licenses/sidecar/wayland-protocols-wlr-0.3.12.txt) |
| `wayland-scanner` | `0.31.11` | MIT | Copyright (c) 2015 Elinor Berger | [licenses/sidecar/wayland-scanner-0.31.11.txt](licenses/sidecar/wayland-scanner-0.31.11.txt) |
| `wayland-server` | `0.31.14` | MIT | Copyright (c) 2015 Elinor Berger | [licenses/sidecar/wayland-server-0.31.14.txt](licenses/sidecar/wayland-server-0.31.14.txt) |
| `wayland-sys` | `0.31.11` | MIT | Copyright (c) 2015 Elinor Berger | [licenses/sidecar/wayland-sys-0.31.11.txt](licenses/sidecar/wayland-sys-0.31.11.txt) |
| `web-sys` | `0.3.99` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/web-sys-0.3.99.txt](licenses/sidecar/web-sys-0.3.99.txt) |
| `web-time` | `1.1.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/web-time-1.1.0.txt](licenses/sidecar/web-time-1.1.0.txt) |
| `webpki-roots` | `0.26.11` | see license text | see license text | [licenses/sidecar/webpki-roots-0.26.11.txt](licenses/sidecar/webpki-roots-0.26.11.txt) |
| `webpki-roots` | `1.0.7` | see license text | see license text | [licenses/sidecar/webpki-roots-1.0.7.txt](licenses/sidecar/webpki-roots-1.0.7.txt) |
| `weezl` | `0.1.12` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/weezl-0.1.12.txt](licenses/sidecar/weezl-0.1.12.txt) |
| `which` | `8.0.4` | MIT | Copyright (c) 2015 fangyuanziti | [licenses/sidecar/which-8.0.4.txt](licenses/sidecar/which-8.0.4.txt) |
| `widestring` | `1.2.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/widestring-1.2.1.txt](licenses/sidecar/widestring-1.2.1.txt) |
| `winapi` | `0.3.9` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/winapi-0.3.9.txt](licenses/sidecar/winapi-0.3.9.txt) |
| `winapi-i686-pc-windows-gnu` | `0.4.0` | Apache-2.0 / MIT | Copyright (c) <year> <copyright holders> | [licenses/sidecar/winapi-i686-pc-windows-gnu-0.4.0.txt](licenses/sidecar/winapi-i686-pc-windows-gnu-0.4.0.txt) |
| `winapi-util` | `0.1.11` | MIT / Unlicense | Copyright (c) 2017 Andrew Gallant | [licenses/sidecar/winapi-util-0.1.11.txt](licenses/sidecar/winapi-util-0.1.11.txt) |
| `winapi-x86_64-pc-windows-gnu` | `0.4.0` | Apache-2.0 / MIT | Copyright (c) <year> <copyright holders> | [licenses/sidecar/winapi-x86_64-pc-windows-gnu-0.4.0.txt](licenses/sidecar/winapi-x86_64-pc-windows-gnu-0.4.0.txt) |
| `winch-codegen` | `45.0.3` | Apache-2.0 | copyright notice that is included in or attached to the work | [licenses/sidecar/winch-codegen-45.0.3.txt](licenses/sidecar/winch-codegen-45.0.3.txt) |
| `windows` | `0.62.2` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/windows-0.62.2.txt](licenses/sidecar/windows-0.62.2.txt) |
| `windows-collections` | `0.3.2` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/windows-collections-0.3.2.txt](licenses/sidecar/windows-collections-0.3.2.txt) |
| `windows-core` | `0.62.2` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/windows-core-0.62.2.txt](licenses/sidecar/windows-core-0.62.2.txt) |
| `windows-future` | `0.3.2` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/windows-future-0.3.2.txt](licenses/sidecar/windows-future-0.3.2.txt) |
| `windows-implement` | `0.60.2` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/windows-implement-0.60.2.txt](licenses/sidecar/windows-implement-0.60.2.txt) |
| `windows-interface` | `0.59.3` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/windows-interface-0.59.3.txt](licenses/sidecar/windows-interface-0.59.3.txt) |
| `windows-link` | `0.2.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/windows-link-0.2.1.txt](licenses/sidecar/windows-link-0.2.1.txt) |
| `windows-native-keyring-store` | `1.1.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/windows-native-keyring-store-1.1.0.txt](licenses/sidecar/windows-native-keyring-store-1.1.0.txt) |
| `windows-numerics` | `0.3.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/windows-numerics-0.3.1.txt](licenses/sidecar/windows-numerics-0.3.1.txt) |
| `windows-registry` | `0.6.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/windows-registry-0.6.1.txt](licenses/sidecar/windows-registry-0.6.1.txt) |
| `windows-result` | `0.4.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/windows-result-0.4.1.txt](licenses/sidecar/windows-result-0.4.1.txt) |
| `windows-strings` | `0.5.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/windows-strings-0.5.1.txt](licenses/sidecar/windows-strings-0.5.1.txt) |
| `windows-sys` | `0.48.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/windows-sys-0.48.0.txt](licenses/sidecar/windows-sys-0.48.0.txt) |
| `windows-sys` | `0.52.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/windows-sys-0.52.0.txt](licenses/sidecar/windows-sys-0.52.0.txt) |
| `windows-sys` | `0.59.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/windows-sys-0.59.0.txt](licenses/sidecar/windows-sys-0.59.0.txt) |
| `windows-sys` | `0.61.2` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/windows-sys-0.61.2.txt](licenses/sidecar/windows-sys-0.61.2.txt) |
| `windows-targets` | `0.48.5` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/windows-targets-0.48.5.txt](licenses/sidecar/windows-targets-0.48.5.txt) |
| `windows-targets` | `0.52.6` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/windows-targets-0.52.6.txt](licenses/sidecar/windows-targets-0.52.6.txt) |
| `windows-threading` | `0.2.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/windows-threading-0.2.1.txt](licenses/sidecar/windows-threading-0.2.1.txt) |
| `windows_aarch64_gnullvm` | `0.48.5` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/windows_aarch64_gnullvm-0.48.5.txt](licenses/sidecar/windows_aarch64_gnullvm-0.48.5.txt) |
| `windows_aarch64_gnullvm` | `0.52.6` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/windows_aarch64_gnullvm-0.52.6.txt](licenses/sidecar/windows_aarch64_gnullvm-0.52.6.txt) |
| `windows_aarch64_msvc` | `0.48.5` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/windows_aarch64_msvc-0.48.5.txt](licenses/sidecar/windows_aarch64_msvc-0.48.5.txt) |
| `windows_aarch64_msvc` | `0.52.6` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/windows_aarch64_msvc-0.52.6.txt](licenses/sidecar/windows_aarch64_msvc-0.52.6.txt) |
| `windows_i686_gnu` | `0.48.5` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/windows_i686_gnu-0.48.5.txt](licenses/sidecar/windows_i686_gnu-0.48.5.txt) |
| `windows_i686_gnu` | `0.52.6` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/windows_i686_gnu-0.52.6.txt](licenses/sidecar/windows_i686_gnu-0.52.6.txt) |
| `windows_i686_gnullvm` | `0.52.6` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/windows_i686_gnullvm-0.52.6.txt](licenses/sidecar/windows_i686_gnullvm-0.52.6.txt) |
| `windows_i686_msvc` | `0.48.5` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/windows_i686_msvc-0.48.5.txt](licenses/sidecar/windows_i686_msvc-0.48.5.txt) |
| `windows_i686_msvc` | `0.52.6` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/windows_i686_msvc-0.52.6.txt](licenses/sidecar/windows_i686_msvc-0.52.6.txt) |
| `windows_x86_64_gnu` | `0.48.5` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/windows_x86_64_gnu-0.48.5.txt](licenses/sidecar/windows_x86_64_gnu-0.48.5.txt) |
| `windows_x86_64_gnu` | `0.52.6` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/windows_x86_64_gnu-0.52.6.txt](licenses/sidecar/windows_x86_64_gnu-0.52.6.txt) |
| `windows_x86_64_gnullvm` | `0.48.5` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/windows_x86_64_gnullvm-0.48.5.txt](licenses/sidecar/windows_x86_64_gnullvm-0.48.5.txt) |
| `windows_x86_64_gnullvm` | `0.52.6` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/windows_x86_64_gnullvm-0.52.6.txt](licenses/sidecar/windows_x86_64_gnullvm-0.52.6.txt) |
| `windows_x86_64_msvc` | `0.48.5` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/windows_x86_64_msvc-0.48.5.txt](licenses/sidecar/windows_x86_64_msvc-0.48.5.txt) |
| `windows_x86_64_msvc` | `0.52.6` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/windows_x86_64_msvc-0.52.6.txt](licenses/sidecar/windows_x86_64_msvc-0.52.6.txt) |
| `winnow` | `0.7.15` | MIT | see license text | [licenses/sidecar/winnow-0.7.15.txt](licenses/sidecar/winnow-0.7.15.txt) |
| `winnow` | `1.0.4` | MIT | see license text | [licenses/sidecar/winnow-1.0.4.txt](licenses/sidecar/winnow-1.0.4.txt) |
| `winreg` | `0.55.0` | MIT | Copyright (c) 2015 Igor Shaula | [licenses/sidecar/winreg-0.55.0.txt](licenses/sidecar/winreg-0.55.0.txt) |
| `wit-bindgen` | `0.51.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/wit-bindgen-0.51.0.txt](licenses/sidecar/wit-bindgen-0.51.0.txt) |
| `wit-bindgen` | `0.57.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/wit-bindgen-0.57.1.txt](licenses/sidecar/wit-bindgen-0.57.1.txt) |
| `wit-bindgen-core` | `0.51.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/wit-bindgen-core-0.51.0.txt](licenses/sidecar/wit-bindgen-core-0.51.0.txt) |
| `wit-bindgen-rust` | `0.51.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/wit-bindgen-rust-0.51.0.txt](licenses/sidecar/wit-bindgen-rust-0.51.0.txt) |
| `wit-bindgen-rust-macro` | `0.51.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/wit-bindgen-rust-macro-0.51.0.txt](licenses/sidecar/wit-bindgen-rust-macro-0.51.0.txt) |
| `wit-component` | `0.244.0` | Apache-2.0 / MIT | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/wit-component-0.244.0.txt](licenses/sidecar/wit-component-0.244.0.txt) |
| `wit-parser` | `0.244.0` | Apache-2.0 / MIT | Copyright [yyyy] [name of copyright owner] | [licenses/sidecar/wit-parser-0.244.0.txt](licenses/sidecar/wit-parser-0.244.0.txt) |
| `wit-parser` | `0.248.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/wit-parser-0.248.0.txt](licenses/sidecar/wit-parser-0.248.0.txt) |
| `writeable` | `0.6.3` | MIT | COPYRIGHT AND PERMISSION NOTICE | [licenses/sidecar/writeable-0.6.3.txt](licenses/sidecar/writeable-0.6.3.txt) |
| `xattr` | `1.6.1` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/xattr-1.6.1.txt](licenses/sidecar/xattr-1.6.1.txt) |
| `xcap` | `0.9.8` | Apache-2.0 | copyright notice that is included in or attached to the work | [licenses/sidecar/xcap-0.9.8.txt](licenses/sidecar/xcap-0.9.8.txt) |
| `xcb` | `1.7.0` | MIT | Copyright (c) 2013 James Miller <james@aatch.net> | [licenses/sidecar/xcb-1.7.0.txt](licenses/sidecar/xcb-1.7.0.txt) |
| `xml-rs` | `0.8.29` | MIT | Copyright (c) 2014 Vladimir Matveev | [licenses/sidecar/xml-rs-0.8.29.txt](licenses/sidecar/xml-rs-0.8.29.txt) |
| `xz2` | `0.1.7` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/xz2-0.1.7.txt](licenses/sidecar/xz2-0.1.7.txt) |
| `yoke` | `0.8.2` | MIT | COPYRIGHT AND PERMISSION NOTICE | [licenses/sidecar/yoke-0.8.2.txt](licenses/sidecar/yoke-0.8.2.txt) |
| `yoke-derive` | `0.8.2` | MIT | COPYRIGHT AND PERMISSION NOTICE | [licenses/sidecar/yoke-derive-0.8.2.txt](licenses/sidecar/yoke-derive-0.8.2.txt) |
| `zbus` | `5.18.0` | MIT | Copyright (c) 2024 Zeeshan Ali Khan & zbus contributors | [licenses/sidecar/zbus-5.18.0.txt](licenses/sidecar/zbus-5.18.0.txt) |
| `zbus-secret-service-keyring-store` | `1.0.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/zbus-secret-service-keyring-store-1.0.0.txt](licenses/sidecar/zbus-secret-service-keyring-store-1.0.0.txt) |
| `zbus_macros` | `5.18.0` | MIT | Copyright (c) 2024 Zeeshan Ali Khan & zbus contributors | [licenses/sidecar/zbus_macros-5.18.0.txt](licenses/sidecar/zbus_macros-5.18.0.txt) |
| `zbus_names` | `4.3.4` | MIT | Copyright (c) 2024 Zeeshan Ali Khan & zbus contributors | [licenses/sidecar/zbus_names-4.3.4.txt](licenses/sidecar/zbus_names-4.3.4.txt) |
| `zerocopy` | `0.8.50` | Apache-2.0 / MIT / BSD | copyright notice that is included in or attached to the work | [licenses/sidecar/zerocopy-0.8.50.txt](licenses/sidecar/zerocopy-0.8.50.txt) |
| `zerocopy-derive` | `0.8.50` | Apache-2.0 / MIT / BSD | copyright notice that is included in or attached to the work | [licenses/sidecar/zerocopy-derive-0.8.50.txt](licenses/sidecar/zerocopy-derive-0.8.50.txt) |
| `zerofrom` | `0.1.8` | MIT | COPYRIGHT AND PERMISSION NOTICE | [licenses/sidecar/zerofrom-0.1.8.txt](licenses/sidecar/zerofrom-0.1.8.txt) |
| `zerofrom-derive` | `0.1.7` | MIT | COPYRIGHT AND PERMISSION NOTICE | [licenses/sidecar/zerofrom-derive-0.1.7.txt](licenses/sidecar/zerofrom-derive-0.1.7.txt) |
| `zeroize` | `1.8.2` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/zeroize-1.8.2.txt](licenses/sidecar/zeroize-1.8.2.txt) |
| `zeroize_derive` | `1.5.0` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/zeroize_derive-1.5.0.txt](licenses/sidecar/zeroize_derive-1.5.0.txt) |
| `zerotrie` | `0.2.4` | MIT | COPYRIGHT AND PERMISSION NOTICE | [licenses/sidecar/zerotrie-0.2.4.txt](licenses/sidecar/zerotrie-0.2.4.txt) |
| `zerovec` | `0.11.6` | MIT | COPYRIGHT AND PERMISSION NOTICE | [licenses/sidecar/zerovec-0.11.6.txt](licenses/sidecar/zerovec-0.11.6.txt) |
| `zerovec-derive` | `0.11.3` | MIT | COPYRIGHT AND PERMISSION NOTICE | [licenses/sidecar/zerovec-derive-0.11.3.txt](licenses/sidecar/zerovec-derive-0.11.3.txt) |
| `zip` | `2.4.2` | MIT | Copyright (c) 2014 Mathijs van de Nes | [licenses/sidecar/zip-2.4.2.txt](licenses/sidecar/zip-2.4.2.txt) |
| `zmij` | `1.0.21` | MIT | see license text | [licenses/sidecar/zmij-1.0.21.txt](licenses/sidecar/zmij-1.0.21.txt) |
| `zopfli` | `0.8.3` | Apache-2.0 | copyright notice that is included in or attached to the work | [licenses/sidecar/zopfli-0.8.3.txt](licenses/sidecar/zopfli-0.8.3.txt) |
| `zstd` | `0.13.3` | MIT | Copyright (c) 2016 Alexandre Bury | [licenses/sidecar/zstd-0.13.3.txt](licenses/sidecar/zstd-0.13.3.txt) |
| `zstd-safe` | `7.2.4` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/zstd-safe-7.2.4.txt](licenses/sidecar/zstd-safe-7.2.4.txt) |
| `zstd-sys` | `2.0.16+zstd.1.5.7` | Apache-2.0 / MIT / BSD / GPL | copyright notice that is included in or attached to the work | [licenses/sidecar/zstd-sys-2.0.16+zstd.1.5.7.txt](licenses/sidecar/zstd-sys-2.0.16+zstd.1.5.7.txt) |
| `zune-core` | `0.5.4` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/zune-core-0.5.4.txt](licenses/sidecar/zune-core-0.5.4.txt) |
| `zune-jpeg` | `0.5.15` | Apache-2.0 / MIT | copyright notice that is included in or attached to the work | [licenses/sidecar/zune-jpeg-0.5.15.txt](licenses/sidecar/zune-jpeg-0.5.15.txt) |
| `zvariant` | `5.13.1` | MIT | Copyright (c) 2024 Zeeshan Ali Khan & zbus contributors | [licenses/sidecar/zvariant-5.13.1.txt](licenses/sidecar/zvariant-5.13.1.txt) |
| `zvariant_derive` | `5.13.1` | MIT | Copyright (c) 2024 Zeeshan Ali Khan & zbus contributors | [licenses/sidecar/zvariant_derive-5.13.1.txt](licenses/sidecar/zvariant_derive-5.13.1.txt) |
| `zvariant_utils` | `3.5.0` | MIT | see license text | [licenses/sidecar/zvariant_utils-3.5.0.txt](licenses/sidecar/zvariant_utils-3.5.0.txt) |

## Model catalog

Release archives also include `MODEL-CATALOG-LICENSE.txt` for the bundled model
catalog metadata.
