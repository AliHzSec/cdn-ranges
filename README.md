# CDN IP Ranges Collector

A Go collector that retrieves official provider feeds, validates their response structures, extracts CDN-related IPv4 and IPv6 prefixes, and publishes deterministic TXT and JSON datasets.

Updates are full rebuilds. Every enabled provider and every configured source is mandatory: a retrieval, schema, or prefix-validation error stops the run and preserves the existing dataset. GitHub Actions runs the tests and updater every six hours and commits only real dataset changes.

## Supported providers

The following providers are enabled in [`config/providers.yaml`](config/providers.yaml). Coverage is limited to the meaning of each listed official feed.

| Provider        | Source and extraction policy                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| --------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Fastly          | [Public IP list](https://api.fastly.com/public-ip-list): `addresses` and `ipv6_addresses`.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    |
| Imperva         | [Integration IP list](https://my.imperva.com/api/integration/v1/ips): IPv4 and IPv6 ranges, with API status validation.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       |
| Incapsula       | [Integration IP list](https://my.incapsula.com/api/integration/v1/ips): independently parsed even though its current response matches Imperva.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |
| AWS CloudFront  | [CloudFront location list](https://d7uri8nf7uskq.cloudfront.net/tools/list-cloudfront-ips): global and regional-edge lists.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |
| AWS             | [AWS IP ranges](https://ip-ranges.amazonaws.com/ip-ranges.json): only `CLOUDFRONT` and `CLOUDFRONT_ORIGIN_FACING`, for both address families. Other AWS services are excluded.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |
| Microsoft Azure | [Current Service Tags download](https://www.microsoft.com/en-us/download/details.aspx?id=56519): only `AzureFrontDoor.Frontend` and `AzureFrontDoor.Backend`. The updater discovers the current weekly JSON URL from the stable download page. Reserved `FirstParty` and `MicrosoftSecurity` tags are excluded because they represent selected Microsoft services hosted on Front Door, rather than general Front Door traffic. See [Microsoft's service-tag definitions](https://learn.microsoft.com/en-us/azure/virtual-network/service-tags-overview) and [Front Door origin guidance](https://learn.microsoft.com/en-us/azure/frontdoor/origin-security). |
| Cloudflare      | Official [IPv4](https://www.cloudflare.com/ips-v4) and [IPv6](https://www.cloudflare.com/ips-v6) lists.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       |
| CDN77           | [Public prefix list](https://prefixlists.tools.cdn77.com/public_lmax_prefixes.json).                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          |
| Sotoon          | [Edge IP list](https://edge.sotoon.ir/ip-list.json), using HTTPS instead of the originally supplied HTTP URL.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| QUIC.cloud      | [Edge address list](https://quic.cloud/ips). Bare IPv4 and IPv6 addresses separated by HTML `<br>` tags become `/32` and `/128` prefixes.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
| CacheFly        | [Reverse-proxy ranges](https://cachefly.cachefly.net/ips/rproxy.txt).                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| ArvanCloud      | Official [IPv4](https://napi.arvancloud.ir/cdn/ips/v4) and [IPv6](https://napi.arvancloud.ir/cdn/ips/v6) CDN lists.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |
| ParsPack        | [CDN prefix list](https://parspack.com/cdnips.txt).                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |
| Bunny           | Official [IPv4](https://api.bunny.net/system/edgeserverlist/plain) and [IPv6](https://api.bunny.net/system/edgeserverlist/ipv6/plain) edge-server lists. Bare addresses become host prefixes.                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| Gcore           | [CDN public IP list](https://api.gcore.com/cdn/public-ip-list). This feed is JSON (`addresses` and `addresses_v6`), despite being grouped with TXT sources in the initial source list.                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| KeyCDN          | [Origin Shield prefixes](https://www.keycdn.com/shield-prefixes.json). This covers the published Origin Shield infrastructure, not a complete list of KeyCDN edge addresses.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |

There are 16 enabled providers. Duplicate prefixes shared by providers are emitted once.

## Reviewed but excluded sources

These sources retain dedicated parsers and fixtures for independent maintenance, but are disabled in the primary CDN dataset.

| Provider      | Classification and reason for exclusion                                                                                                                                                                                                                                                                   |
| ------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Google Cloud  | `cloud.json` contains broad `Google Cloud` regional ranges. Its live schema has no Cloud CDN-specific service value, so including it would publish customer and other cloud infrastructure. Classified as `cloud`.                                                                                        |
| Google        | `goog.json` covers broad Google infrastructure without a field that identifies Cloud CDN ranges. Classified as `cloud`.                                                                                                                                                                                   |
| Bing          | `bingbot.json` explicitly describes Bingbot crawler addresses. Classified as `crawler`, not CDN.                                                                                                                                                                                                          |
| Oracle        | The feed contains regional `OCI`, `OSN`, and `OBJECT_STORAGE` ranges, with no CDN-specific selection. Classified as `cloud`.                                                                                                                                                                              |
| DigitalOcean  | `google.csv` is a five-column geolocation inventory of regional cloud prefixes, not a CDN service list. Classified as `cloud`.                                                                                                                                                                            |
| Microsoft XML | `PublicIPs_20200824.xml` is a deprecated regional Azure compute feed without CDN service tags. The current Service Tags JSON is used for Azure Front Door instead. Classified as `cloud`.                                                                                                                 |
| Derak         | Temporarily disabled pending source clarification: the live IPv4 response includes the private RFC1918 prefix `192.168.204.48/28` alongside public CDN ranges. The parser remains available and tested, but the feed is not published until that anomaly is resolved or its intended meaning is verified. |

The `dataset` configuration field leaves room for future cloud-provider and crawler outputs. This version rejects enabling a non-`cdn` dataset so those sources cannot accidentally enter the primary files.

## How it works

1. Load and strictly validate the YAML configuration.
2. Process each enabled provider and every source in order.
3. Fetch responses with HTTP timeouts, redirect limits, a bounded response size, configurable User-Agent, and retries for transient network errors and HTTP statuses.
4. Run the provider's own parser. Required fields and types are checked, malformed payloads are rejected, and an empty result is an error.
5. Parse every prefix with `net/netip` and canonicalize host bits. Bare addresses are converted only by parsers whose official feeds publish addresses.
6. Canonicalize, deduplicate, and sort the combined prefixes: IPv4 first by address and prefix length, then IPv6.
7. Build all six TXT and JSON files in memory from the same normalized slice.
8. Compare each generated file with the existing file. Unchanged files are not rewritten.
9. Stage changed files in the output directory, sync them, and atomically rename them into place. Already-replaced files are rolled back if a later rename or directory sync fails.

No existing output is read as collector input, so removed provider ranges disappear on the next successful rebuild. Errors identify the provider and source URL. Disabled providers are not fetched.

## Output files

| File                      | Contents                                               |
| ------------------------- | ------------------------------------------------------ |
| `data/cdn-ranges.txt`     | All IPv4 and IPv6 CIDRs, one per line.                 |
| `data/cdn-ranges.json`    | The same complete dataset as an array of CIDR strings. |
| `data/cdn-ranges-v4.txt`  | IPv4 CIDRs only, one per line.                         |
| `data/cdn-ranges-v4.json` | The same IPv4 dataset as a JSON array.                 |
| `data/cdn-ranges-v6.txt`  | IPv6 CIDRs only, one per line.                         |
| `data/cdn-ranges-v6.json` | The same IPv6 dataset as a JSON array.                 |

TXT files contain no headers or comments. JSON files contain only arrays of strings; there is no metadata. Normalization deduplicates identical canonical CIDRs but does not merge adjacent or overlapping networks.

## Repository structure

```text
cdn-ranges/
├── .github/workflows/update.yml  # Scheduled tests, rebuild, and conditional commit
├── cmd/cdn-ranges/main.go        # Command-line entry point
├── config/providers.yaml         # Sources, parser IDs, dataset classes, and enabled flags
├── data/                         # Generated TXT and JSON datasets
├── internal/
│   ├── config/                   # Strict YAML loading and validation
│   ├── fetcher/                  # Format-agnostic HTTP retrieval
│   ├── providers/                # One parser implementation per provider
│   ├── iprange/                  # IPRange model and netip validation
│   ├── normalizer/               # Canonicalization, deduplication, sorting, family splits
│   ├── exporter/                 # TXT and JSON generation from one shared dataset
│   └── updater/                  # Full rebuild, discovery, and transactional publication
├── tests/fixtures/               # Independent representative response fixtures
├── go.mod
├── README.md
└── LICENSE
```

The only non-standard-library dependency is `gopkg.in/yaml.v3` for YAML decoding.

## Running locally

Go 1.23 or newer is required.

Run all tests:

```sh
go test ./...
```

Rebuild the dataset with the default configuration and output directory:

```sh
go run ./cmd/cdn-ranges
```

Use custom paths:

```sh
go run ./cmd/cdn-ranges -config config/providers.yaml -output data
```

The command exits nonzero and leaves existing outputs in place if any mandatory source fails.

## Enabling or disabling a provider

Set `enabled: false` to disable retrieval without deleting its configuration:

```yaml
- name: fastly
  enabled: false
  parser: fastly
  dataset: cdn
  sources:
    - https://api.fastly.com/public-ip-list
```

Set `enabled: true` only after verifying that the source represents the intended dataset. Every source under an enabled provider is required. Keep `dataset: cdn` for primary-output providers; `cloud` and `crawler` entries must remain disabled until separate exporters are implemented.

Fetcher settings are also in `config/providers.yaml`:

```yaml
fetcher:
  timeout: 45s
  user_agent: cdn-ranges/1.0 (+https://github.com/AliHzSec/cdn-ranges)
  max_retries: 2
  retry_delay: 500ms
  max_body_bytes: 16777216
```

## Adding a new provider

1. Verify the official documentation and actual response. Determine whether the feed is CDN-specific or needs service-level filtering.
2. Add a representative response to `tests/fixtures`, including both address families when the source provides them.
3. Create `internal/providers/<provider>.go` with that provider's own `Parse` method and explicit response schema. Validate required fields, reject empty results, and use `iprange.Parse` or `iprange.ParseAddr` for IP validation. Do not call another provider's parser, even when response formats match.
4. Register the new parser ID in `providers.ByName` in `internal/providers/parser.go`.
5. Add independent tests for valid data, empty and malformed responses, renamed fields, wrong field types, invalid CIDRs, extra fields, and comments where applicable.
6. Add the provider and all required source URLs to `config/providers.yaml`. Keep it disabled until its CDN relevance is established.
7. Run formatting, tests, and a complete local rebuild:

```sh
goimports -w internal/providers/<provider>.go internal/providers/<provider>_test.go
go test ./...
go run ./cmd/cdn-ranges
```

A provider such as Microsoft that publishes a current download through a stable landing page can additionally implement `providers.Discoverer`. Discovery remains provider-specific; the HTTP fetcher stays format-agnostic.

## Automation

[`.github/workflows/update.yml`](.github/workflows/update.yml) runs at minute 17 of every sixth hour and on manual dispatch. A concurrency group prevents overlapping updates. The workflow runs all tests before rebuilding and pushes a commit with message `chore: update CDN IP ranges` only when files under `data` changed. A failed test, fetch, parse, validation, export, or Git operation fails the workflow without publishing a partial dataset.

Scheduled workflows run on the repository's default branch and require workflow permissions that allow contents to be written.

## License

MIT. See [LICENSE](LICENSE).
