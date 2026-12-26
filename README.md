**English** | [中文](./README.zh-CN.md)

# DollyGo — VasDolly Multi-Channel APK Builder

![Go](https://img.shields.io/badge/Go-1.24-00ADD8?style=flat&logo=go&logoColor=white)
![License](https://img.shields.io/github/license/DeAikon/DollyGo?style=flat)
![Platform](https://img.shields.io/badge/Platform-macOS%20%7C%20Linux-333?style=flat)
![Dependencies](https://img.shields.io/badge/Dependencies-stdlib%20only-2ea44f?style=flat)
![Version](https://img.shields.io/badge/Version-1.1.0-blue?style=flat)

DollyGo is a single-binary CLI that builds one Android release APK, generates one APK per channel with VasDolly, and verifies every output before reporting success.

- **Language**: Go 1.24 (standard library only; the bundled `VasDolly.jar` is used at runtime)
- **Category**: Android multi-channel APK tool
- **Version**: v1.1.0
- **UI language**: English by default; `--lzh` switches all user-facing text to Chinese
- **Platforms**: macOS and Linux (arm64 / amd64). Windows is not supported because process-group termination is Unix-specific.
- **Target project safety**: DollyGo never edits the target project's source, Gradle files, or signing configuration. Gradle itself still writes build outputs and caches under the project (`<module>/build/`, `.gradle/`) because a release build is performed.

---

## How it works

1. Preflight: project directory, executable `gradlew`, `java`, `git`, and embedded assets.
2. Branch check: only when `-b/--branch` is given and the current branch can be read.
3. Load channels from the built-in list or `-c/--channels-file`, then validate names.
4. Discover every `com.android.application` module and read its `versionName` / `versionCode` through one read-only Gradle init script (one module: used silently; several: interactive choice; zero modules or several with `--yes`: exit `1`).
5. Show project, selected module, commit, and signing information; ask for two confirmations (`--yes` skips both).
6. Run `./gradlew --no-daemon clean <module path>:assembleRelease` for the selected module (root module: `:assembleRelease`).
7. Require the base APK to be V2/V3 signed.
8. Generate channel APKs with VasDolly in parallel batches.
9. Rename each APK to `{prefix}_{channel}_{versionName with . replaced by _}({versionCode}).apk` and move it to the output directory.
10. Verify every APK three ways: embedded channel == requested channel == channel parsed from the filename.

## Requirements

- Go 1.24+ (build only).
- `java` (JDK) and `git` on `PATH`.
- The target project root must contain an executable `gradlew` and at least one `com.android.application` module (zero modules fail with exit `1`; `--yes` requires exactly one; several trigger an interactive choice otherwise).
- The target project must have a working release signing configuration; `assembleRelease` must succeed.
- The base APK is expected at `<module dir>/build/outputs/apk/release/<module name>-release.apk` (e.g. `app/build/outputs/apk/release/app-release.apk`).
- Channel generation requires the base APK to be signed with V2 or V3; a V1-only APK is rejected.

## Install / build

### Download a prebuilt binary

GitHub Releases publish cross-compiled binaries built by the `Release binaries` GitHub Actions workflow (`.github/workflows/release.yml`): `dollygo-darwin-amd64`, `dollygo-darwin-arm64`, `dollygo-linux-amd64`, `dollygo-linux-arm64`, and `SHA256SUMS`.

- Releases page: <https://github.com/DeAikon/DollyGo/releases>
- Latest asset URL base: `https://github.com/DeAikon/DollyGo/releases/latest/download/`
- Version-pinned asset URL base (example): `https://github.com/DeAikon/DollyGo/releases/download/v1.1.0/`

| Asset | Platform | Architecture |
|---|---|---|
| `dollygo-darwin-arm64` | macOS | arm64 (Apple Silicon) |
| `dollygo-darwin-amd64` | macOS | amd64 (Intel) |
| `dollygo-linux-amd64` | Linux | amd64 |
| `dollygo-linux-arm64` | Linux | arm64 |
| `SHA256SUMS` | — | SHA-256 checksums for all assets |

Example (macOS Apple Silicon):

```bash
curl -fLO https://github.com/DeAikon/DollyGo/releases/latest/download/dollygo-darwin-arm64
curl -fLO https://github.com/DeAikon/DollyGo/releases/latest/download/SHA256SUMS
grep ' dollygo-darwin-arm64$' SHA256SUMS | shasum -a 256 -c -
chmod +x dollygo-darwin-arm64
```

On Linux, verify with `sha256sum -c -` instead of `shasum -a 256 -c -`.

If the binary was downloaded through a browser, macOS Gatekeeper may block the first run:

```bash
xattr -d com.apple.quarantine dollygo-darwin-arm64
```

### Build from source

```bash
git clone https://github.com/DeAikon/DollyGo.git
cd DollyGo
go build -o dist/dollygo .
./dist/dollygo --help
```

Cross-compile (static, no CGO; produces the same asset names as GitHub Releases):

```bash
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -o dist/dollygo-darwin-arm64 .
CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -o dist/dollygo-darwin-amd64 .
CGO_ENABLED=0 GOOS=linux  GOARCH=amd64 go build -o dist/dollygo-linux-amd64 .
CGO_ENABLED=0 GOOS=linux  GOARCH=arm64 go build -o dist/dollygo-linux-arm64 .
```

## Acknowledgements

DollyGo uses [Tencent VasDolly](https://github.com/Tencent/VasDolly) to write and read APK channel information. Thanks to the VasDolly project and its contributors for their excellent work.

VasDolly is licensed under the **BSD 3-Clause License**; bundled third-party components may use other licenses (see the [VasDolly LICENSE](https://github.com/Tencent/VasDolly/blob/master/LICENSE) for details).

## Usage

```bash
dollygo -p <project-path> [options]
```

| Option | Required | Default | Description |
|---|---|---|---|
| `-p, --project <path>` | Required in `--yes` mode | — | Project root (directory containing `gradlew`). Without `--yes`, you are prompted when omitted |
| `-c, --channels-file <path>` | No | Built-in list | Channel list file (plain text, one channel per line, `#` comments); overrides the built-in list |
| `-b, --branch <name>` | No | Current branch | Abort with exit `7` when the current branch differs. If the current branch cannot be read, the check is skipped |
| `-o, --output-dir <dir>` | No | `~/multi_channel_build` | Output directory for channel APKs (supports `~`) |
| `--jobs <n>` | No | `min(4, channel count)` | Parallelism; must be `>= 1` and is capped at the channel count |
| `--prefix <name>` | No | Selected module name | APK filename prefix; empty means the selected module name; must not contain `/`, `\`, or whitespace |
| `--yes` | No | Off | Non-interactive; skips both confirmations. Fails with exit `1` if `--project` is missing or the project does not have exactly one application module |
| `--json` | No | Off | Print a single-line JSON summary on **stdout** (on every exit path except `--help`). Default off: stdout is empty |
| `--lzh` | No | Off | Show all user-facing text in Chinese. JSON output is always English |
| `-h, --help` | No | — | Print help to **stdout** and exit `0` (follows the current language) |

Built-in default channels: `Official`, `Xiaomi`, `Oppo`, `Vivo`, `Huawei`, `Honor`, `Tencent`.

Channel names are validated: after trimming, names containing `,`, `/`, or whitespace are rejected, as are duplicate names and an empty channel list (exit `1`).

Channel APK naming: `{prefix}_{channel}_{versionName with . replaced by _}({versionCode}).apk`, e.g. `app_Xiaomi_1_3_2(20260101).apk`.

```bash
# Interactive run (two confirmations)
dollygo -p /path/to/android-project

# Non-interactive full run
dollygo -p /path/to/android-project -o ~/multi_channel_build --yes

# Non-interactive + machine-readable result
dollygo -p /path/to/android-project -b release --yes --json

# Chinese UI
dollygo -p /path/to/android-project --yes --lzh
```

## Exit codes

| Code | Meaning |
|---|---|
| `0` | Success |
| `1` | Preflight failure (missing `java` / `git` / project / `gradlew` / channels file; invalid channel name; empty channel list; `--yes` without `-p`; no application module found; multiple modules with `--yes`; unreadable module version) |
| `2` | Cancelled by the user (answered N; SIGINT / SIGTERM) |
| `3` | Base APK build failed (`assembleRelease`) |
| `4` | Channel generation failed (including a base APK that is not V2/V3 signed, or a missing expected output) |
| `5` | Channel verification failed (read-back value, expected value, and filename do not match) |
| `6` | Internal / unknown error |
| `7` | Branch mismatch |

## Output contract

- **stdout**: empty by default; the **exit code** is the machine signal.
- With `--json`, stdout prints exactly **one line of JSON** on every exit path except `--help` (failures include `error`).
- **stderr**: human-readable progress, spinners, and prompts. Do not scrape stderr for results.
- Progress output uses a Monet-style 256-color scheme on a TTY; color and animation are disabled for non-TTY output or when `NO_COLOR` is set.
- The full Gradle output of the base build is written to `<outputDir>/gradle-build.log` and overwritten on each run.
- Channel APKs are written to `<outputDir>`; files with the same name are overwritten, other existing files are left untouched (the directory is not cleaned).
- JSON keys and `error` values are always English, regardless of `--lzh`.

JSON fields:

| Field | Type | Notes |
|---|---|---|
| `success` | bool | Always present |
| `versionName` | string | App `versionName` |
| `versionCode` | int | App `versionCode` |
| `branch` | string | Current git branch |
| `baseApk` | string | Path to the built release base APK |
| `outputDir` | string | Directory containing the channel APKs |
| `prefix` | string | Filename prefix used (defaults to the selected module name) |
| `channels` | string[] | Channels requested for this run |
| `verified` | string[] | Channels that passed verification (present on success) |
| `jobs` | int | Parallelism used |
| `durationMs` | int | Elapsed time in milliseconds (always present) |
| `error` | string | Present only on failure (English) |

Fields other than `success` and `durationMs` are omitted when empty.

```bash
dollygo -p /path/to/android-project --yes --json
```

## Limitations

- The base APK path is derived as `<module dir>/build/outputs/apk/release/<module name>-release.apk`; a customized release output name (flavor/variant or `archivesBaseName`) is not supported and surfaces as a build failure (exit `3`).
- The tool runs `clean` before `assembleRelease`, so existing build outputs in the target project are removed.
- Only macOS and Linux are supported.
- The tool does not create or modify signing configuration; the target project must already be able to build a signed release APK.

## Releasing

1. Update `const Version` in `internal/cli/cli.go` and the version badges/values in `README.md` and `README.zh-CN.md`.
2. Commit and push the version bump, then create and push tag `vX.Y.Z`.
3. Publish a GitHub Release for the tag. The `Release binaries` GitHub Actions workflow (`.github/workflows/release.yml`) checks out the tag, builds the four binaries, generates `SHA256SUMS`, and uploads them to the release.
4. To attach or refresh assets for an existing release, trigger the workflow manually:

   ```bash
   gh workflow run release.yml --ref main -f tag=vX.Y.Z
   ```

## License

MIT. See [LICENSE](./LICENSE).
