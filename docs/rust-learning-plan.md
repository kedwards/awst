# Learning Rust by rewriting awst

A staged plan for learning Rust by porting this Go CLI. Stages are ordered so
that each one introduces a few new Rust ideas and ends with something that
runs. There is no schedule: move on when a stage's "Done when" list is true.

Assumptions: you are new to Rust, comfortable with this Go codebase, and
writing the code yourself. The goal is learning first and parity second.

## Ground rules

1. **Keep the Go version shipping.** The Rust code lives in `rust/` in this
   repo until cutover. Nothing in the Go tree changes to suit it.
2. **Behaviour is the spec, not the Go code.** Port what a command does, then
   write it the way Rust wants. Line-by-line translation teaches Go with
   semicolons.
3. **Test first.** Translate the Go test cases for a function, watch them fail,
   then implement. The 6 scripts in `test/acceptance/` accept a `BIN` variable,
   so they can check the Rust binary unchanged:

   ```sh
   BIN=rust/target/debug/awst bash test/acceptance/creds.sh
   ```

4. **Write it yourself, then ask for review.** Struggle with the compiler
   before asking an assistant for code. Ask for explanations and critique
   rather than solutions.
5. **Add a crate only when a stage needs it.** Know what it replaces first.
6. **Keep a log.** After each stage, note in `rust/NOTES.md` what surprised
   you and what you would now write differently.

## Best practices to hold throughout

| Topic | Practice |
|---|---|
| Formatting and lints | `cargo fmt --check` and `cargo clippy --all-targets -- -D warnings` pass on every commit |
| Errors | `thiserror` enums in library modules, `anyhow` with `.context(...)` in the command layer |
| Panics | No `unwrap()` outside tests. Use `expect("reason")` only for a true invariant |
| Arguments | Accept `&str`, `&Path` and `&[T]`; return owned values |
| Cloning | Clone freely while learning, then revisit each clone at the end of the stage |
| Types | Make invalid states unrepresentable: `u16` ports, enums for shells and naming schemes |
| Secrets | Never derive `Debug` on a type that holds a token or key; redact by hand or use `secrecy` |
| Unsafe | Avoid it. If a stage needs it, isolate it and add a `// SAFETY:` comment |
| Structure | Thin `main.rs`, logic in `lib.rs` modules. One crate; no workspace until something forces it |
| Output | Data to stdout, everything else to stderr. `eval "$(awst ...)"` depends on it |
| Dependencies | Commit `Cargo.lock`; run `cargo deny check` in CI |

## Stage 0: Toolchain and safety net

**Read:** The Rust Book, chapters 1-3.

**Build**
- `cargo new rust --name awst`, edition 2024, plus a `src/lib.rs`.
- `rust-toolchain.toml` pinning the toolchain, with `rustfmt` and `clippy`.
- `rust-analyzer` in your editor.
- Task targets and a CI job for fmt, clippy and tests, beside the Go job.

**Done when**
- CI runs both languages.
- The acceptance scripts run against the Rust binary and fail for the expected
  reason: the commands do not exist yet.

## Stage 1: Pure functions

**Rust ideas:** ownership and borrowing, `String` vs `&str`, structs, enums,
`match`, `Option`, `Result`, iterators, unit tests.

**Read:** The Book, chapters 4-6, 8, 9, 11 and 13.

**Port**
- Port-forward specs, from `internal/connect/forward.go`
- Target filters, from `internal/runner/dir.go`
- Shell export and unset output, from `internal/creds/exporter.go`
- Instance matching, from `internal/connect/describe.go`

**Watch for**
- Parse ports into `u16` and reject 0. The range check then mostly disappears.
- Go's `%q` and Rust's `{:?}` are not shell quoting. Neither escapes `$` or
  backticks, so a value containing `$(...)` would run inside `eval`. Keep the
  `export X="Y"` format the tests pin, but escape `\`, `"`, `$` and backticks.
- Implement `FromStr` for the shell enum and `Display` for a port forward.

**Done when** the matching Go test cases pass in Rust, and you can explain why
each function borrows or owns each argument.

## Stage 2: Files and errors

