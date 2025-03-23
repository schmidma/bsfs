# BookStack FileSystem

A [FUSE](https://docs.kernel.org/filesystems/fuse.html) based filesystem which lists the contents of a BookStack instance via REST API exports. This allows browser via the books, chapters and pages of an instance like normal directories & files on a filesystem.

Note: This is a demo project to test out the idea, and has not been written with lacking expertise of the language & APIs used while also missing tests, so it's prone to issues. Also, this should not be used for BookStack backup operations since this uses pages exports, which would lack much of the detail and metadata needed for actual BookStack backup.

## Todo

- Finish readme
  - Download of binaries 
- Add link from api-scripts repo, community scripts section

## Requirements

- A linux system to run this on (Only tested on Fedora so far).
- A BookStack instance, on a relatively recent version (tested on v25.02).
  - Working REST API access credentials for your instance.

## Usage

Run the application, passing in an existing directory path to use as the mount point:

```bash
./bsfs [options] <mount-point>

# Simple example
./bsfs /mnt/bookstack

# Mount with html-based pages
./bsfs -format html /mnt/bookstack

# Specify connection options via command line
./bsfs -base-url=https://docs.example.com -api-token-id=abc123 -api-token-secret=def456 /mnt/bookstack
```

You'll need to configure access to your BookStack instance either through options, or via environment variables. See the [options](#options) section below for details of this.

You can run `./bsfs --help` to show usage details on the command line.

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

- File sizes will often appear wrong, at least until files are accessed, due to not knowing actual sizes without performing (expensive) API requests.

## Contributions

Feel free to raise issues for bugs experienced. I'd also welcome pull requests for fixing issues.
Issues for feature requests can also be opened but keep in mind the scope of this will be kept fairly narrow to avoid maintenance burden.

## Licensing & Attribution

This project code is provided under an [MIT License](./LICENSE).

This project makes heavy use of the [bazil/fuse](https://github.com/bazil/fuse) library, which also makes use of software from other sources. These become part of any binaries built using this project's source code. The copyright & license details of these can also bee seen in our [LICENSE](./LICENSE) file.