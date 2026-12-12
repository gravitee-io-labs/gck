# Changelog

## [1.7.2](https://github.com/gravitee-io-labs/gck/compare/v1.7.1...v1.7.2) (2026-12-12)


### Bug Fixes

* install into the target cluster, not the current kube context ([b46b16e](https://github.com/gravitee-io-labs/gck/commit/b46b16e6b9c5cf73f06959bbf64fdfe226276914))

## [1.7.1](https://github.com/gravitee-io-labs/gck/compare/v1.7.0...v1.7.1) (2026-12-12)


### Bug Fixes

* close idle gateway upstream connections before backends do ([cb14b06](https://github.com/gravitee-io-labs/gck/commit/cb14b06a1bbfc8a7c2c66833be15652b48925f96))
* stop gck create from panicking when no context is configured ([18d7b0e](https://github.com/gravitee-io-labs/gck/commit/18d7b0e47dc43a754717a87630d7bebd2bbe52ea))

## [1.7.0](https://github.com/gravitee-io-labs/gck/compare/v1.6.0...v1.7.0) (2026-12-04)


### Features

* let kind.nodeImage pin the cluster's kubernetes version ([108de89](https://github.com/gravitee-io-labs/gck/commit/108de898a9044eb574f10bb91cfe271e872fca08))


### Bug Fixes

* create clusters on kubernetes 1.37 by default ([c5fe2ec](https://github.com/gravitee-io-labs/gck/commit/c5fe2ec1cad75dd4999638964cfc8ee88e5dce62))
* let a context flag replace its context's kind.nodeImage ([9fd523e](https://github.com/gravitee-io-labs/gck/commit/9fd523e167d839d5c795ef7a5edc4b80d8e14293))

## [1.6.0](https://github.com/gravitee-io-labs/gck/compare/v1.5.1...v1.6.0) (2026-12-01)


### Features

* let gamma's gateway read secrets from vault and 1password ([cddac29](https://github.com/gravitee-io-labs/gck/commit/cddac29da4aba00e18b9d593f36696187460b92e))
* let mockpit give apim's default environment access points ([54bbde4](https://github.com/gravitee-io-labs/gck/commit/54bbde4b139d461257c29c3e3a6a2b13d1b80ec2))
* let vault read 1password secrets through connect ([fd80eb5](https://github.com/gravitee-io-labs/gck/commit/fd80eb5aab15d520d8048b5374d8f200d4df0226))


### Bug Fixes

* stop gateway proxies outliving their cpk controller ([d6b6b3c](https://github.com/gravitee-io-labs/gck/commit/d6b6b3c6d203c3b7e614e97839f8a83b4b420fa6))

## [1.5.1](https://github.com/gravitee-io-labs/gck/compare/v1.5.0...v1.5.1) (2026-10-20)


### Bug Fixes

* look up pull credentials once per registry and retry refused ones anonymously ([eeb89a6](https://github.com/gravitee-io-labs/gck/commit/eeb89a6bdb45b63739c09023df8afe4ddbda5441))
* send Docker CLI credentials with preload pulls ([f204341](https://github.com/gravitee-io-labs/gck/commit/f204341f2f5d86341587325a5d4b5ab73c2ff533))

## [1.5.0](https://github.com/gravitee-io-labs/gck/compare/v1.4.1...v1.5.0) (2026-10-07)


### Features

* garbage-collect the preload registry ([6a1e8a9](https://github.com/gravitee-io-labs/gck/commit/6a1e8a92848b81a51a10e9ed5c557c44823b30d7))

## [1.4.1](https://github.com/gravitee-io-labs/gck/compare/v1.4.0...v1.4.1) (2026-10-01)


### Bug Fixes

* move --set to string array var ([27c90de](https://github.com/gravitee-io-labs/gck/commit/27c90de52806c4b419603028d7c967e98ca1e35f))

## [1.4.0](https://github.com/gravitee-io-labs/gck/compare/v1.3.7...v1.4.0) (2026-09-29)


### Features

* let --use-* override the member gck.yaml selects ([c2909a8](https://github.com/gravitee-io-labs/gck/commit/c2909a801548f40d11abd7c705dd24f5e6ba27fb))
* make gravitee context easier to navigate ([bc01a60](https://github.com/gravitee-io-labs/gck/commit/bc01a60f3a8e6e6b3707cf5912bc488a193c03c9))


### Bug Fixes

* accept contexts as arguments to gck info ([75286ec](https://github.com/gravitee-io-labs/gck/commit/75286ec39503384f8bbfd5acb69d5392146fc1c2))
* drop the config's use when --from replaces its contexts ([152f025](https://github.com/gravitee-io-labs/gck/commit/152f0251ca352b59e3dcfdfb23088764091b3074))
* drop the hardcoded MySQL preload refs of the JDBC alternatives ([ff8bf3e](https://github.com/gravitee-io-labs/gck/commit/ff8bf3e132f60eec47274de848d3955f02b18d0f))
* keep same-named alternative groups of composed contexts apart ([432b10e](https://github.com/gravitee-io-labs/gck/commit/432b10e26a6e367aeec85a2e34334df9301522ef))
* let an implied flag of a composed context take effect there ([717d5cd](https://github.com/gravitee-io-labs/gck/commit/717d5cd626957109544196da82476ede0e036c06))
* reject a use: that names the context's own alternative ([f8393db](https://github.com/gravitee-io-labs/gck/commit/f8393dbcbb1e0303a02705441a8ac32b6c222b13))
* template the image AM's --disable-ui skips from preload ([8e6f2f7](https://github.com/gravitee-io-labs/gck/commit/8e6f2f7c277267193117b8eb1e9195a2832198f0))

## [1.3.7](https://github.com/gravitee-io-labs/gck/compare/v1.3.6...v1.3.7) (2026-09-25)


### Bug Fixes

* render template functions in var defaults ([22f765a](https://github.com/gravitee-io-labs/gck/commit/22f765ac132e94432e1a704c0b540c79bcb2cf35))

## [1.3.6](https://github.com/gravitee-io-labs/gck/compare/v1.3.5...v1.3.6) (2026-09-18)


### Bug Fixes

* do not try and turn unknown ingresses into http routes ([eb2d1af](https://github.com/gravitee-io-labs/gck/commit/eb2d1af25f8026c455d23913e6388dd836fb986e))

## [1.3.5](https://github.com/gravitee-io-labs/gck/compare/v1.3.4...v1.3.5) (2026-09-13)


### Bug Fixes

* never lose the cloud provider controller's output, and prove it reconciles ([aa995d3](https://github.com/gravitee-io-labs/gck/commit/aa995d3d0626554eb403cb4224e9d9d4ee95c576))

## [1.3.4](https://github.com/gravitee-io-labs/gck/compare/v1.3.3...v1.3.4) (2026-09-13)


### Bug Fixes

* fail create when the local DNS server cannot serve its records ([1e4b203](https://github.com/gravitee-io-labs/gck/commit/1e4b203bfabbcdbc3b37695bccb2b36bc06a3d9a))

## [1.3.3](https://github.com/gravitee-io-labs/gck/compare/v1.3.2...v1.3.3) (2026-09-11)


### Bug Fixes

* keep DNS server alive when no record files exist at startup ([be8c652](https://github.com/gravitee-io-labs/gck/commit/be8c6520eb43594c7db9ccc287a96fecfcbd6336))

## [1.3.2](https://github.com/gravitee-io-labs/gck/compare/v1.3.1...v1.3.2) (2026-09-10)


### Bug Fixes

* install Gateway API CRDs synchronously before applying gck-gateway ([2573acf](https://github.com/gravitee-io-labs/gck/commit/2573acf7ec2c23cc46ab2de6399195a2b41e91a1))

## [1.3.1](https://github.com/gravitee-io-labs/gck/compare/v1.3.0...v1.3.1) (2026-08-24)


### Bug Fixes

* support setup dns on linux ([cc4fecb](https://github.com/gravitee-io-labs/gck/commit/cc4fecbe5aa5a0a4c5e0ddf689987929a02f9c8f))

## [1.3.0](https://github.com/gravitee-io-labs/gck/compare/v1.2.1...v1.3.0) (2026-08-11)


### Features

* add grafana and otel contexts ([ab01865](https://github.com/gravitee-io-labs/gck/commit/ab0186504d3d7fd98f866aed68d4784433df86b6))
* add otel collector context ([2df80cf](https://github.com/gravitee-io-labs/gck/commit/2df80cf5a463dfe02a9a6dc22491199cbfa936f4))

## [1.2.1](https://github.com/gravitee-io-labs/gck/compare/v1.2.0...v1.2.1) (2026-07-16)


### Bug Fixes

* guard from panic when creating without config ([50e7cac](https://github.com/gravitee-io-labs/gck/commit/50e7cacbb84e111e8c939af06a862a39e4a562b6))

## [1.2.0](https://github.com/gravitee-io-labs/gck/compare/v1.1.1...v1.2.0) (2026-07-06)


### Features

* sync in cluster and host dns ([a2abbd5](https://github.com/gravitee-io-labs/gck/commit/a2abbd57c920158dac4e6c633bb9aefbf3be0d89))

## [1.1.1](https://github.com/gravitee-io-labs/gck/compare/v1.1.0...v1.1.1) (2026-06-22)


### Bug Fixes

* **patch:** reuse the cluster's create-time context on upgrade ([72fa94f](https://github.com/gravitee-io-labs/gck/commit/72fa94f18790c937e8e165cea891ed40af0dac6f))

## [1.1.0](https://github.com/gravitee-io-labs/gck/compare/v1.0.2...v1.1.0) (2026-06-17)


### Features

* add gamma context ([efdaf3f](https://github.com/gravitee-io-labs/gck/commit/efdaf3f4323d22defea2fef7e5ba73b2981ca451))

## [1.0.2](https://github.com/gravitee-io-labs/gck/compare/v1.0.1...v1.0.2) (2026-06-12)


### Bug Fixes

* revert image suffix for apim ([be02a36](https://github.com/gravitee-io-labs/gck/commit/be02a360bba58f5fa80b556ad1425fed7e6f4e52))

## [1.0.1](https://github.com/gravitee-io-labs/gck/compare/v1.0.0...v1.0.1) (2026-06-12)


### Bug Fixes

* resolve flag template vars from parent context and replace invalid TLS keys ([40d0a9e](https://github.com/gravitee-io-labs/gck/commit/40d0a9e929db71b07ff4f974abda733db036f115))

## [1.0.0](https://github.com/gravitee-io-labs/gck/compare/v0.18.2...v1.0.0) (2026-06-11)


### ⚠ BREAKING CHANGES

* The project has been renamed to gck (Gravitee Cluster Kit) and moved to the gravitee-io-labs organization.

### Features

* add ai tooling for context maintainers ([aad0dfa](https://github.com/gravitee-io-labs/gck/commit/aad0dfa6a2bb7cb741e928e1fe9f87d9c5a9e095))
* add apim mysql variant ([a49dccd](https://github.com/gravitee-io-labs/gck/commit/a49dccd9834e815ad01b1e0e8ce6a8a11ddb84f3))
* add buildArgs and platform to builds ([9fe1fc5](https://github.com/gravitee-io-labs/gck/commit/9fe1fc56b27ffcc0f53d45d1e348097ccd825507))
* add cloud provider kind integration ([e2bb595](https://github.com/gravitee-io-labs/gck/commit/e2bb59597b2e01e73b7f81c24434898a5a4b697c))
* add component level readiness ([fc785c8](https://github.com/gravitee-io-labs/gck/commit/fc785c8da157aa02b55175f7067a9bbce686f08c))
* add create and delete notes for end users ([d3b2929](https://github.com/gravitee-io-labs/gck/commit/d3b292977a87c75c1821948d2fd57187689d8bb8))
* add default feature for registries ([1d2ccda](https://github.com/gravitee-io-labs/gck/commit/1d2ccda67d81fdeda3b3b0f05c5f432d5aabe979))
* add dry run to patch command ([3f62096](https://github.com/gravitee-io-labs/gck/commit/3f620961739125fe9be73d209c527c0c2aa44eae))
* add edge-stack and redis contexts ([e28b942](https://github.com/gravitee-io-labs/gck/commit/e28b942c2d6e986fef5aaff437e5a8bb32f43b29))
* add enable-redis flag for apim contexts ([0fb0497](https://github.com/gravitee-io-labs/gck/commit/0fb0497255f00aa4877900306ded43bd17f0d3ad))
* add gateway and  dns resolution ([241afc3](https://github.com/gravitee-io-labs/gck/commit/241afc3859f18fe9a82afb8ded0428d0a61a8108))
* add gravitee am contexts ([ecf5e33](https://github.com/gravitee-io-labs/gck/commit/ecf5e332bf2fe4208e1ae6e08f00e5b85fec5760))
* add gravitee apim aio context ([c76b287](https://github.com/gravitee-io-labs/gck/commit/c76b2872aa9333f4554d9b7465b91f1c08f22f3c))
* add Gravitee APIM enterprise Kafka context ([3a08db6](https://github.com/gravitee-io-labs/gck/commit/3a08db667ed914c813cc4021a5ba10e462460fb9))
* add info command for contexts ([f58e462](https://github.com/gravitee-io-labs/gck/commit/f58e46294e300903d0f3c41ec6dcd58a6ff06847))
* add kafka registry ([9e48e4b](https://github.com/gravitee-io-labs/gck/commit/9e48e4b9371cc0eef5778dcb81bb9fa7d2fb820c))
* add license volume mounts to ee/kafka gateway and api ([903924f](https://github.com/gravitee-io-labs/gck/commit/903924f39732d26e179d1ecc85f7ea60cf77a4b9))
* add notes.create with connection info for all contexts ([a2bd8d6](https://github.com/gravitee-io-labs/gck/commit/a2bd8d646feb52dbac1700dc10ca179e29971362))
* add patch command ([773c7ee](https://github.com/gravitee-io-labs/gck/commit/773c7ee171bfb59c83e97cb0dc206969ce304756))
* add pg variant for apim aio ([0890681](https://github.com/gravitee-io-labs/gck/commit/08906811aa5d9c9382b0b97d6569d022845e22a5))
* add sew list command and refactor status and delete ([7569e2f](https://github.com/gravitee-io-labs/gck/commit/7569e2f415aebb70e83113017004bfdd59dd3df7))
* add sew validate registry command ([7381dff](https://github.com/gravitee-io-labs/gck/commit/7381dffd00c275d0eaf5ca59c169f5656089da07))
* add skip-preload flag for create and patch ([b7b9f63](https://github.com/gravitee-io-labs/gck/commit/b7b9f636a8b459cd7900a26647cf685dbc92732c))
* add support for authenticated registries ([af265f2](https://github.com/gravitee-io-labs/gck/commit/af265f227e7bd204bd05fad72c5bda1a3d7c6fe7))
* add templating support to sew context ([5e77c43](https://github.com/gravitee-io-labs/gck/commit/5e77c434489ebf986adbaa881a42b3c6ae3cdce3))
* add vault context ([30cb0cc](https://github.com/gravitee-io-labs/gck/commit/30cb0cc099a12287976707f7e21f31915c687200))
* address component dependencies ([87cd00a](https://github.com/gravitee-io-labs/gck/commit/87cd00aabaef3dc42098e644e9ceab7c9866040b))
* allow context maintainers to add their logo ([f02300d](https://github.com/gravitee-io-labs/gck/commit/f02300d420905b9f64587d5d6a626fb69558695f))
* allow end user to add components ([d819ddf](https://github.com/gravitee-io-labs/gck/commit/d819ddf2adfd3f5ecdffd620ae653388df70d72f))
* allow multiple contexts composition ([cf54ad6](https://github.com/gravitee-io-labs/gck/commit/cf54ad6730133770db1691149689001ac2951c04))
* allow to create k8s secrets from local files and env ([bfa7b02](https://github.com/gravitee-io-labs/gck/commit/bfa7b02e939430cec97da2c5967c121e73af4180))
* allow to define k8s manifests inline ([aba8480](https://github.com/gravitee-io-labs/gck/commit/aba84808675b94204cea6a1dff621a2b9ed4cfae))
* boostrap helm installer implementation ([68ba282](https://github.com/gravitee-io-labs/gck/commit/68ba282e81edfdd635ff1b426556e6edce6dd95c))
* bring context composition ([0fec6c7](https://github.com/gravitee-io-labs/gck/commit/0fec6c781eb5cb81ea3deeaa7bb724c22e878ec6))
* bring local docker build to the developer loop ([1faab7f](https://github.com/gravitee-io-labs/gck/commit/1faab7f8ddc9b73a7c655dd3a199b9a9073a2f51))
* define deps to user define components ([32dec8e](https://github.com/gravitee-io-labs/gck/commit/32dec8e2151d044a1fc60861767c75b4c4c8cd7d))
* enable image pre-loading for patch command ([57fbdc8](https://github.com/gravitee-io-labs/gck/commit/57fbdc8f7223432c3dcab3aaee1767eb7326ccb4))
* enhance and polish registry ([adb16a0](https://github.com/gravitee-io-labs/gck/commit/adb16a0052b79be9509f81a55c83909f58fa42ba))
* expose standalone contexts via NodePort for host access ([4fb14ac](https://github.com/gravitee-io-labs/gck/commit/4fb14ac60b7630d46715e1cb473aa302f301a78b))
* introduce abstract contexts for maintainers ([066ec3c](https://github.com/gravitee-io-labs/gck/commit/066ec3c2c107258fc69e5f985f7f30012de60401))
* introduce context flags for maintainers ([2c9b1de](https://github.com/gravitee-io-labs/gck/commit/2c9b1de32a5a1bc858c71733e5bd2229c5d388f4))
* introduce preload mode and skip option ([2b634cc](https://github.com/gravitee-io-labs/gck/commit/2b634cc6e91eb1d00be0f83b99b394892bcd2c0a))
* leverage docker layer caching with mirrors ([25e9b60](https://github.com/gravitee-io-labs/gck/commit/25e9b60788587634e11454973abeed71fd4a5501))
* leverage docker layer caching with preloading ([1dfbe11](https://github.com/gravitee-io-labs/gck/commit/1dfbe11ab9b79c51df774ec6ab5a086d1efc72aa))
* make apim context flag available for all contexts ([3adfbbf](https://github.com/gravitee-io-labs/gck/commit/3adfbbf8e6d7897dbdddae1ddfc2fa638253aabf))
* make sew available from well knowns pkg managers ([e982c71](https://github.com/gravitee-io-labs/gck/commit/e982c710b8aa3b1b4f3c0642ac842691cc8182f8))
* merge extra port mapping when composing contexts ([1e8896a](https://github.com/gravitee-io-labs/gck/commit/1e8896a41212e5b2062c1840313a5ad4f8dd8379))
* output diff when running dry run for patch ([7aa1e0a](https://github.com/gravitee-io-labs/gck/commit/7aa1e0af580146d22ca92c6b8b77a993006d6e17))
* persist preload registry data across cluster lifecycles ([9f926a7](https://github.com/gravitee-io-labs/gck/commit/9f926a7dbe12bb5d269901301e3acb0ec5dc8957))
* rebrand as Gravitee Cluster Kit ([df3dca0](https://github.com/gravitee-io-labs/gck/commit/df3dca051dd537bb07947758ab4dabaf2b5f30e9))
* restrict tag set and validate registry tags ([a5aa46f](https://github.com/gravitee-io-labs/gck/commit/a5aa46fd6aa1629fc3ca85fe45598373556eaf62))
* support anchor links in doc site ([002c0f6](https://github.com/gravitee-io-labs/gck/commit/002c0f65ab63cb055f5c8a8381af9d6e5d7bafdf))
* support variable overrides in compound contexts ([49f8831](https://github.com/gravitee-io-labs/gck/commit/49f8831af842244c314e1d9c5d6cd84d8de84625))
* support wild card domain for DNS ([a96529a](https://github.com/gravitee-io-labs/gck/commit/a96529a332924a4bbdc1238575eadb63ccfb3317))


### Bug Fixes

* add elastic image to apim aio preloading ([d4e3416](https://github.com/gravitee-io-labs/gck/commit/d4e3416bc235b9f98771043b3d15d2a9ebc767d3))
* expand env vars in fromFile paths before absolute path check ([ce71449](https://github.com/gravitee-io-labs/gck/commit/ce714499ab5a4d3f03bf49615d0b24c5f4fab270))
* fail fast on cluster name collision ([59355a8](https://github.com/gravitee-io-labs/gck/commit/59355a87c729726102fca646980a83bb30bc1c59))
* fix image tag variables in gravitee contexts ([ed1a490](https://github.com/gravitee-io-labs/gck/commit/ed1a490a1781a560e76279617ebb9568311ca50d))
* handle context vars in HTTP resolver ([b82f032](https://github.com/gravitee-io-labs/gck/commit/b82f032471b43e2536a870a3ea4c90c97517d854))
* handle ns create in manifest installer ([1b591ac](https://github.com/gravitee-io-labs/gck/commit/1b591ac04229dcc06da6b4f918847cebc8f9ec31))
* improve CPK lifecycle and DNS introspection ([fc25c6f](https://github.com/gravitee-io-labs/gck/commit/fc25c6f81fa2e436e73e1a61ceb633282e2e9628))
* install helm repos for user defined components ([ba10606](https://github.com/gravitee-io-labs/gck/commit/ba106065da21255ced6b66e69e208577c4063051))
* make all commands context aware ([66eaeaf](https://github.com/gravitee-io-labs/gck/commit/66eaeaf7417b69e3505d859a10cee83ab29b1311))
* make lb routing and dns resolution consistent across runs ([1f3fbc9](https://github.com/gravitee-io-labs/gck/commit/1f3fbc9440d95e3df2bde736f47fcb060b487a85))
* merge named lists by name in deepMergeValues ([33dc3c9](https://github.com/gravitee-io-labs/gck/commit/33dc3c9a1acb1633864af63d48a21f9acd095de1))
* override gateway servers for dbless ([3d3144b](https://github.com/gravitee-io-labs/gck/commit/3d3144b515481d7f21b5c005602b8a725fd37c9d))
* override standalone services to ClusterIP in parent contexts ([057a3a3](https://github.com/gravitee-io-labs/gck/commit/057a3a3f29ad21a3b961619c014e969ae8a15f21))
* re-format go releaser config for packagge publishing ([3bf6780](https://github.com/gravitee-io-labs/gck/commit/3bf6780146c6209412dddbb0d3042744902ef548))
* remove images from aio apim values ([a36c591](https://github.com/gravitee-io-labs/gck/commit/a36c59164dc34890a1e3e769a27aeb201e649b52))
* resolve manifests from http ([0658caf](https://github.com/gravitee-io-labs/gck/commit/0658caff87a212b569d64289887c1158ac280906))
* save cluster state early so delete works after failed installs ([fd919ae](https://github.com/gravitee-io-labs/gck/commit/fd919aec4d0f423680999c613b17e20abec2299b))
* set info.Main.version during release builds ([a72ccf8](https://github.com/gravitee-io-labs/gck/commit/a72ccf84ad537f2d010b121fec198848a023f5a4))
* sew describe panicking on cluster without from ([05770b0](https://github.com/gravitee-io-labs/gck/commit/05770b08a5eaef0e2c1d49be0da8dcac179b570e))
* skip sudo prompt when no CPK process is running ([536f780](https://github.com/gravitee-io-labs/gck/commit/536f780bde3c8f2371aefafff60abd96b6788740))
* slice reallocated when merging components ([047edab](https://github.com/gravitee-io-labs/gck/commit/047edab2bb3f8d43150b78e38c92a560fa2565f1))
* strip root sew.yaml to prevent feature leaking ([11876d3](https://github.com/gravitee-io-labs/gck/commit/11876d3704090670ff09aae8178842a56e3f432a))
* support extended var format in template engine ([c240051](https://github.com/gravitee-io-labs/gck/commit/c2400513c08ef0c3e33baaa52adcb4f45880685b))


### Performance

* add mirrors for gravitee.io/apim/aio ([d781229](https://github.com/gravitee-io-labs/gck/commit/d7812293de18a29cb4758e7201fcfdd5cd0a66fb))
* remove taint from kind control plane ([347fab4](https://github.com/gravitee-io-labs/gck/commit/347fab4a6761dde2485e64dcf987368bd577b0c2))
* wait for node readiness before deploying ([d09491c](https://github.com/gravitee-io-labs/gck/commit/d09491c64074331f71ec6ae2614f901f1a98270f))

## Changelog