**Rust ideas:** modules and visibility, `?`, `From`, custom error enums,
`Path` and `PathBuf`, `BufRead`, `Drop` in place of `defer`.

**Read:** The Book, chapters 7 and 12. Then the `thiserror` docs.

**Port**
- `internal/paths`, `internal/creds/store.go`, `internal/regions`
- Saved connections, from `internal/connect/connfile.go`
- Saved command files, from `internal/runner/script.go`

**Crates:** `thiserror`; `tempfile` for tests.

**Watch for**
- `std::env::set_var` is `unsafe` in edition 2024. Pass environment values in
  as arguments instead of mutating them in tests.
- Set mode `0600` at creation with `OpenOptionsExt::mode`, not afterwards.
- `os.UserConfigDir` in Go returns `~/Library/Application Support` on macOS.
  Match that, or existing Mac users lose their files.
- The command body must survive byte for byte. `str::lines()` drops the
  trailing newline and strips `\r`.

**Done when** a "profile not stored" error can be matched by type, and the
store tests check permissions as well as content.

## Stage 3: First real commands

**Rust ideas:** derive macros, traits you use rather than write, `anyhow`,
exit codes, integration tests.

**Read:** The Command Line Applications in Rust book. Then the `clap` derive
tutorial.

**Port:** `creds use`, `creds list`, `creds clear`, `config`,
`config regions`, `shell init`. Leave `creds store` for stage 6.

**Crates:** `clap` (derive), `anyhow`, `assert_cmd`.

**Watch for**
- Cobra gives you `-v` for version and a `completion` command. Clap defaults to
  `-V`, and completion needs `clap_complete`. The shell wrapper passes both
  through, so keep them.
- `println!` panics on a closed pipe. Use `writeln!` on a locked stdout and
  treat `BrokenPipe` as a clean exit.
- Have commands write to `&mut impl Write`, so tests can capture output.

**Done when** `creds.sh` passes against the Rust binary. This is the first
full slice, so ask for a thorough review here.

## Stage 4: Processes and platforms

**Rust ideas:** `#[cfg(target_os)]`, `std::process::Command`, `serde`, signals.

**Read:** The `serde` derive guide and the `std::process` docs.

**Port:** `list` and `kill`, from `internal/sessions`.

**Crates:** `serde`, `serde_json`, `nix` (signal feature).

**Watch for**
- `/proc/<pid>/cmdline` is bytes, not guaranteed UTF-8. Split on NUL first.
- Keep the scan root a parameter so tests can use a fake `/proc`.
- Keep the `ps` parser compiled everywhere, so its tests run on Linux too.

**Done when** `sessions.sh` passes and CI checks a macOS target.

## Stage 5: Traits, closures and the picker

**Rust ideas:** defining traits, generics vs `dyn`, `Fn`/`FnMut`/`FnOnce`,
lifetimes in signatures.

**Read:** The Book, chapters 10, 15 and 18.

**Port:** Profile and region resolution, from `cmd/resolve.go`, and the
pickers, from `internal/tui/select.go`.

**Crates:** `inquire`. It draws to stderr by default, which `eval` needs. Try
`ratatui` later if you want to learn TUI programming; it is not needed here.

**Watch for**
- The Go `deps` structs hold functions. Start with one small `Prompter` trait
  and a fake implementation, not a trait for everything.
- Model "user cancelled" as its own outcome. It is a clean exit, not a failure.
- Use `std::io::IsTerminal`, and keep the non-interactive errors.

**Done when** every case in `cmd/resolve_test.go` passes without a terminal.

## Stage 6: Async and SSO login

This is the hardest stage. Finish it before touching other AWS commands.

**Rust ideas:** `async`/`await`, futures being lazy, the Tokio runtime, `Send`
bounds, matching on typed SDK errors.

**Read:** The Book, chapter 17. The Tokio tutorial. The AWS SDK for Rust
developer guide, including its unit testing pages.

**Port:** the token cache, `login`, `logout`, then `creds store`.

**Crates:** `tokio`, `aws-config`, `aws-sdk-ssooidc`, `sha1`, `hex`, `jiff`;
`aws-smithy-mocks` for tests.

