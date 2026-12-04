---
created_on: 2026-09-23 13:04
last_modified: 2026-09-28 14:45
status: current
---

# cyboard-imprint

Diagnostics, tooling, and firmware patches for Cyboard Imprint split mechanical keyboards and dual trackballs on macOS (CLI binary: `mouse-issues`, located in `cli/`).

## Commands
- Build: `just build` (compiles `cli/cmd/mouse-issues` to `bin/mouse-issues`)
- Run CLI: `just run [args...]`
- Run CLI (Agent Mode): `just run-ai [args...]` (`AGENT=1`)
- Test: `just test` (`cd cli && go test -v ./...`)
- Lint: `just vet` (`cd cli && go vet ./...`)
- Format: `just fmt` (`cd cli && go fmt ./...`)
- Check: `just check` (`just vet && just test`)
- Clean generated build and recording outputs: `just clean` (preserves `.tmp/` and its contents)
- Live Diagnose: `just diagnose 15s 40` (recipe arguments are positional; `name=value` is passed as a literal string)
- Live Monitor: `just monitor 40`
- Offline Analysis: `just analyze trackball.ndjson`
- Timeline Analysis: `just timeline trackball.ndjson 30`
- Directional Spikes: `just spikes trackball.ndjson 30`
- Inspect UF2 Header: `just inspect-uf2` (defaults to the prebuilt binary)
- Bootstrap Firmware: `just firmware-bootstrap` -> clones `alexgorbatchev/vial-qmk` (`cyboard` branch) to `./firmware` if missing and updates compilation submodules (`lib/chibios`, `lib/chibios-contrib`, `lib/pico-sdk`, `lib/printf`, `lib/lvgl`)
- Build Firmware: `just firmware-build [variant]` -> refuses uncommitted changes in `firmware/` (outside `bin/`), builds in the fork's CI container (output in `.tmp/firmware-build.log`), copies the UF2 to `firmware/bin/cyboard-imprint-uf2/`, and writes `<uf2>.json` with the firmware commit, version, SHA-256, and build time
- Flash Firmware: `just flash <left|right> [file] [variant] [product] [timeout]` -> refuses a UF2 whose file name is not for `variant`, whose embedded USB identity is not `product` (default `Imprint (Patched)`) on 0x4359:0x0000, or whose SHA-256 does not match its `.json` provenance; waits for `/Volumes/RPI-RP2`, copies, verifies the reconnected keyboard reports the UF2's product and version, and appends the attempt to `docs/internal/flash-log.md`
- Manual firmware build (run in `firmware/`, after `just firmware-bootstrap`): `docker run --rm -v "$PWD":/qmk_firmware -w /qmk_firmware ghcr.io/qmk/qmk_cli@sha256:2dc05fc9f32efebd6b05c2b8676ee548358bc7e151e9dbf4dac6b6eed4513b07 bash -c 'git config --global --add safe.directory /qmk_firmware && make cyboard/imprint/imprint_number_row_5key_bottom_row:vial'` (shows compiler output; produces no provenance, so `just flash` refuses its UF2)

## Setup
- macOS 12.0+ with Accessibility permission enabled for the terminal (required for CoreGraphics event taps during live capture).
- Go 1.26.2+ and `just`.
- Temporary files must use a task-owned child of `.tmp/` within the project root. Remove that child after its last consumer, including on failure and cancellation. `just clean` removes build and recording outputs only; never remove another session's scratch or `.tmp/` itself.

## Conventions
- Output Formatting: All CLI output must be plain text without emojis or ANSI color codes across all modes.
- Tree Rendering: Help screens render using `cobra-help-tree`; register every command and subcommand in `techCatalog` (`cli/cmd/mouse-issues/help.go`).
- Agent Mode (`AGENT=1`): Emit concise key-value pairs or compact bullets via `cli/internal/agent` (`agent.IsAgentMode()`); avoid tables, ASCII boxes, or interactive spinners.
- Hermetic Tests: All Go tests must remain 100% offline and hermetic without requiring macOS hardware or Accessibility permissions (platform-specific code is isolated behind `//go:build darwin` vs `//go:build !darwin`).

## Problem & Hardware Context

The user was experiencing severe mouse cursor teleportation across multiple monitors (main 2560x1440 and secondary 1440x900) while moving softly on a keyboard-integrated trackball. This has been resolved in firmware 0.2.6 via PMW3360 SROM v0x04 upload and DPI clamping.

- **Hardware**: Cyboard Imprint split mechanical keyboard (`VID: 0x4359`, `PID: 0x0000`, Serial: `vial:f64c2b3c`, USB).
- **Architecture**: Dual PixArt PMW3360 optical sensors over SPI connected to Raspberry Pi RP2040 microcontrollers.
- **Physical Layout**: Left half has mouse pointer trackball and is plugged directly into the laptop via USB; Right half has drag-scroll trackball connected via split interconnect cable. Key configuration is `number_row` (numbers, no dedicated physical F-keys) with `5key_bottom_row` (5 modifier keys below ZXCV).
- **Firmware Base**: Vial-QMK fork by Cyboard (`Cyboard-DigitalTailor/vial-qmk`, branch `cyboard`), forked to `alexgorbatchev/vial-qmk`.

