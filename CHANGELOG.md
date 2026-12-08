# Changelog

## v0.1.0 (2026-12-08)

### Breaking Changes

- **chart:** serve metrics on their own port and Service ([#118](https://github.com/ostendorf-cloud/qarr/pull/118))

### Features

- **web:** fill the operator into the legal pages without JavaScript ([#120](https://github.com/ostendorf-cloud/qarr/pull/120))
- **metrics:** export code and MCP call metrics ([#112](https://github.com/ostendorf-cloud/qarr/pull/112))
- read the operator facts from the deployment ([#107](https://github.com/ostendorf-cloud/qarr/pull/107))
- **chart:** add ServiceMonitor and scraper rule for the admin port ([#101](https://github.com/ostendorf-cloud/qarr/pull/101))
- **chart:** validate trusted proxies and limit ingress ([#93](https://github.com/ostendorf-cloud/qarr/pull/93))
- **mcpserver:** audit refused tokens through OnRefusal ([#87](https://github.com/ostendorf-cloud/qarr/pull/87))
- **mcp:** add an MCP endpoint that creates codes ([#83](https://github.com/ostendorf-cloud/qarr/pull/83))
- **api:** add the key authenticated code endpoint ([#75](https://github.com/ostendorf-cloud/qarr/pull/75))
- **batch:** generate codes from a CSV in the browser ([#74](https://github.com/ostendorf-cloud/qarr/pull/74))
- **logos:** offer preset logos from a bucket or a directory ([#69](https://github.com/ostendorf-cloud/qarr/pull/69))
- **web:** save a brand's colours and logo as a named template ([#42](https://github.com/ostendorf-cloud/qarr/pull/42))
- **web:** guided forms for WiFi, vCard, appointment, telephone and SEPA ([#40](https://github.com/ostendorf-cloud/qarr/pull/40))
- **web:** generate the qarr theme from two seed colours ([#37](https://github.com/ostendorf-cloud/qarr/pull/37))
- **legal:** serve imprint and privacy with the govue legal routes ([#36](https://github.com/ostendorf-cloud/qarr/pull/36))
- **analytics:** count page views with govue and Umami ([#34](https://github.com/ostendorf-cloud/qarr/pull/34))
- **url:** carry the configuration in the page URL fragment ([#17](https://github.com/ostendorf-cloud/qarr/pull/17))
- **qr:** encode, draw and verify a code in the browser ([#12](https://github.com/ostendorf-cloud/qarr/pull/12))

### Bug Fixes

- **deps:** update module github.com/modelcontextprotocol/go-sdk to v1.9.1 ([#125](https://github.com/ostendorf-cloud/qarr/pull/125))
- **deps:** update govue to v0.18.0 ([#124](https://github.com/ostendorf-cloud/qarr/pull/124))
- **mcpserver:** count blocked refusals instead of queueing them ([#115](https://github.com/ostendorf-cloud/qarr/pull/115))
- **deps:** update govue to v0.16.0 and cap the MCP body ([#105](https://github.com/ostendorf-cloud/qarr/pull/105))
- **deps:** update module github.com/modelcontextprotocol/go-sdk to v1.9.0 ([#89](https://github.com/ostendorf-cloud/qarr/pull/89))
- **deps:** update govue to v0.13.0 ([#82](https://github.com/ostendorf-cloud/qarr/pull/82))
- **ci:** use the client id for the release app token ([#76](https://github.com/ostendorf-cloud/qarr/pull/76))
- **deps:** update govue to v0.12.0 ([#71](https://github.com/ostendorf-cloud/qarr/pull/71))
