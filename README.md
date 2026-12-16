moov-io/paygate
===

## Project Status

**Deprecated:** PayGate is no longer recommended for new production deployments. The last release is v0.10.4 (July 2021), and [moov-io/customers](https://github.com/moov-io/customers), which PayGate uses for customer and account data, is archived. For ACH file uploads, use [moov-io/achgateway](https://github.com/moov-io/achgateway). Please read [our guide to achgateway](https://moov.io/blog/education/ach-gateway-guide/) and give us feedback on the design or your experience.

We have also realized that KYC/KYB, data modeling, workflows, and risk analysis are difficult to open-source. We are interested in hearing how you have solved these problems internally and want to develop something in the open. Thank you to everyone who has contributed and helped us grow.

<hr />

[![GoDoc](https://godoc.org/github.com/moov-io/paygate?status.svg)](https://godoc.org/github.com/moov-io/paygate)
[![Build Status](https://github.com/moov-io/paygate/workflows/Go/badge.svg)](https://github.com/moov-io/paygate/actions)
[![Coverage Status](https://codecov.io/gh/moov-io/paygate/branch/master/graph/badge.svg)](https://codecov.io/gh/moov-io/paygate)
[![Go Report Card](https://goreportcard.com/badge/github.com/moov-io/paygate)](https://goreportcard.com/report/github.com/moov-io/paygate)
[![Apache 2 licensed](https://img.shields.io/badge/license-Apache2-blue.svg)](https://raw.githubusercontent.com/moov-io/paygate/master/LICENSE)

Moov Paygate is a RESTful HTTP API enabling Automated Clearing House ([ACH](https://en.wikipedia.org/wiki/Automated_Clearing_House)) transactions and returns to be processed with an Originating Depository Financial Institution (ODFI) without a deep understanding of a full NACHA file specification.

If you believe you have identified a security vulnerability please responsibly report the issue as via email to security@moov.io. Please do not post it to a public issue tracker.

Docs: [Project](https://moov-io.github.io/paygate/) | [API Endpoints](https://moov-io.github.io/paygate/api/) | [Admin API Endpoints](https://moov-io.github.io/paygate/admin/)

This project is sponsored by Moov Financial, Inc which offers commercial support, hosting, and additional features. Refer to our [Moov's payout documentation](https://moov.io/payouts/) for more information.

## Getting Started

We publish a [public Docker image `moov/paygate`](https://hub.docker.com/r/moov/paygate/) from Docker Hub or use this repository. The default bind addresses are `:8082` for the HTTP API and `:9092` for the admin server (including `/metrics` in Prometheus format). PayGate does not start from built-in defaults alone: if you omit `-config` and `CONFIG_FILE`, the server loads `./examples/config.yaml` when that file is present, and exits with an error if it is not. The example config uses Docker hostnames (`ftp`, `customers`) and a `/storage` merge directory, so it is meant to be used with the Compose file below. We also have docker images for [OpenShift](https://quay.io/repository/moov/paygate?tab=tags).

Transfers require the [Customers](https://github.com/moov-io/customers), [Fed](https://github.com/moov-io/fed), and [Watchman](https://github.com/moov-io/watchman) services. The Compose file starts those dependencies along with an FTP server and PayGate.

Start PayGate and its dependencies from the repository root:
```
docker compose up
```

Create an example Transfer
```
go run examples/getting-started/main.go
```
```
Created source customer c85241ebaefac6528c1846cbdd85f2d2e042a5e2
Customer status is verified
Created source customer account bd601bb31048dcfa2175960c325bff84af148391
Approved source account
===========
Created destination customer 5993450c0e10fcbcfbf6135f157fbb743dd1a804
Customer status is verified
Created destination customer account 0d990260d53ea1eed77d8e376f570e8db05f5fd2
Approved destination account
===========
Transfer id is 2118a7371713b495c171fa452660e66cb3205561
===========
{
  "transferID": "2118a7371713b495c171fa452660e66cb3205561",
  "amount": {
    "currency": "USD",
    "value": 125
  },
  "source": {
    "customerID": "c85241ebaefac6528c1846cbdd85f2d2e042a5e2",
    "accountID": "bd601bb31048dcfa2175960c325bff84af148391"
  },
  "destination": {
    "customerID": "5993450c0e10fcbcfbf6135f157fbb743dd1a804",
    "accountID": "0d990260d53ea1eed77d8e376f570e8db05f5fd2"
  },
  "description": "test transfer",
  "status": "processed",
  "sameDay": false,
  "processedAt": "2026-12-16T16:23:15.844029997Z",
  "created": "2026-12-16T16:23:15.297263987Z",
  "traceNumbers": [
    "221475786567639",
    "221475786567640"
  ]
}

Success! A Transfer was created.
An ACH file was uploaded to the test FTP server.
docker compose mounts ./testdata/ftp-server into the FTP container at /data,
so uploaded files appear on the host at ./testdata/ftp-server/outbound/

Uploaded files:
testdata/ftp-server/outbound/20261216-1623-071000301.ach
```

The getting-started program waits and retries `PUT /trigger-cutoff` so the transfer can be merged before it is marked processed. A single cutoff call made immediately after creating the transfer can race that merge and leave the transfer `pending`. Uploaded files are listed from `./testdata/ftp-server/outbound/` on the host because Compose mounts that directory into the FTP container at `/data`.

View all uploaded files with [`achcli`](https://github.com/moov-io/ach#command-line) from [moov-io/ach](https://github.com/moov-io/ach).

```
achcli ./testdata/ftp-server/outbound/*.ach
```

<details>
<summary>Uploaded ACH file</summary>

```
Describing ACH file './testdata/ftp-server/outbound/20200710-071000301.ach'

  Origin     OriginName    Destination  DestinationName  FileCreationDate  FileCreationTime
  221475786  Teachers FCU  071000301    FRBATLANTA       200710            1259

  BatchNumber  SECCode  ServiceClassCode  CompanyName  DiscretionaryData  Identification  EntryDescription  DescriptiveDate
  1            PPD      200               John Doe                        MOOVO3S6TA      test trans        200710

    TransactionCode  RDFIIdentification  AccountNumber      Amount  Name                    TraceNumber      Category
    32               10200101            654321             125     Jane Doe                221475784797987

    TransactionCode  RDFIIdentification  AccountNumber      Amount  Name                    TraceNumber      Category
    27               22147578            123456             125     John Doe                221475784797988

  BatchCount  BlockCount  EntryAddendaCount  TotalDebitAmount  TotalCreditAmount
  1           1           2                  125               125
```

</details>


## Running from source

To run the PayGate binary on the host while its dependencies run in Docker:

```
mkdir -p storage
docker compose up customers fed watchman ftp smtp
go run ./cmd/server -config examples/config.localhost.yaml
```

`examples/config.localhost.yaml` points Customers at `http://localhost:8087`, FTP at `localhost:2121`, and writes merged files under `./storage/`. In another terminal you can still run `go run examples/getting-started/main.go` once the server is up.

If you run `go run ./cmd/server` with no `-config` flag, PayGate tries to load `./examples/config.yaml`. That file is written for Compose (Docker DNS names and `/storage`) and will not work from a typical host checkout.

## Micro-Deposits

Micro Deposits are used to validate a customer can access an account at another Financial Institution. Typically they are two deposits under $0.50 and a balancing withdraw. The customer supplies both deposited amounts as verification.

> **Note:** This flow does not work with the current Compose images. PayGate creates and processes the micro-deposits, but the verification step fails in Customers, and the account is not validated. Customers is archived, so this flow is not maintained. The example stops with an error when verification fails.

Start PayGate and its dependencies:
```
docker compose up
```

Setup the micro-deposit account to originate from.
```
go run examples/micro-deposits-setup/main.go
```
```
Created micro-deposit source customer df7a3f35038be2b3e332625e94b58b66fed703b8
Customer status is verified
Created customer account 460026b50830443a77253a0e6c7ca1bebae8a731
Approved micro-deposit source account
===========
In ./examples/config.yaml replace the 'validation:' YAML block with:
validation:
  microDeposits:
    source:
      customerID: "df7a3f35038be2b3e332625e94b58b66fed703b8"
      accountID: "460026b50830443a77253a0e6c7ca1bebae8a731"
      organization: "moov"
===========

Restart PayGate with 'docker compose up' and run go run examples/micro-deposits/main.go
```

After updating PayGate's config and restarting (`docker compose restart`)

```
go run examples/micro-deposits/main.go
```
```
Created customer 2774a3f7a5eef61dd6e2a18ac5d939dd35099161 to approve
Customer status is verified
Created destination customer account bd2b81017ecf791cdb3e722eebbe675ae67357d9
Initiating micro-deposits...
Initiated micro-deposits for destination account
Found micro-deposits: [
  {
    "currency": "USD",
    "value": 21
  },
  {
    "currency": "USD",
    "value": 2
  },
]
Customer accounts: [
  {
    "accountID": "bd2b81017ecf791cdb3e722eebbe675ae67357d9",
    "maskedAccountNumber": "**4321",
    "routingNumber": "102001017",
    "status": "validated",
    "type": "Checking"
  }
]
Success! The account was validated with micro-deposits

An ACH file was uploaded to a test FTP server at ./testdata/ftp-server/outbound/
total 8
-rw-r--r--  1 adam  staff  1900 Jul 10 10:17 20200710-071000301.ach
```

View all uploaded files with [`achcli`](https://github.com/moov-io/ach#command-line) from [moov-io/ach](https://github.com/moov-io/ach).

```
achcli ./testdata/ftp-server/outbound/*.ach
```

<details>
<summary>Uploaded ACH file</summary>

```
Describing ACH file './testdata/ftp-server/outbound/20200710-071000301.ach'

  Origin     OriginName    Destination  DestinationName  FileCreationDate  FileCreationTime
  221475786  Teachers FCU  071000301    FRBATLANTA       200710            1315

  BatchNumber  SECCode  ServiceClassCode  CompanyName     DiscretionaryData  Identification  EntryDescription  DescriptiveDate
  1            PPD      220               Micro Deposits                     MOOVO3S6TA      validation        200710

    TransactionCode  RDFIIdentification  AccountNumber      Amount  Name                    TraceNumber      Category
    22               10200101            654321             15      Jane Doe                221475787457191

  BatchNumber  SECCode  ServiceClassCode  CompanyName     DiscretionaryData  Identification  EntryDescription  DescriptiveDate
  2            PPD      220               Micro Deposits                     MOOVO3S6TA      validation        200710

    TransactionCode  RDFIIdentification  AccountNumber      Amount  Name                    TraceNumber      Category
    22               10200101            654321             25      Jane Doe                221475783240158

  BatchNumber  SECCode  ServiceClassCode  CompanyName  DiscretionaryData  Identification  EntryDescription  DescriptiveDate
  3            PPD      225               Jane Doe                        MOOVO3S6TA      validation        200710

    TransactionCode  RDFIIdentification  AccountNumber      Amount  Name                    TraceNumber      Category
    27               10200101            654321             40      Jane Doe                221475781875397

  BatchCount  BlockCount  EntryAddendaCount  TotalDebitAmount  TotalCreditAmount
  3           2           3                  40                40
```

</details>

## Next Steps

Read over our [PayGate documentation](https://moov-io.github.io/paygate/) for [configuration files](https://moov-io.github.io/paygate/config.html), api and admin endpoints, [ACH details](https://moov-io.github.io/paygate/ach) and more information.

## Getting Help

 channel | info
 ------- | -------
 [Project Documentation](https://moov-io.github.io/paygate/) | Our project documentation available online.
 Twitter [@moov](https://twitter.com/moov)	| You can follow Moov.io's Twitter feed to get updates on our project(s). You can also tweet us questions or just share blogs or stories.
 [GitHub Issue](https://github.com/moov-io) | If you are able to reproduce a problem please open a GitHub Issue under the specific project that caused the error.
 [moov-io slack](https://slack.moov.io/) | Join our slack channel (`#paygate`) to have an interactive discussion about the development of the project.

## Supported and Tested Platforms

- 64-bit Linux (Ubuntu, Debian), macOS, and Windows

## Contributing

Yes please! Please review our [Contributing guide](CONTRIBUTING.md) and [Code of Conduct](https://github.com/moov-io/ach/blob/master/CODE_OF_CONDUCT.md) to get started! Checkout our [issues for first time contributors](https://github.com/moov-io/paygate/contribute) for something to help out with.

Paygate includes several "long" tests which spawn Docker containers, make requests over the internet, and perform more complicated tests. To skip these long tests add the `-short` flag to `go test`.

This project uses [Go Modules](https://github.com/golang/go/wiki/Modules) and uses Go 1.26 or higher. See [Golang's install instructions](https://golang.org/doc/install) for help setting up Go. You can download the source code and we offer [tagged and released versions](https://github.com/moov-io/paygate/releases/latest) as well. We highly recommend you use a tagged release for production.

### Further Reading

- [The default banking-as-a-service platform will be developer-first](https://www.kunle.app/feb-2020-permissionless-issuing.html)

### Test Coverage

Improving test coverage is a good candidate for new contributors while also allowing the project to move more quickly by reducing regressions issues that might not be caught before a release is pushed out to our users. One great way to improve coverage is by adding edge cases and different inputs to functions (or [contributing and running fuzzers](https://github.com/dvyukov/go-fuzz)).

Tests can run processes (like sqlite databases), but should only do so locally.

Each PR should increase the overall coverage, if possible. You can run `make cover-test` to save a coverage profile and `make cover-web` to open the HTML view in your default browser.

## License

Apache License 2.0 See [LICENSE](LICENSE) for details.

## Google Cloud Run Button
[![Run on Google Cloud](https://deploy.cloud.run/button.svg)](https://deploy.cloud.run/?git_repo=https://github.com/moov-io/paygate)