## Capture Evidence
- Recorded captures (`trackball.ndjson`, `trackball_post_flash.ndjson`, `live_test.ndjson`) show no true teleports: cursor displacement always matches the CG delta within about 2 points. Jumps come from large raw HID deltas (up to the 8-bit report limit of `-127`) amplified by macOS pointer acceleration, which points at DPI.
- Those captures predate hardware timestamps, per-report HID grouping, and session headers, so their burst counts and intervals are artifacts; only new recordings carry device versions and display layouts.
- Post-patch captures on 0.2.3 (`post_023_2.ndjson` and `post_023_step0.ndjson`) revealed optical "sensor spinout": bursts of 500+ raw counts over 30–35 ms strictly in the negative X direction (left) during gentle thumb wiggling. At 100 DPI, 500 counts in 35 ms equals 5.5 inches of trackball surface travel (more than a full 360° rotation of a 34mm ball, or ~2,000 RPM), which is physically impossible for thumb motion. This was traced to the unpatched factory ROM in the PMW3360 optical sensor, which lacks the official PixArt SROM firmware patch that fixes DSP cross-correlation overflow.
- Resolved in firmware 0.2.6: uploading PixArt PMW3360 SROM v0x04 on boot verified on real hardware to completely eliminate sensor spinout and cursor jumps.
- The keyboard reported `Imprint` version `0.2.0` (unpatched firmware) on 2026-09-24; confirm the flashed build with `mouse-issues device list` before trusting a capture.

