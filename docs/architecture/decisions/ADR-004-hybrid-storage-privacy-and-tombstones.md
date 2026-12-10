# ADR-004: Hybrid Storage, Project State Placement & Non-Disclosure Tombstones

| | |
|---|---|
| **Status** | **Accepted** (Ratified by Product Owner `2026-12-09`; `$XDG` paths, `90d` transcript TTL, and `AuditTombstone v1` approved; Phase 3 starts with zero-dependency local store adapter if SQLite module fetch is offline, keeping `D-02` schema export compatible) |
| **Maps To** | `D-02`, `Q-07`, `Q-15`, `R-08`, `AC-10` |
| **Phase 1 Evidence** | `EV-14` (`Dolt` bloat rejected), Charter §10.2 & §11 |

---

## Context

DeleGATE records two fundamentally different classes of data: (1) slowly changing definitions (agent catalogs, policies, versioned diagnostic task suites), and (2) high-volume append-only execution records, transcripts, diffs, and capability evidence. Simultaneously, `Charter §11` prohibits committing personal/environment paths into Git, `R-08` warns against leaking credentials into transcripts, and `Q-15` requires reconciliation between append-only integrity and secret/privacy purging via **non-disclosure tombstones (`Charter §10.2`)**.

## Decision (Proposed)

1. **Hybrid Storage Architecture (`D-02`):**
   - **Curated Definitions:** Git-friendly versioned YAML/JSON files (`catalog`, `suites`, `policies`).
   - **High-Volume Indexed Records:** Embedded local **SQLite (WAL mode)** for atomic transactional leases (`attempt_idempotency_key`, `QuotaPool`), relational indexes (`RunRecord`, `DecisionRecord`, `EvidenceRecord`, `CapabilityProfile`), and fast queries.
   - **Human-Inspectable Export & Audit Log:** Append-only **JSONL** stream (`events.jsonl`, `decisions.jsonl`, `tombstones.jsonl`) mirrored or exported cleanly in open schemas (`Charter §10.2`, §11).
2. **Project State Placement (`Q-07`):**
   - Store all local SQLite DBs, redacted transcripts, worktrees, and worker state dirs under XDG host directories partitioned by `repo_root_id` hash (`$XDG_DATA_HOME/delegate/` & `$XDG_STATE_HOME/delegate/`), keeping target repositories 100% clean.
   - Optional `<repo>/.delegate/` files inside a target repository are read-only policy-narrowing configs or diagnostic suite references, never secrets or runtime state, and subject to an untrusted-repo trust gate.
3. **Retention, Secret Purge & Non-Disclosure Tombstones (`Q-15`):**
   - Redact at ingest (`C13`). Scan diffs before handoff/external review.
   - **Proposed Defaults:** Raw redacted transcripts retained **`90 days`**; orphaned partial worktrees **`7 days`**; redacted structured `RunRecord`/`DecisionRecord`/`EvidenceRecord` metadata retained **indefinitely** (`Charter §7.1`: evidence survives transcript expiry).
   - Dedicated `delegate audit purge --record <id> --category {secret-purge|user-request|retention-expiry}` deletes transcript blobs and SQLite FTS rows, scrubs derived artifact copies, runs `VACUUM` where configured for secret purges, and appends an `AuditTombstone v1` strictly omitting removed values, fragments, hashes, paths, or secret labels.

## Alternatives Considered

- **Pure Flat JSON/YAML Files in Target Repo (Rejected):** `.git` bloat, lock contention under concurrent writers (`AC-5`), and high accidental secret-commit risk (`R-08`).
- **Dolt / Versioned MySQL Server (`Gas Town` pattern) (Rejected):** Heavy daemon footprint and premature operational burden (`EV-14`, `R-06`).
- **Per-Record Encryption with Key Deletion (Considered Complement):** Clean alternative for strict GDPR/enterprise wipe; deferred as an optional Phase 8 storage enhancer while physical deletion + FTS rebuild + non-disclosure tombstones meet local-first `Q-15` cleanly without key-management complexity.

## Consequences & Risks

- **Positive:** Atomic crash-safe idempotency + fast human inspection via JSONL + clean git working trees.
- **Risk:** Deleted records via `VACUUM` need careful file-copy cleanup across `C10` derived reports (handled atomically by `C10.purge_references(record_id)`).
