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

- **GitHub cleanup.** Remove `.forgejo/funding.yml` and rename `readme.md`
  to `README.md`. Preserve the original attribution, license and release links.
- **Go module and imports.** Replace `module bsfs` and local import paths
  with `github.com/schmidma/bsfs`. Group standard library, third-party and
  local imports consistently. Run `go mod tidy` to refresh `go.sum`.
- **Toolchain and dependencies.** Review the supported Go versions, the
  toolchain directive and dependency updates. Keep local and CI checks
  consistent and decide how to automate update proposals.
- **Continuous integration.** Use GitHub Actions on Linux to check formatting,
  run `go vet ./...` and `go test -race ./...`, and build without requiring
  a live BookStack instance or a FUSE mount.
- **Startup cleanup.** Remove the unused `bazil.org/fuse/fs/fstestutil`
  import from the executable and keep `cachedLoader` local to `main`.
- **Naming and readability.** Make it easy to follow a FUSE request from
  the filesystem to the BookStack client. Distinguish our types from the
  FUSE library's, replace ambiguous abbreviations and avoid shadowing.
  Keep behavior unchanged.
- **Investigate large-scale reads.** Trace a cold search, a repeat search
  and a search after remounting. Check what the BookStack API and our FUSE
  library support before choosing how to retrieve source, detect changes
  and cache content across mounts.

## Backlog

Work we want to do but haven't scheduled.

### Development and releases

- **Compatibility for 2.0.0.** Decide which CLI options, environment
  variables and filesystem paths users can rely on. Resolve Go's `/v2`
  module path requirements before tagging the first stable fork release.
  Keep `v1.0.0` as the original upstream release.

### Code structure

- **BookStack client.** Give the client responsibility for API requests.
  Make it clear which operations contact BookStack and which use cached data.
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

- **Concurrent access.** Keep directory entries, caches and file sizes
  consistent when FUSE handles multiple requests at once.
- **Book listing.** Fetch each batch once and advance through the results.
  With 500 or more books, mounting can currently loop over the first batch.
- **HTTP requests.** Close response bodies on every path. Bound how long a
  stalled server can block filesystem operations and honor cancellation.
- **Unmounting and recovery.** Reproduce and fix cases where Ctrl+C leaves
  the filesystem mounted. Can a failed unmount be retried and a disconnected
  mount recovered after a worker crash?
- **Filesystem tests.** Cover the path from directory lookup to page export,
  including missing entries and BookStack failures, without a live instance.

### Reading and refreshing content

- **Page source alongside exports.** Expose original Markdown as `.md` and
  HTML as `.html` in the same tree. Check whether `GET /api/pages/{id}`
  provides `markdown` or `raw_html` with unexpanded includes, and whether
  we can choose filenames without fetching every page during a listing.
- **Whole-tree searches.** Measure elapsed time and API requests for real
  search tools on large trees. Limit concurrent requests and handle HTTP
  429 responses without blocking unrelated reads. Make failed reads visible
  so a partial search cannot be mistaken for a complete one.
- **File sizes.** Replace the 5,000,000-byte placeholder. Programs should see
  the correct size before the first read without making listings expensive.
- **Partial reads.** Investigate how to avoid downloading and buffering a
  whole export when a program only needs a small part of it.
- **Cache freshness.** Make BookStack changes visible without remounting.
  Decide when to refresh listings, how to keep open files consistent and
  how to handle revoked access if content is cached locally.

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
