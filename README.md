# bsfs - BookStack Filesystem

Mount a BookStack instance as a read-only Linux filesystem. Browse books and chapters as directories and read pages as files. `bsfs` uses [FUSE](https://docs.kernel.org/filesystems/fuse.html) and BookStack's REST API to fetch page exports.

This is an independently maintained fork of [BookStack FileSystem](https://codeberg.org/bookstack/filesystem), originally created by [Dan Brown](https://danb.me/). It builds on his [proof of concept](https://www.bookstackapp.com/blog/bookstack-filesystem/) with a focus on reliability, usability and Linux integration. This fork is not affiliated with or officially supported by the BookStack project.

**Development status:** The `main` branch is under active development towards version 2.0.0. Breaking changes are expected until that release. The `v1.0.0` tag marks [Dan Brown's original release](https://codeberg.org/bookstack/filesystem/releases/tag/v1.0.0).

**Do not use `bsfs` for backups.** Page exports omit content and metadata needed to restore a BookStack instance.

## Requirements

- A linux system to run this on (Only tested on Fedora so far).
- A BookStack instance, on a relatively recent version (tested on v25.02).
  - Working REST API access credentials for your instance.
- A [build of this fork](#building). The [original project's releases](https://codeberg.org/bookstack/filesystem/releases) do not include changes made in this fork.

## Usage

Run the executable, passing in an existing directory path to use as the mount point:

```bash
./bsfs [options] <mount-point>

# Simple example
./bsfs /mnt/bookstack

# Mount with html-based pages
./bsfs -format html /mnt/bookstack

# Specify connection options via command line
./bsfs -base-url=https://docs.example.com -api-token-id=abc123 -api-token-secret=def456 /mnt/bookstack
```

You'll need to configure access to your BookStack instance either through options, or via environment variables. See the [options](#options) section below for details.

You can run with the `--help` flag to show usage details on the command line.

### Options

The following options are available:

- `-api-token-id`:  BookStack api token id (defaults to `BS_TOKEN_ID` environment option)
- `-api-token-secret`: BookStack api token secret (defaults to `BS_TOKEN_SECRET` environment option)
- `-base-url`: Your BookStack base url (defaults to `BS_URL` environment option)
- `-format`: Format to used for reading pages [txt/html/pdf/md] (defaults to `txt`)

## Building

The source can be built using Go like so:

```bash
# Download required modules
go mod download

# Build code
go build
```

## Known Issues

- File sizes will appear wrong, at least until files are accessed, due to not knowing actual sizes without performing (expensive) API requests.
- Sometimes it won't unmount correctly, requiring a manual `sudo umount <path>`. 

## Contributions

Please report bugs and propose changes in this fork's issue tracker, not the original project's.

This fork is developed with AI assistance. The maintainer is responsible for reviewing, testing and accepting changes.

## Licensing & Attribution

This project code is provided under an [MIT License](./LICENSE).

This project makes heavy use of the [bazil/fuse](https://github.com/bazil/fuse) library, which also makes use of software from other sources. These become part of any binaries built using this project's source code. The copyright & license details of these can also bee seen in our [LICENSE](./LICENSE) file.