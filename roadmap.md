# BookStack Filesystem roadmap

## Vision

Use BookStack through ordinary files and directories while others work in
its web interface. Both views share one knowledge base. In time, saving an
existing page in a local editor should update BookStack without silently
overwriting someone else's changes.

## Current development target

Make a read-only Linux mount practical for daily use. Browse books and
chapters, open Markdown and HTML pages in Neovim, search the whole tree
with `rg` or `grep`, and let agents explore it without BookStack-specific
tools. Edit in BookStack for now. Read-only access should remain available
even when editing is supported.

## Guiding principles

- **BookStack is authoritative.** Respect its permissions and make remote
  changes visible. A cache is neither a backup nor an independent copy.
- **Preserve what people wrote.** Distinguish page source from converted
  exports. Make it clear which representation a file contains.
- **Design for whole-tree searches.** Evaluate repeated and concurrent
  reads on collections of 10,000 to 100,000 pages and beyond. Account for
  the load on BookStack.
- **Behave like a filesystem.** Ordinary tools should not need workarounds.
  Report failures rather than hanging or silently returning incomplete data.
- **Keep changes reviewable.** Use supported tooling, automate routine
  checks and test behavior. Separate refactoring from behavior changes.

## Next

Agreed work, in order. Plan only the first item in detail.

- **Concurrent access.** Keep directory entries, caches and file sizes
  consistent under parallel searches. Publish complete directories, allow
  retries after failures and avoid blocking unrelated reads on network I/O.
  Exercise concurrent lookups, listings and page reads with the race detector.
- **Filesystem tests.** Cover directory traversal through page export,
  missing entries and BookStack failures without requiring a live instance.
- **File sizes and reads.** Report the length of the bytes being served
  without fetching every page during directory listings. Searches must find
  text beyond the old end of a page after it grows. Keep already-open files
  consistent across changes.
- **Page source alongside exports.** Use the page listing's `editor` field
  to suggest `.md` or `.html` without fetching bodies. Read `markdown` or
  `raw_html` from page details, preserving unexpanded includes. Handle
  missing or inconsistent editor metadata.
- **Metadata and freshness.** Separate the visible hierarchy from page
  contents. Use stable IDs and revision information, but reconcile complete
  listings too: moves, deletions and permission changes can escape timestamp
  filters. Define when remote changes become visible.
- **Reuse across mounts.** Decide whether to offer explicit local storage
  of page content so repeated searches need not download every page again.
  BookStack sends `Cache-Control: no-store`. Define consent, isolation,
  retention and what happens when access is revoked or cannot be verified.

## Backlog

Work we want to do but haven't scheduled.

### Development and releases

- **Compatibility for 2.0.0.** Decide which CLI options, environment
  variables and filesystem paths users can rely on. Resolve Go's `/v2`
  module path requirements before tagging the first stable fork release.
  Keep `v1.0.0` as the original upstream release.

### Code structure

- **Books, chapters and pages.** Make the relationships hidden by the generic
  `Entity` type explicit. Clarify why loading a chapter depends on having
  already loaded its book.
- **Filesystem nodes.** Keep node construction and lazy loading together so
  lookup and directory listing share one way to populate a directory.
- **Mount lifecycle.** Make it easy to follow how foreground and helper
  mounts handle configuration, credentials, startup and shutdown.

### Linux mount integration

Start by reviewing the local `prototype/mount` branch. It shows how the
helper passes credentials to an unprivileged worker and waits for the mount
to be ready. Use its tests and systemd examples as a starting point. Revisit
the design against the requirements below rather than merging it as-is.

- **Credential input.** Let users supply a token via a protected file or
  standard input instead of putting it on the command line. Define how
  these inputs interact with flags and environment variables.
- **Native mount helper.** Implement `mount.bookstack` integration with
  `mount -t bookstack` and `/etc/fstab` while preserving foreground use.
  Define the supported mount options and how to install the helper safely
  as a link to a root-owned binary.
- **Mount ownership.** Let root open a protected credential file, but run
  the BookStack client and FUSE filesystem as the explicitly selected user.
  Keep tokens out of mount options, process arguments, the worker's
  environment and diagnostics.
- **On-demand mounting.** Support a systemd `.mount` and `.automount` pair
  with idle expiry, without a separate service or bind mount. Document how
  to make the autofs mount point writable by the selected user and how to
  pass an encrypted credential without making systemd a requirement.
- **Mount lifecycle tests.** Verify that the helper reports success only
  when the book list and filesystem are ready, and that failed or cancelled
  starts leave no stale mount. Check that busy mounts stay available, idle
  expiry stops the worker and the next access loads a fresh listing.

### Reliability

- **Unmounting and recovery.** Reproduce and fix cases where Ctrl+C leaves
  the filesystem mounted. Can a failed unmount be retried and a disconnected
  mount recovered after a worker crash?
- **Whole-tree searches.** Measure requests and elapsed time for cold,
  repeat and post-remount searches. Pace requests against BookStack's
  per-user limit and handle HTTP 429 without silently skipping files.
- **Partial reads.** Investigate how to avoid downloading and buffering a
  whole export when a program only needs a small part of it.

## Ideas

Start proposals here with the problem or desired outcome. Before moving an
item to Backlog or Next, merge overlaps and check dependencies. Leave the
implementation open until decided. Remove finished work; Git keeps the history.

- **Credential file format.** Should we replace the prototype's two lines
  with named `token_id` and `token_secret` fields, reuse `BS_TOKEN_ID` and
  `BS_TOKEN_SECRET`, or accept BookStack's `id:secret` pair? Decide how to
  handle existing files, including encrypted copies, before publishing the
  format.
- **Credential parsing.** Consider parsing files and standard input into a
  `Credentials` value independently of CLI options. If using named fields,
  define whitespace and comment rules, reject missing, duplicate and unknown
  keys, and never evaluate shell syntax or echo secret values in errors.
- **Token isolation.** Could a dedicated service account let applications
  read the wiki without giving them access to a token that may also permit
  edits? Encryption at rest does not isolate a running client from other
  processes under the same UID; how would we grant filesystem access only
  to the intended reader?
- **Encrypted credential provisioning.** Should the systemd example let
  `systemd-creds` select the key automatically instead of forcing a host key?
  Weigh TPM protection against having to provision a new token after a TPM
  reset or hardware replacement.
- **Lazy startup.** Could a persistent foreground or user service defer the
  first API request until a directory is read? Decide how to surface an
  offline server or invalid token if mounting no longer checks connectivity.
- **Searchable descriptions.** Books, chapters and shelves have their own
  text that filesystem searches currently miss. Consider showing each
  nonempty `description_html` as `README.html` in its directory. How should
  we handle a page with the same filename?
- **Shelves as collections.** A book can appear on several shelves or none.
  Keep each book accessible at one stable path and consider a separate shelf
  view with links to those directories. Where could it live without
  conflicting with existing top-level book names?