## Firmware Fixes
All firmware fixes live in [`alexgorbatchev/vial-qmk`](https://github.com/alexgorbatchev/vial-qmk) (local copy in `./firmware`, branch `cyboard`), mostly in `keyboards/cyboard/cyboard.c`:

1. **DPI step underflow (primary root cause)** — `step_pointer_default_dpi`: upstream decremented the 4-bit `pointer_default_dpi` field with no floor, so DPI down (`LEFT_POINTER_DEFAULT_DPI_REVERSE`, shown in Vial as `User 1`) at step 0 wrapped to step 15 (3,400 DPI under the upstream 400 + 200/step scale). Steps now clamp at 0 and `CHARYBDIS_DEFAULT_DPI_MAX_STEP`; `step_pointer_sniping_dpi` clamps the same way.
2. **DPI scale** — default DPI is 100 + 100 per step, steps 0–9 (100–1,000 DPI), initial step `CHARYBDIS_DEFAULT_DPI_INITIAL_STEP` = 3 (400 DPI). Sniping is 100 + 100 per step, steps 0–3 (100–400 DPI): the PMW3360 sets CPI in 100-count increments (`drivers/sensors/pmw3360.c`), so 50-DPI steps would be rounded down. `_Static_assert`s keep the max steps within their 4-bit and 2-bit fields.
3. **Stale EEPROM steps** — `read_charybdis_config_from_eeprom`: flashing does not wipe the RP2040's emulated EEPROM, so steps above the new maximum are reset to the initial step on boot.
4. **Drag-scroll buffers** — `pointing_device_task_charybdis`: left and right trackballs have separate scroll accumulators (they only interfered when both halves drag-scrolled at once).
5. **Legacy cleanup** — the stale single-hand `g_charybdis_config` and the `CHARYBDIS_CONFIG_SYNC` path are removed; `charybdis_get_pointer_default_dpi(bool is_left)` and `charybdis_get_pointer_sniping_dpi(bool is_left)` read the live per-side config. The no-sync `housekeeping_task_kb` no longer calls `housekeeping_task_user` itself (`quantum/keyboard.c` already does).
6. **Vial keycode names** — the 5key bottom row `vial.json` files carry `customKeycodes`, so Vial shows `L_DPI_INC`/`L_DPI_DEC`/... instead of `User 0`–`User 15`.
7. **USB identity** — product name `Imprint (Patched)` (`keyboards/cyboard/imprint/info.json`) and `device_version` `0.2.6` (`keyboards/cyboard/info.json`); bump the version whenever a new build is flashed so captures stay attributable.
8. **Report clamp** — `tmk_core/protocol/report.h`: `MOUSE_REPORT_XY_MIN` is `INT8_MIN + 1` / `INT16_MIN + 1` (backported from upstream QMK), matching the descriptor logical minimum of -127 / -32767 instead of emitting out-of-range -128 / -32768.
9. **DPI step LED progress bar** — `keyboards/cyboard/cyboard.c`: `rgb_matrix_indicators_advanced_kb` renders a 1.5-second visual progress bar across number row keys when cycling pointer DPI with `User 0`/`User 1` (Left: keys 1 to 5, matrix row 5 cols 4..0; Right: keys 6 to 0, matrix row 12 cols 0..4). The whole 5-key track is framed in 50% intensity white to clearly show boundaries: unfilled keys are 50% white, half-steps (step == 2*k) are light blue (white mixed with blue), and filled steps (step > 2*k) are solid blue. Keys revert to active background RGB animations after 1.5 seconds.
10. **PMW3360 SROM v0x04 firmware upload** — `drivers/sensors/pmw3360.c`: restores the 4,094-byte SROM binary blob removed in upstream QMK commit `43e82ed` (licensing cleanup) and implements `pmw33xx_srom_get_length()` and `pmw33xx_srom_get_byte()`. On boot, both halves upload the firmware to their PMW3360 sensors, fixing the unpatched factory ROM tracking loss that caused "sensor spinout" (continuous bursts of negative X deltas during rapid direction reversals).

First-boot defaults (`eeconfig_init_kb`: left points, right drag-scrolls) only apply to an empty EEPROM.

## Prebuilt Binary Location
- Active binary matching the user's hardware (built by `just firmware-build` from `cyboard` at `afd0a6d5`, `DEVICE_VER 0x0026`; provenance in the `.json` next to it):
  `firmware/bin/cyboard-imprint-uf2/cyboard_imprint_imprint_number_row_5key_bottom_row_vial.uf2`

## Gotchas
- Bootmagic defaults to matrix (0,0), which has no key in the Imprint layouts, and wipes EEPROM (Vial keymap included) via `eeconfig_disable()` -> `imprint_number_row_5key_bottom_row` sets `bootmagic.matrix` [5,5] (physical top-leftmost key) on the left half and `split.bootmagic.matrix` [12,5] (physical top-rightmost key) on the right half in its `info.json`, and overrides `bootmagic_scan()` in `imprint_number_row_5key_bottom_row.c` to skip the EEPROM reset and light the LEDs blue before `bootloader_jump()`; `ws2812_flush()` is asynchronous, so the override waits for the frame and latch time before jumping. Other layouts still need the double-tap reset button.
- A pattern like `firmware/` in `.gitignore` also matches `internal/firmware/` -> anchor root-only ignores with a leading `/` (`internal/firmware` was once silently untracked, breaking clean checkouts).
- Do not re-apply CPI in `charybdis_config_dual_sync_handler` -> QMK already sends the non-local side's CPI to the slave (`pointing_device_set_cpi_on_side` stores `shared_cpi`, `PUT_POINTING_CPI` transfers it, `pointing_handlers_slave` applies it); re-applying it rewrites the sensor CPI every 500 ms sync.
- `CGEventGetTimestamp` returns nanoseconds for posted events on macOS 26 but has been reported to return Mach ticks on Apple Silicon -> `cgTimestampToNanos` in `internal/capture/capture_darwin.go` picks the reading closest to current uptime; `IOHIDValueGetTimeStamp` is always Mach ticks and goes through `mach_timebase_info`.
- IOHIDManager delivers each report element as a separate value -> `reportAssembler` (`internal/capture/assembler.go`) groups values by report timestamp per device; never pair X/Y by arrival order.
- HID reports carry no cursor position -> the analyzer compares HID only with the previous HID report of the same device and CG only with the previous CG event; mixing them fabricates display crossings and sub-millisecond bursts.
- Subcommand `--help` renders the Cobra `Long` field, while the help tree uses `techCatalog` -> update both when a command's behavior changes.
- Adding a new Cobra command without registering it in `techCatalog` (`cmd/mouse-issues/help.go`) -> Command tree rendering misses documentation or fails; always add summary and description entries.
- Live capture commands (`cursor monitor`, `diagnose`) fail on macOS -> Terminal lacks Accessibility permissions; grant in System Settings > Privacy & Security > Accessibility, or use recorded NDJSON files with `cursor analyze`.
- CGO / Darwin framework dependencies fail on Linux CI -> Keep `IOKit` and `ApplicationServices` code isolated in `*_darwin.go` files and maintain stubs in `*_other.go`.

## Boundaries
- Always: automatically record all new instructions in the most appropriate `AGENTS.md` file immediately upon receipt (check with user if existing instructions conflict)
- Always: apply all firmware changes symmetrically to both left and right sides of the keyboard
- Always: update existing tooling to close diagnostic and analysis gaps instead of writing one-off or ad-hoc scripts
- For executable behavior changes, add or update meaningful behavioral tests and apply the coverage scope and metrics in the `programming` skill.
- Select checks by affected inputs under the `programming` skill. Run the aggregate `just check` when its full scope applies or an existing protected gate requires it.
- Always: flash with `just flash <left|right>` so every flash lands in `docs/internal/flash-log.md`; bump `usb.device_version` before building a UF2 that differs from one already flashed
- Ask first: adding new external dependencies, modifying CI workflows in `.github/workflows/`, or making breaking CLI changes
- Never: publish releases, tags, packages, or production deployments automatically without explicit user authorization
- Never: commit compiled binaries (`bin/`), recorded NDJSON captures (`*.ndjson`), or temporary files (`.tmp/`) to git

## References
- `cli/cmd/mouse-issues/help.go` - `techCatalog` command tree definitions
- `cli/internal/capture/` - Darwin vs non-Darwin cursor event capture implementations
- `justfile` - Available recipes and development workflows

