# OCA Schema 출처

**한국어** | [English](en/schema-sources.md)

메시지 타입과 검증 코드는 2026-07-16에 OCA 공식 다운로드 페이지에서 받은 Part 3
JSON Schema를 기준으로 생성했습니다. 생성 후 원본 JSON과 생성 도구는 저장소에서
제외했습니다.

- 공식 다운로드: https://openchargealliance.org/my-oca/ocpp/
- OCPP 1.6 all files and errata ZIP SHA-256:
  `2a1d80284ca60449e85951fc55bc0538b5d45bd6f97c6d9228745acacb52c11b`
- OCPP 2.0.1 Edition 4 all files ZIP SHA-256:
  `192482c82a5e27a2319d2142be2d8c074b68a22851ff5a12d0541efc1eda775a`
- OCPP 2.1 Edition 2 all files ZIP SHA-256:
  `a306ddcca06936ba9de3c1c436d728fc74289367aa1c393f73b0deb2180c217e`
- OCPP 1.6 Security Whitepaper edition 4 `JSON_schemas.zip` SHA-256:
  `5c69b84a5b4efe99d90a6c432034f726894c51a02203c274c00c361caf15a889`

OCA는 errata를 낼 때마다 2.0.1/2.1의 전체 ZIP을 교체하므로 지금 내려받으면 위 값과
다를 수 있습니다. 그 안의 JSON Schema ZIP은 바뀌지 않았습니다.

- OCPP 2.0.1 `OCPP-2.0.1_part3_JSON_schemas.zip`:
  `6279c40b74929cce7fca439622194a8890a0d250de5665f3e4d80ef8529c51ce`
- OCPP 2.1 `OCPP-2.1_part3_JSON_schemas.zip`:
  `af012407f31f6e24600068c0f96759115a40eadcacb48e0a10eae8ccaf1cc499`

생성 당시 파일 수는 OCPP 1.6 56개, OCPP 2.0.1 128개, OCPP 2.1 181개였으며,
각 파일은 공식 ZIP과 byte 단위로 일치함을 확인했습니다. 이후 Security Whitepaper
스키마에서 `v16`에 22개를 추가했습니다. OCPP와 원본 Schema의
저작권 및 라이선스는 Open Charge Alliance에 있습니다.

checksum만으로는 원본 스키마가 변조되지 않았다는 것만 확인할 수 있을 뿐, 그
스키마로부터 생성된 Go 코드가 실제로 스키마를 충실히 반영하는지는 증명하지
못합니다. 이 부분을 직접 확인하고 싶다면
[seanlee0923/ocpp-schema-gen](https://github.com/seanlee0923/ocpp-schema-gen)을
참고하세요 — 위 세 버전의 365개 생성 파일을 처음부터 재생성해서 이
저장소의 `v16`/`v201`/`v21` 파일과 byte 단위로 동일함을 독립적으로 재현할 수
있는 별도의 생성기입니다. Whitepaper의 22개 파일도 ZIP의 `schema` 디렉터리를
`-version 1.6`으로 생성하면 같게 나옵니다.