**Watch for**
- Write the cache with stage 2 techniques before any async code.
- The cache is a contract with other tools: SHA-1 of the session name, the same
  JSON keys, mode `0600`, and an atomic rename.
- The Rust SDK refreshes a token only if `registrationExpiresAt` is also
  present. The Go version does not write it. Add it, and test that Go and Rust
  can each read a file the other wrote.
- Go injects `sleep` and `now`. In Rust, try Tokio's paused test clock, with
  `tokio::time::Instant` for the deadline.
- Try `aws-smithy-mocks` before wrapping SDK clients in your own traits.
- Do not hold a `std::sync::Mutex` guard across an `.await`.

**Done when**
- `login.sh` passes.
- Tests cover pending, slow down, expired and denied.
- A real login works, and the Go binary accepts the resulting token.

## Stage 7: EC2 and SSM

**Rust ideas:** streams and pagination, `JoinSet`, cancellation, `select!`,
`Arc`, child process lifetimes.

**Read:** The Book, chapter 16. The Tokio docs on `select!` and graceful
shutdown.

**Port, in this order**
1. Instance listing, using the SDK paginators
2. `connect` as a single shell
3. `exec`, with its polling loop
4. `connect --forward`, single then multiple ports
5. Background forwards, saved connections and CodeBuild sessions

**Crates:** `aws-sdk-ec2`, `aws-sdk-ssm`, `aws-sdk-codebuild`.

**Watch for**
- `aws-sdk-ec2` is large and slows builds. Add it only now.
- Dropping a future cancels it, but dropping a child process does not kill it.
  Decide who owns each plugin process and what Ctrl+C does.
- Background forwards use `setsid`. That needs `pre_exec`, which is `unsafe`,
  and is likely the only unsafe block in the project. `process_group(0)` is
  safe but does not detach from the terminal in the same way.
- `InvocationDoesNotExist` right after sending means "not yet", not failure.

**Done when** `connect.sh` and `exec.sh` pass, and Ctrl+C on a multi-port
forward leaves nothing behind in `awst list`.

## Stage 8: Remaining commands

By now this should mostly be practice. Try to design each one before looking
at the Go version.

**Port:** `run`, `console`, `sso configure`, `shell install`.

**Crates:** `aws-sdk-sso`, `reqwest`, `url`; `wiremock` for tests.

**Watch for**
- `sso configure` edits the user's real `~/.aws/config`. Test with a fixture
  containing comments and unrelated profiles. If the INI crate you choose
  loses comments, edit the file by lines instead.
- Container colours come from 32-bit FNV-1a. Rust's standard hasher gives
  different answers, so pin known values from the Go version.
- Federation URLs contain credentials. Keep them out of logs and errors; HTTP
  client errors can include the full URL.

**Done when** all 6 acceptance scripts pass against the Rust binary.

## Stage 9: Polish, release and cutover

**Rust ideas:** release profiles, cross-compilation, documentation tests,
property tests.

**Do**
- Revisit early modules using your notes. This is where the learning sticks.
- Add `proptest` to the parsers and to shell quoting.
- Run `cargo clippy -- -W clippy::pedantic` once and judge each suggestion.
- Compare help, output and exit codes between both binaries. Clap exits 2 on
  usage errors where the Go version exits 1; pick one deliberately.
- Keep GoReleaser: it has a Rust builder that uses `cargo-zigbuild`. Keep
  archive names the same so the documented install commands still work.
- Use the Rust binary daily under another name before replacing anything.

**Done when** the release covers Linux and macOS on amd64 and arm64, you
trust it for daily work, and the final Go commit is tagged, as was done with
`bash-final`.

## References

- [The Rust Programming Language](https://doc.rust-lang.org/book/): the main text
- [Rustlings](https://rustlings.rust-lang.org/): short drills for stages 1-2
- [Rust by Example](https://doc.rust-lang.org/rust-by-example/): quick lookup
- [Command Line Applications in Rust](https://rust-cli.github.io/book/)
- [Rust API Guidelines](https://rust-lang.github.io/api-guidelines/): read at stage 5
- [Tokio tutorial](https://tokio.rs/tokio/tutorial)
- [AWS SDK for Rust developer guide](https://docs.aws.amazon.com/sdk-for-rust/latest/dg/)
