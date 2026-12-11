# OCA Schema provenance

[한국어](../schema-sources.md) | **English**

Message types and validation code were generated on 2026-07-16 from the
Part 3 JSON Schemas downloaded from the official OCA download page. After
generation, the original JSON files and the generator tooling were removed
from the repository.

- Official download: https://openchargealliance.org/my-oca/ocpp/
- OCPP 1.6 all files and errata ZIP SHA-256:
  `2a1d80284ca60449e85951fc55bc0538b5d45bd6f97c6d9228745acacb52c11b`
- OCPP 2.0.1 Edition 4 all files ZIP SHA-256:
  `192482c82a5e27a2319d2142be2d8c074b68a22851ff5a12d0541efc1eda775a`
- OCPP 2.1 Edition 2 all files ZIP SHA-256:
  `a306ddcca06936ba9de3c1c436d728fc74289367aa1c393f73b0deb2180c217e`
- OCPP 1.6 Security Whitepaper edition 4 `JSON_schemas.zip` SHA-256:
  `5c69b84a5b4efe99d90a6c432034f726894c51a02203c274c00c361caf15a889`

OCA replaces the whole 2.0.1 and 2.1 ZIPs with every errata release, so a
download made now may not match the values above. The JSON Schema ZIPs inside
have not changed.

- OCPP 2.0.1 `OCPP-2.0.1_part3_JSON_schemas.zip`:
  `6279c40b74929cce7fca439622194a8890a0d250de5665f3e4d80ef8529c51ce`
- OCPP 2.1 `OCPP-2.1_part3_JSON_schemas.zip`:
  `af012407f31f6e24600068c0f96759115a40eadcacb48e0a10eae8ccaf1cc499`

At generation time there were 56 OCPP 1.6 files, 128 OCPP 2.0.1 files, and
181 OCPP 2.1 files, each verified byte-for-byte identical to the official
ZIP contents. 22 files were later added to `v16` from the Security Whitepaper
schemas. Copyright and licensing of OCPP and the original schemas
belong to the Open Charge Alliance.

A checksum only proves the source schema wasn't tampered with — it doesn't
prove the Go code generated from it actually reflects that schema
faithfully. To verify that part yourself, see
[seanlee0923/ocpp-schema-gen](https://github.com/seanlee0923/ocpp-schema-gen),
an independent generator that reproduces the 365 generated files of the three
versions above from scratch and lets you diff them byte-for-byte
against this repository's `v16`/`v201`/`v21` files. Running it with
`-version 1.6` on the whitepaper ZIP's `schema` directory reproduces the other
22.
