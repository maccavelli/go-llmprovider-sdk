---
status: in-progress
date: 2026-12-22
associated-madr: "0103-MADR-export-the-owner-permission-package.md"
decision-makers: repository owner
---

<!-- markdownlint-disable MD013 MD024 -->

# Implement the Export of the Owner-Permission Package

Associated MADR: [0103-MADR-export-the-owner-permission-package.md](0103-MADR-export-the-owner-permission-package.md)

*(2026-12-22, first draft. Restated the same day after the MADR's missing-case review: the phases follow the MADR's recommended Q4 option A (a new public package; `internal/ownerperm` and `auth` untouched), the package's R50 to R52 docs land in the phase that creates it, and probes P0.9 and P0.10 are added. If the owner rules Q4 option B or C, this PLAN is amended before any phase starts.)*

*(2026-12-22, amended for the owner's rulings on Q1 to Q5. Q4 ruled C, "One strict pair for all": a new Phase 3 moves the token store onto the public package and removes `internal/ownerperm`; the former Phases 3 and 4 are now 4 and 5 (none has run). Q2 ruled "Leave to gobble": probe P0.4 is struck. The MADR's amendment A1 adds probe P0.11, the Administrators-owner fixture, and restates P0.1. L1's diff rule is struck from the phases that edit `auth`.)*

*(2026-12-22, after the MADR's delta review: probe P0.12 (a process whose default owner is Administrators, for T25) is added, and P0.13 if Q6 rules option 1; Phase 3 covers T1 to T30, its `rg` covers the docs, and it adds R46's retirement note; Phase 2 waits for Q7 (W8h, gobble 0092's S8 ruling); the superseded row L1's name is replaced by "the diff rule" (Rules).)*

*(2026-12-22, amended for the owner's rulings on Q6 and Q7. Q6: probe P0.13 is now unconditional; Phase 1 adds W4f and W4h (a hard-linked Administrators-owned file is refused), W4g is an accepted risk; Phase 3 adds T31. Q7, from gobble 0092's DR21: Phase 2 is unblocked; it adds W8i, `Repair` never skips a converged path, with no new exported name. No MADR row is open.)*

## Goal

The MADR's decided rows, ~~once the owner has ruled Q1 to Q5 and~~ *(Q1 to Q5 ruled 2026-12-22)* once the owner has set the MADR `accepted`:

* a public package at ~~the path Q1 decides~~ `llmprovider/ownerperm`, stable (written `ownerperm` below) with `EnsureDir`, `SecureFile`, `Inspect`, `Repair`, `CurrentUser`, `WithSystem` and their types, meeting gobble's S1 to S15 as the rows decide (S6 out of scope, W6);
* ~~`internal/ownerperm` and `llmprovider/auth` not edited, and the token store's tests green (L1);~~ `llmprovider/auth`'s token store on the public functions, with no option, its behaviour as rows ~~T1 to T24~~ T1 to T30 decide, and its tests green on each OS; `internal/ownerperm` removed (D5, T23);
* docs, `CHANGELOG.md` (**Added** and **Changed**, with the migration note, D7) and the gates say so; the owner tags a minor; gobble gets a checklist mapping S1 to S15 to names and tests.

This PLAN is `proposed`. No phase starts until ~~the owner rules Q1 to Q5,~~ the owner sets the MADR `accepted`, approves this PLAN, and says `proceed` or `do phase N`. Phase 0's probes write nothing to the tree and may run before acceptance, with the owner's word~~, because Q2 waits on P0.4, which needs P0.1 and P0.3 first~~.

### Exported names (R55)

Each name, with its call site, is in the MADR's D1 table; each phase's record compares `make api-check`'s list of additions with that table. ~~Q1 may change the path, Q2 adds or drops `ChildError`, and Q3 may rename `WithSystem`.~~ *(2026-12-22: the path is `llmprovider/ownerperm`; no `ChildError`; `WithSystem` as named.)*

## Scope

### In scope

* The new package directory, `llmprovider/ownerperm`: `doc.go` with its `//go:generate` line, `ownerperm_unix.go`, `ownerperm_windows.go`, `syscall_windows.go`, the generated `zsyscall_windows.go`, tests, an `Example`.
* Gates and docs for the new package: `docs/guides/api-standards.md` (R2's table: a row for it), `docs/architecture.md` (layout, R43), `scripts/coverage-floors.txt` (its floor), `AGENTS.md` (the W11, U11 and T19 child-process variables, which `scripts/check_tables.py` requires), `CHANGELOG.md` under `[Unreleased]`.
* The Windows harness token, A1's Administrators-owner fixture and the privilege fixtures, test code only.
* *(2026-12-22, Q4)* `llmprovider/auth`: `tokenstore_file.go` (the import, the seams at `:148-149`, the docs of `NewFileTokenStore`, `Save`, `LockRefresh` and the seams' comment), `clientstore.go`'s `SaveClient` doc if its words change, and the tests: `tokenstore_private_test.go`, `clientstore_0075_test.go` (the seams' call syntax), and the T rows' new tests.
* *(2026-12-22, Q4)* The removal of `llmprovider/internal/ownerperm` (all seven files), with C11's gates moved to the new path: `scripts/coverage-floors.txt:20`, `scripts/check_generated.py:5`, `scripts/test_gates.py:233-263`, `Makefile:89`, `docs/guides/api-standards.md:47`, `:63`, `docs/architecture.md`'s lines, `llmprovider/internal/filelock/doc.go:11`.

### Out of scope

* ~~Any edit to `llmprovider/internal/ownerperm` or `llmprovider/auth` (MADR L1), and the token store's move (L7).~~ *(2026-12-22: in scope by Q4's ruling.)* Any `auth` change beyond the seams, their docs and tests: `Load`, `LoadClient` and `Delete` are not edited (T5, T15).
* A walk of a directory's children, or a per-child error (MADR W6, Q2).
* Any change to gobble-cli: its 0092 records, `go.mod` and code are its own session's (its DEP1 to DEP4).
* `llmprovider/x/signin`, `wizard`, `authcontract`: untouched.
* MADR W14, W15, U3b, U13's Unix name, U14, X4, L6, T21, and the accepted race W4d.

## Rules for every phase

* Red first: each new test is seen failing at the tree before its code (`tools/redgreen.py SPEC.json --expect fail`), then passing.
* Each plant runs on a scratch clone (`tools/plant.py SPEC.json`), never in the tree; the record names the failure it printed. A row marked "pin" has no plant.
* ~~L1 at every phase: `git diff --exit-code <phase base> -- llmprovider/internal/ownerperm llmprovider/auth` exits 0.~~ *(2026-12-22, L1 superseded by Q4:)* **The diff rule**, in Phases 1 and 2, which add only the new package: `git diff --exit-code <phase base> -- llmprovider/internal/ownerperm llmprovider/auth` exits 0. From Phase 3, `go test ./llmprovider/auth` passes on this Mac and the Windows host.
* Unix rows gate on this Mac: `go test ./<pkg> ./llmprovider/auth ./internal/ambientcheck` and `-race` on the new package (from Phase 3, on `auth` too); pre-add checks (`make pre-add-check FILES="…"`, which also lints `GOOS=windows`).
* Windows rows run on a Windows host: `~/.agents/skills/available-dev-hosts/scripts/run-on-host --need windows -- go test ./<pkg> ./llmprovider/auth` (with `-run` for a row), one run per host at a time. No other host can execute them, so these package runs are the phase's own evidence, as 0087-PLAN's Windows probe was, not the three-host suite. The record names the host as "the Windows laptop".
* Elevated cases run in that host's SSH session (P0.1), on directories under the test's `t.TempDir()` only, never an account's real files or gobble's directories. Fixtures that need a privilege run in a child process of the test (MADR's state-table preamble).
* Heavy runs (`go test ./...`, `-race` beyond the changed package, `tools/gate.py`) go through `run-on-host --need any --no-wsl` (`--race` when a command runs `-race` unseen), or `run-heavy` on this Mac for a darwin-only step. Never WSL.
* New multi-process tests (W11, U11, T19) repeat `-count=50` with `GOMAXPROCS=2`, with `-race` on this Mac (U11) and on the Windows host where P0.5 shows it runs (W11; else without, recorded); the Linux repeat is the pre-push run's.
* The full three-host suite runs once before the push, by the coordinator, not per phase (the owner's ruling of 2026-12-20).
* Commit at the end of each approved phase after the pre-add checks; the commit is the coordinator's or the owner's, per the branch gates. No push, no tag by an agent.
* Nothing committed carries a host name, account name or real path; Windows evidence says "the Windows laptop" and `C:\Users\<user>\…`.

## Implementation Steps

### Phase 0: re-ground and probe (no tree change but the records)

1. Re-ground the MADR's C1 to C13 at HEAD (`git log 7ef5921..HEAD -- llmprovider/internal/ownerperm llmprovider/auth internal/ambientcheck docs/guides/api-standards.md scripts`); record moved lines. A change to the internal package or `auth` since `7ef5921` stops the phase. *(2026-12-22)* Include C9's added lines (`tokenstore_file.go:287`, `:292`; `clientstore_0075_test.go:32-44`), C14's (`CHANGELOG.md:5-7`, `:2041`, `:2075-2080`; R46, R48), and the fleet callers C9 names.
2. Probes on the Windows laptop through `run-on-host --need windows`, in a scratch directory under the session's `%TEMP%`, with a throwaway Go program kept in the scratch directory (not the tree); each output to the evidence directory:
   * **P0.1** the SSH session is elevated (`whoami /groups`: `Mandatory Label\High Mandatory Level`, `BUILTIN\Administrators` enabled), ~~and a file it creates is owned by Administrators (the default-owner policy W13's plant needs)~~ *(2026-12-22, MADR A1: gobble's P0 pass 1 measured the session's default owner as the user; record it again here, as a fact, not a gate)*.
   * **P0.11** *(2026-12-22, MADR A1)* the Administrators-owner fixture: on a goroutine locked to its thread, a duplicate of the session's token with `TokenOwner` set to `BUILTIN\Administrators`, impersonated by the thread; a directory and a file created there are owned by Administrators; after the revert, a file created on the same thread is owned by the user; `CurrentUser().SID` is the user's under both. If any part fails, stop: W2, W3b, W12, W13's plant, T12, T14 and T22 cannot be tested. (gobble's P0 pass 2 measured this fixture already; P0.11 confirms it with the SDK's own helper.)
   * **P0.12** *(2026-12-22, MADR T25)* a child process of a throwaway program, started after the parent sets its own process token's `TokenOwner` to `BUILTIN\Administrators`, creates a directory and a file owned by Administrators (CI's runner's state, C8). If not, stop: T25's local test cannot be built, and the owner is asked.
   * **P0.13** *(Q6 ruled option 1, 2026-12-22)* `CreateHardLink`, under the harness token, to a file the user cannot write: record whether the build's hard-link mitigation refuses it; record `nNumberOfLinks` from the held handle for a link that can be made (an `os.Link` of a file Administrators own, made on A1's fixture thread, is enough for W4f's test). If `nNumberOfLinks` cannot be read from a handle opened as D3 says, stop: W4f's check is not buildable and the owner is asked.
   * **P0.2** `%TEMP%`'s volume is NTFS (`fsutil fsinfo volumeinfo`).
   * **P0.3** the harness token: `CreateRestrictedToken` with `DISABLE_MAX_PRIVILEGE`, Administrators deny-only, medium integrity, the user as default owner (`TokenOwner`). Under it a file with gobble 0.13.0's descriptor (owner Administrators, `D:P(A;;FA;;;OW)(A;;FA;;;SY)`) is refused and the elevated token opens it; a child process started with it through `exec.Cmd.SysProcAttr.Token` runs, and a file that child creates is owned by the user. If any part fails, stop: the Windows rows cannot be tested.
   * ~~**P0.4**~~ *(struck 2026-12-22: Q2 ruled "Leave to gobble"; gobble's own probe 3.7 serves its U2b-r)* ~~(Q2) a directory owned by the user with the SDK's directory form, holding a child created by the elevated token with an inherited `OWNER RIGHTS` entry (gobble's U2b layout) and a second, writable child. Under the harness token: `SetSecurityInfo` on a handle, then `SetNamedSecurityInfoW` by path, each with a changed DACL; record the return, the directory's descriptor after, and each child's. Then `TreeSetNamedSecurityInfoW` with DACL information only and `ProgressInvokeOnError`; record each callback's object and status, and whether any child's owner changed.~~
   * **P0.5** `go test -race` runs on the host (a cgo toolchain): a one-test package.
   * **P0.6** elevated, no privilege enabled: setting the owner to the user succeeds on (a) the P0.3 file, (b) a file owned by Administrators with an inherited user entry, (c) a directory owned by Administrators with the user's protected entry; and fails on (d) a file owned by Administrators whose DACL grants only `SYSTEM` (W8e's case). A case among (a) to (c) that needs a privilege stops the phase (MADR D3).
   * **P0.7** a junction (`cmd /c mklink /J`) and a symlink (`os.Symlink`, elevated) can be made under `%TEMP%`; a handle opened with `FILE_FLAG_OPEN_REPARSE_POINT` shows `FILE_ATTRIBUTE_REPARSE_POINT` for both.
   * **P0.8** a child process of the elevated session can enable `SeRestorePrivilege` and set a directory's owner to `NT AUTHORITY\LOCAL SERVICE` (W3c's fixture), and the parent's token privileges are unchanged after.
   * **P0.9** `SetSecurityInfo` on a directory handle with an inheritable entry passes it on to an existing child (MADR D3). If not, stop: the MADR is amended before code.
   * **P0.10** a handle asking only `READ_CONTROL | FILE_READ_ATTRIBUTES`, sharing all, opens a file another process holds open with no sharing, and a second process's rename over that file succeeds while the handle is open (W7d).
3. Write the results into the MADR (~~Q2's row with P0.4's result;~~ an amendment for any fact a probe contradicts)~~, and send P0.4's result to the coordinator for gobble's S6~~.

Exit: every probe recorded; no tree change but the records.

### Phase 1: the package, the directory and file functions (W2 to W5, W4c, W4e, W4f, W6b, W6c, W12 to W12d, W13, W16 to W20, U2 to U5, U10, U10b, U12, U13, U15, X1 to X3, X5 to X7)

1. Tests first, red, per row (the MADR names each); the Windows ones through `run-on-host --need windows`, the harness token from P0.3 and A1's Administrators-owner fixture from P0.11 in a `_windows_test.go` helper (test-only `NewProc` calls, as the internal package's `sddlOf`). The ported C10 tests (MADR D5) are written here against the new package, except `TestMkdirAll_TightensExisting`, which U10 replaces.
2. Code: the descriptor builder (the user's entry, and `SYSTEM`'s with `WithSystem()`, deduplicated, W17, W19, W20; D4); `EnsureDir` (MADR D3: two handles with `FILE_FLAG_OPEN_REPARSE_POINT`, kind, link and identity checks, the owner rule, the path walk before a takeover (D6, W4c), the structural comparison, the write through the second handle); `SecureFile` (identity check against `f`; no walk, W4e; refuse an Administrators-owned file whose `nNumberOfLinks` is above 1, W4f; W4g's `.oslock` risk is documented in the package doc and `LockRefresh`'s doc, not coded); `CurrentUser`; `ForeignOwnerError`, `ErrLink`, `ErrWrongKind`; `Option` and `WithSystem`. New `//sys` lines generated by the package's `doc.go` command; `make generate-check`.
3. Unix: `EnsureDir` (`0o700`, `Lstat`, owner through an `ownerOf` seam, exactly `0o700` when not converged, no chmod when converged), `SecureFile` (`f.Chmod(0o600)`), `CurrentUser` (`os.Getuid()` only; no `os/user`, U13); `WithSystem` without effect (U15).
4. In the same phase, because the package becomes public with its first commit and `make docs-check` treats it so: the package comment, each name's doc (concurrency, R51; error kinds, R52; X5's lookup note; X4's "the caller chooses the path"; D4's "pass the same options on every call for one path"; D6's accepted race, W4d), and an offline `Example` with `// Output:` over `os.MkdirTemp` (R50); R2's table row; `architecture.md`'s layout lines; a coverage floor row of the measured coverage, at least 80 % (R47).
5. Verify on this Mac and the Windows host; `make dep-check api-check coverage-check docs-check tables-check generate-check lint`; `go test ./internal/ambientcheck`; ~~L1's diff check~~ the diff rule.
6. Plants: each row's, as the MADR names them; X3's import plant; the record lists each with its failure line.

Exit: no blocker; every row of the phase tested; plants caught; ~~L1 holds~~ the diff rule holds.

### Phase 2: inspection, repair, concurrency (~~W6 per Q2,~~ W7a to W7d, W8a to W8i, W11, U7, U8, U11; `Repair`'s share of W4c, W4h, W19)

~~*(2026-12-22)* Phase 2 does not start while Q7 (W8h) is open: its `Repair(FormNone)` shape waits for gobble 0092's S8 ruling. Q6's rows (W4f, W4g) land in Phase 1 for `SecureFile` and here for `Repair`, as the owner rules them.~~ *(2026-12-22, Q6 and Q7 ruled)* Phase 2 is unblocked. W4f lands in Phase 1 for `SecureFile`; W4h lands here for `Repair(FormFile)`. W8h is as drafted; W8i makes `Repair` write on a converged path in every form, tested with W5a's write-counting seam and the 0.13.0-form child on A1's fixture thread.

1. Tests first, red, per row.
2. Code: `Inspect`, `Info`, `Form` and its constants; `Repair` (the walk before a takeover, D6; the hard-link refusal, W4h; `FormNone` writes the owner only, W8h, and its doc says to repair the entries below first and then the parent with `FormDir`, which always writes so children re-inherit, W8i, gobble's DR21 order; no skip of a converged path); ~~Q2's child reporting as amended after P0.4~~ no child reporting (W6).
3. W11 and U11: the child process of the test binary, guarded by a marker file the parent writes (0090-MADR T13), its variable named in `AGENTS.md`'s list (`scripts/check_tables.py`); W11's child runs under the harness token; both plants use a seam that blocks between the two halves until the reader has read. Repeat as the Rules say.
4. Docs of the new names as Phase 1 step 4; verify and plant as Phase 1.

Exit: no blocker; every row of the phase tested; plants caught; ~~L1 holds~~ the diff rule holds.

### Phase 3: the token store onto the public package; `internal/ownerperm` removed (~~T1 to T23~~ T1 to T23, T25 to T31; added 2026-12-22 for Q4)

1. Tests first, red, per T row (the MADR names each), in `llmprovider/auth` (T29's in `ownerperm`): the Unix ones on this Mac; the Windows ones through `run-on-host --need windows`, with A1's fixture for T12, T14, T22 and T31, W3c's child-process fixture for T13 and T17, and P0.12's process-owner child for T25. T19's and T25's child processes are guarded as W11's, their variables named in `AGENTS.md`. The kept `TestNewFileTokenStore_ErrorKinds_0048` passes unchanged (T6, R46).
2. Code in `auth`: the import moves to `llmprovider/ownerperm`; `tokenStoreMkdir = func(dir string) error { return ownerperm.EnsureDir(dir) }` and `tokenStoreRestrict = func(f *os.File) error { return ownerperm.SecureFile(f) }`, no option (D4, D5); the docs of `NewFileTokenStore` (the error kinds, R52, and the migration note's short form), `Save`, `LockRefresh` and the seams' comment. `tokenstore_private_test.go` and `clientstore_0075_test.go` keep their meaning (R46, T2); only the seams' call syntax adapts.
3. Remove `llmprovider/internal/ownerperm`; move C11's gates to the new path in the same commit (`scripts/coverage-floors.txt`, `scripts/check_generated.py`, `scripts/test_gates.py`, `Makefile:89`, `api-standards.md:47`, `:63`, `architecture.md`, `internal/filelock/doc.go:11`); T23's `rg`, docs included, prints nothing. `api-standards.md`'s R46 gains a dated note: one recorded exception, `TestMkdirAll_TightensExisting`, retired by 0103-MADR D5 (as R42 and R48 carry theirs).
4. Verify: `go test ./llmprovider/auth ./llmprovider/ownerperm ./internal/ambientcheck` and `-race` on `auth` and the new package on this Mac; `run-on-host --need windows -- go test ./llmprovider/auth ./llmprovider/ownerperm`; `make generate-check gate-selftest coverage-check tables-check api-check docs-check lint` (`gate-selftest` with `run-on-host --need any --no-wsl` if the repository counts it heavy).
5. Plants: each T row's, on a scratch clone; T23's stale-path plant; the record lists each with its failure line.

Exit: no blocker; every T row tested; plants caught; `go test ./llmprovider/auth` green on this Mac and the Windows host.

### Phase 4 (was Phase 3): the changelog and the remaining docs (X8, X9, T24)

1. `CHANGELOG.md` `[Unreleased]`: **Added**, the package and its names; ~~"the token store is unchanged"~~ **Changed**, the token store's entry with its behaviour changes and the migration note, as the MADR's D7 words them.
2. `architecture.md`'s prose where it describes Windows privacy (~~the public package beside the internal one, L7's follow-up named~~ the public package as the module's one implementation; the token store's use of it).
3. `make docs-check markdownlint links-check changelog-check records-check disclosure-check tables-check`; `python3 -B tools/gate.py` through `run-on-host --need any --no-wsl`.

Exit: every gate green; the docs name every new export and every T row's change a caller sees.

### Phase 5 (was Phase 4): release and hand-off (the owner's steps marked)

1. The coordinator runs the full suite once on this Mac, the Linux machine and the Windows laptop, and the global pre-push disclosure guard over the outgoing commits. *(2026-12-22, MADR T25)* The Windows laptop's run includes `TestFileTokenStore_AdministratorsDefaultOwnerProcess`, which stands in for CI's Administrators-default-owner runner before the push.
2. **Owner:** push `main` after that run.
3. **Owner:** move `[Unreleased]` to the release's section in a reviewed commit, and tag the next minor (`v1.36.0` unless 0102 has taken it; a minor by the MADR's C14 and D7); CI's `release` job makes the GitHub Release (R53). An agent never tags.
4. The hand-off to gobble 0092, written in this PLAN's execution record and sent to the coordinator: the tag; a table of S1 to S15, each with the exported name and the test that meets it, or "out of scope" with the MADR's reason (U13's Unix name; S6, W6, owned by gobble's U2b-r and doctor walk); the probe results (~~P0.4 for S6,~~ P0.6 for DR4 and DR5; W8h's owner-only write and W8i's always-write `Repair(FormDir)` for gobble's DR21 order; W4f's hard-link refusal, told from W4c by the error's `Path`); and the other changes the tag carries (0101's floor, 0102's if tagged together, the token store's **Changed** entry) for gobble's DEP4. gobble's DEP1 version line is written by gobble's session, not here.
5. *(2026-12-22, Q4)* The same note to the coordinator for the fleet's other callers of `auth.NewFileTokenStore` (mcp-server-magictools, prepare-commit-msg): the **Changed** entry and the migration note, for their next pin raise.

Exit: the tag exists; the hand-off is sent; this PLAN `complete`.

## Verification

| Row group | Where | Command |
| :--- | :--- | :--- |
| the diff rule (Phases 1 and 2 only; ~~L1~~) | this Mac; the Windows host | `git diff --exit-code <base> -- llmprovider/internal/ownerperm llmprovider/auth`; `go test ./llmprovider/internal/ownerperm ./llmprovider/auth` |
| W rows | the Windows host, elevated session; A1's fixture where a row needs an Administrators owner | `run-on-host --need windows -- go test ./llmprovider/ownerperm -run '<row tests>' -v` |
| U rows | this Mac | `go test ./llmprovider/ownerperm -run '<row tests>' -v`; `-race` |
| T rows (Phase 3 on) | this Mac; the Windows host; the Linux machine in the pre-push run | `go test ./llmprovider/auth -run '<row tests>' -v`; `run-on-host --need windows -- go test ./llmprovider/auth`; `-race` on this Mac |
| W11, U11, T19 | as above | `-count=50`, `GOMAXPROCS=2`, `-race` where it runs |
| T23 | this Mac | `rg 'internal/ownerperm' --glob '*.go' --glob '*.py' --glob 'Makefile' --glob '*.txt' . docs/architecture.md docs/guides/api-standards.md` prints nothing; `make generate-check gate-selftest coverage-check tables-check` |
| X1 to X3, X5 to X10, T24 | this Mac | `make dep-check api-check docs-check changelog-check coverage-check generate-check tables-check gate-selftest records-check`; `go test ./internal/ambientcheck` |
| all | one free host, then the coordinator's pre-push run | `python3 -B tools/gate.py`; the three-host suite |

## Rollout and Rollback

* **Rollout.** ~~Additive: a new package; the token store is not edited (L1).~~ *(2026-12-22, Q4)* A new package, and a behaviour change to the token store (T rows), released as a minor with the **Changed** entry and migration note (MADR D7). After the tag, ~~under Q1's option 1,~~ the names are under R48; a fix is a new minor or patch, a removal waits for v2.
* **Rollback before the tag.** Revert the phase commits, Phase 3's first (it restores `internal/ownerperm` and `auth`'s seams); ~~nothing else in the module depends on the package~~ after that revert nothing else in the module depends on the package; gobble has not raised its pin (its DEP1 waits for the tag).
* **Rollback after the tag.** A tag is not deleted. A fault in a public function is fixed in a patch release, and gobble pins the fix. ~~The token store cannot regress from this work, because its code is not edited.~~ A fault in the token store's use of the package is fixed in a patch; a caller blocked by a T row can pin v1.35.2, which accepts every state this release leaves (MADR D7's rollback line).

## Execution record

None yet. Each phase's passes are numbered here, with the commands, exit codes, the host of each Windows run, each plant's failure line, and a dated entry for every deviation.

### Approval (2026-12-22)

The owner approved this PLAN on 2026-12-22, quoted: "Accept; build now (Recommended)". Phase 1 starts now. Tagging the release needs the owner's word.
