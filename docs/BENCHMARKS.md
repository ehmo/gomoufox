# Go/Python Benchmark

- Generated: 2026-12-23T00:01:34.299728+00:00
- Mode: extended
- Targets: 100
- Loops: 2
- Timeout: 60s
- Wait until: commit
- Settle: 3s
- Load-state timeout: 0s
- Content max bytes: 250,000
- Sample interval: 0.5s
- Run order: alternate
- Go runner: prebuilt_binary
- Go sidecar runtime: node-direct
- Go custom venv: no
- Reuse browser: yes
- Generated persona OS: linux
- Shared persona SHA-256: 04564329168d234bff630550f01bba64406dab2a1a8dc7c7297fbde84b237cb0
- Go report style: compact

This benchmark runs gomoufox and Python Camoufox against the same target set.
It records outcome parity, wall time, browser work duration, peak RSS, peak CPU, and agent-output token footprint.
For parity, both runtimes use `--unsafe-direct-network` and the same generated Linux persona bundle. Local URL guardrails are tested elsewhere.
gomoufox is timed as a built CLI binary. Build time is excluded.
Resource samples cover each complete harness process tree, including the runner, every driver and the browser.
Both runtimes use a fixed sampling period that includes snapshot collection time. A slow sample can delay the next one.

## Modes

- `smoke`: 2 fast targets for quick local checks.
- `full`: 8 detector and real-site targets used for the checked baseline.
- `extended`: 100 read-only public websites for broader resource, speed, parity, and token-footprint evidence.

Selected target tags: `auth-entry`, `bot-detection`, `cdn-security`, `cloud-platform`, `cloudflare`, `developer-platform`, `docs`, `ecommerce`, `media-heavy`, `spa`, `static`.

Refresh the checked baseline after significant browser, sidecar, MCP, CLI, or resource-related changes:

```bash
scripts/benchmark-realpass.py --mode full --go-sidecar-runtime node-direct --go-report-style compact --update-doc docs/BENCHMARKS.md
```

Run the extended matrix before release candidates or major runtime changes:

```bash
scripts/benchmark-realpass.py --mode extended --go-sidecar-runtime node-direct --loops 2 --run-order alternate --go-report-style compact --out dist/benchmarks/extended
```

Run the local fingerprint audit when changing Camoufox pins, launch options,
Firefox prefs, node-direct, WebGL, locale, timezone, screen, fonts, or canvas
handling:

```bash
scripts/fingerprint-audit.py
```

The audit serves one local page and records Python Camoufox, gomoufox with the
Python sidecar, and gomoufox with node-direct using one shared persona. Every
runtime must complete its probe and retain all expected fields. Gating compares the two
gomoufox runtimes and fails on any unallowed drift in JS-visible fields such as
UA, platform, languages, screen, timezone, WebGL, WebRTC, fonts, and canvas.
The Python Camoufox row provides an upstream reference.

## Pass/Fail Rules

- Go-only blocked, failed, or missing targets block release.
- Across alternating loops, a target counts as Go-only only when its Go-only outcome persists in every paired observation. Paired mismatches remain recorded.
- Go-only JS-visible fingerprint drift between gomoufox Python sidecar and gomoufox node-direct blocks release unless the changed field is explicitly allowlisted with evidence.
- Go/Python outcome mismatches that persist through the paired confirmation block release.
- Shared Go+Python blocked or failed targets are reported as site or upstream Camoufox behavior, not a gomoufox-only failure.
- Known recurring shared blocks should stay in the explicit release-gate allowlist.
- In release mode, a new shared block, failure, or performance outlier gets one focused retry.
- If the focused retry differs by outcome, the gate runs one confirmation with Python first. A persistent mismatch blocks release.
- Retry and confirmation samples must stay under absolute RSS and CPU caps.
- The gate merges focused retry measurements back into the full report and reruns the strict required-target, resource-ratio, timing-ratio, and report-token checks against that merged evidence.
- Release gate defaults block peak RSS above 6,000 MiB, peak CPU above 900%, Go RSS above Python * 1.50, and Go CPU above Python * 1.50.
- Full and release gates block Go wall time above Python * 1.05, Go target duration above Python * 1.05, and Go report tokens above Python * 0.50.
- Smoke mode is a functional parity check; its wall time is startup dominated.
- Use `--loops 2 --run-order alternate` when investigating timing changes so neither runtime always runs second.

## Summary

| Runtime | Passed | Blocked | Failed | Wall ms | Target ms | Peak RSS MiB | Peak CPU % |
|---|---:|---:|---:|---:|---:|---:|---:|
| gomoufox | 95 | 5 | 0 | 805,874 | 796,506 | 5,073.5 | 889.2 |
| Python Camoufox | 95 | 5 | 0 | 818,533 | 796,648 | 5,151.9 | 982.9 |

| Ratio | Go / Python |
|---|---:|
| Wall time | 0.985 |
| Target duration | 1.000 |
| Peak RSS | 0.985 |
| Peak CPU | 0.905 |
| Report tokens | 0.148 |

## Go/Python Benchmark Readiness

- Status: blocked
- Candidate: no
- Note: Go/Python benchmark candidate means node-direct passed the extended comparison gate. Consumer no-Python readiness is recorded separately by scripts/no-python-consumer-canary.sh.

| Criterion | Passed | Detail |
|---|---:|---|
| complete_harness_resource_scope | yes | resource_scope=harness_process_tree |
| fixed_period_resource_sampling | yes | resource_sampling=fixed_period |
| go_sidecar_runtime_is_node_direct | yes | go_sidecar_runtime=node-direct |
| shared_linux_persona_bundle | yes | persona_os=linux persona_bundle_sha256=04564329168d234bff630550f01bba64406dab2a1a8dc7c7297fbde84b237cb0 |
| extended_target_matrix | yes | mode=extended targets=100 |
| no_go_only_outcome_regressions | yes | go_only_regression_count=0 outcome_mismatch_count=0 |
| no_runtime_failures | yes | go_failed=0 python_failed=0 |
| wall_time_not_slower_than_python | yes | wall_time=0.9845345270135718 max=1.05 |
| target_duration_not_slower_than_python | yes | target_duration=0.9998217531456804 max=1.05 |
| peak_rss_beats_python | no | peak_rss=0.9847842437917773 max=0.95 |
| peak_cpu_beats_python | yes | peak_cpu=0.9046698545121579 max=0.95 |
| report_tokens_beats_python | yes | report_tokens=0.1480260549419428 max=0.5 |

## Agent Output Footprint

Token estimates use `ceil(bytes / 4)`. They compare generated benchmark artifacts, not model billing.

| Runtime | JSON bytes | Markdown bytes | Estimated tokens |
|---|---:|---:|---:|
| gomoufox | 43,279 | 8,984 | 13,067 |
| Python Camoufox | 344,106 | 8,993 | 88,275 |

## Outcome Classes

- Shared blocked: `ap-news`, `g2`, `nowsecure-cloudflare`, `perplexity`, `stackoverflow`
- Shared failed: none
- Go-only regressions: none
- Python-only differences: none

## Interpretation

- Outcome mismatches: 0
- The browser dominates wall time. Treat serial Go/Python speed as a parity check, not proof that Go will always outrun Python.
- gomoufox should still win the agent-output footprint. A report-token ratio above 0.50 is a regression.
- gomoufox benefits outside this run include typed Go integration, CLI and MCP surfaces, local URL guardrails, and repeatable checks against Python Camoufox.

## Per Loop

| Loop | Runtime | Passed | Blocked | Failed | Wall ms | Target ms | Peak RSS MiB | Peak CPU % | Mismatches |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|
| 1 | gomoufox | 95 | 5 | 0 | 812,669 | 803,059 | 5,068.7 | 888.9 | 0 |
| 1 | Python Camoufox | 95 | 5 | 0 | 834,164 | 798,334 | 5,018.6 | 982.9 | 0 |
| 2 | gomoufox | 95 | 5 | 0 | 799,080 | 789,953 | 5,073.5 | 889.2 | 0 |
| 2 | Python Camoufox | 95 | 5 | 0 | 802,903 | 794,963 | 5,151.9 | 888.4 | 0 |

## Target Outcomes

| Target | Kind | Tags | Go | Python | Go ms | Python ms |
|---|---|---|---:|---:|---:|---:|
| adidas | marketplace | ecommerce, auth-entry, media-heavy, spa | passed | passed | 8,191 | 8,705 |
| airbnb | travel-platform | ecommerce, auth-entry, media-heavy, spa | passed | passed | 9,728 | 10,097 |
| akamai | cdn-security-vendor | cdn-security, media-heavy | passed | passed | 7,941 | 7,931 |
| angular | framework-docs | docs, spa | passed | passed | 7,353 | 7,402 |
| ansible | platform-docs | docs, media-heavy | passed | passed | 7,775 | 7,801 |
| anthropic | ai-platform | auth-entry, media-heavy | passed | passed | 7,359 | 7,423 |
| ap-news | news-site | media-heavy | blocked | blocked | 9,375 | 13,797 |
| apple | tech-platform | media-heavy, spa | passed | passed | 7,649 | 8,170 |
| astro | framework-docs | docs, static | passed | passed | 7,529 | 7,452 |
| aws | cloud-platform | auth-entry, cloud-platform, media-heavy | passed | passed | 7,626 | 7,595 |
| azure | cloud-platform | auth-entry, cloud-platform, docs, spa | passed | passed | 7,564 | 7,614 |
| bbc | news-site | media-heavy | passed | passed | 7,417 | 7,424 |
| bestbuy | marketplace | ecommerce, auth-entry, media-heavy | passed | passed | 8,239 | 8,229 |
| booking | travel-platform | ecommerce, auth-entry, media-heavy | passed | passed | 7,760 | 7,691 |
| chrome-dev | browser-docs | docs | passed | passed | 7,783 | 7,715 |
| cloudflare-docs | cdn-security-docs | cloudflare, cdn-security, docs | passed | passed | 7,601 | 7,881 |
| cloudflare-home | cloudflare-edge | cloudflare, cdn-security, spa | passed | passed | 7,837 | 7,879 |
| cloudflare-radar | cdn-security-docs | cloudflare, cdn-security, docs, spa | passed | passed | 7,741 | 7,669 |
| cnn | news-site | media-heavy, spa | passed | passed | 7,369 | 7,428 |
| cohere | ai-platform | auth-entry, media-heavy, spa | passed | passed | 7,899 | 7,657 |
| costco | marketplace | ecommerce, auth-entry, media-heavy | passed | passed | 7,700 | 7,416 |
| crates | package-registry | docs | passed | passed | 7,513 | 7,505 |
| creepjs | fingerprint-test | bot-detection, static | passed | passed | 7,402 | 7,444 |
| datadome | bot-defense-vendor | bot-detection, cdn-security | passed | passed | 7,392 | 7,526 |
| digitalocean | cloud-platform | auth-entry, cloud-platform, docs | passed | passed | 7,444 | 8,079 |
| django | framework-docs | docs, static | passed | passed | 7,532 | 7,598 |
| docker-docs | platform-docs | docs, spa | passed | passed | 7,431 | 7,447 |
| docker-hub | package-registry | auth-entry, spa | passed | passed | 7,627 | 7,613 |
| ebay | marketplace | ecommerce, auth-entry, media-heavy | passed | passed | 8,211 | 8,156 |
| elastic | platform-docs | auth-entry, docs, spa | passed | passed | 7,436 | 7,674 |
| etsy | marketplace | ecommerce, auth-entry, media-heavy | passed | passed | 9,279 | 9,008 |
| example | reference-site | static | passed | passed | 7,364 | 7,366 |
| fastly | cdn-security-vendor | cdn-security, media-heavy | passed | passed | 7,377 | 7,312 |
| firebase | cloud-platform | cloud-platform, docs, spa | passed | passed | 8,182 | 8,186 |
| flask | framework-docs | docs, static | passed | passed | 7,598 | 8,092 |
| g2 | real-site-anti-bot | bot-detection, auth-entry, spa | blocked | blocked | 7,634 | 7,636 |
| github | developer-platform | auth-entry, developer-platform, spa | passed | passed | 7,525 | 7,562 |
| gitlab | developer-platform | auth-entry, developer-platform, spa | passed | passed | 7,628 | 7,598 |
| go-dev | language-docs | docs, static | passed | passed | 7,566 | 7,503 |
| google-cloud | cloud-platform | auth-entry, cloud-platform, docs, spa | passed | passed | 7,598 | 7,593 |
| grafana | platform-docs | auth-entry, docs, spa | passed | passed | 8,007 | 7,975 |
| guardian | news-site | media-heavy | passed | passed | 7,378 | 7,451 |
| hacker-news | community-site | auth-entry, static | passed | passed | 7,509 | 7,596 |
| huggingface | ai-platform | auth-entry, media-heavy, spa | passed | passed | 7,360 | 7,311 |
| ikea | marketplace | ecommerce, auth-entry, media-heavy | passed | passed | 9,603 | 9,151 |
| imperva | bot-defense-vendor | bot-detection, cdn-security | passed | passed | 7,506 | 7,641 |
| incolumitas | bot-fingerprint-test | bot-detection | passed | passed | 7,905 | 7,993 |
| kubernetes | platform-docs | docs, spa | passed | passed | 7,396 | 7,396 |
| linode | cloud-platform | auth-entry, cloud-platform, docs | passed | passed | 8,118 | 7,761 |
| mdn | browser-docs | docs, media-heavy | passed | passed | 7,430 | 7,386 |
| microsoft | tech-platform | auth-entry, media-heavy | passed | passed | 7,474 | 7,520 |
| mistral-ai | ai-platform | auth-entry, media-heavy, spa | passed | passed | 7,432 | 7,451 |
| mozilla | browser-platform | docs, media-heavy | passed | passed | 7,407 | 7,430 |
| mysql | database-docs | docs, media-heavy | passed | passed | 7,616 | 7,502 |
| netlify | cloud-platform | auth-entry, cloud-platform, docs, spa | passed | passed | 7,501 | 7,621 |
| nextjs | framework-docs | docs, spa | passed | passed | 7,491 | 7,470 |
| nginx | platform-docs | docs, static | passed | passed | 8,036 | 7,993 |
| nike | marketplace | ecommerce, auth-entry, media-heavy, spa | passed | passed | 8,516 | 7,711 |
| nodejs | language-docs | docs | passed | passed | 7,571 | 7,513 |
| nowsecure-cloudflare | cloudflare-challenge-test | cloudflare, bot-detection | blocked | blocked | 10,294 | 10,300 |
| npmjs | package-registry | auth-entry, spa | passed | passed | 7,584 | 7,523 |
| npr | news-site | media-heavy | passed | passed | 15,735 | 12,513 |
| openai | ai-platform | auth-entry, media-heavy, spa | passed | passed | 8,161 | 7,690 |
| oracle-cloud | cloud-platform | auth-entry, cloud-platform, media-heavy | passed | passed | 7,704 | 7,569 |
| paypal | payments-platform | ecommerce, auth-entry | passed | passed | 7,646 | 8,188 |
| perplexity | ai-platform | auth-entry, media-heavy, spa | blocked | blocked | 7,345 | 7,412 |
| pixelscan | bot-fingerprint-test | bot-detection | passed | passed | 8,138 | 8,125 |
| pkg-go-dev | language-docs | docs, static | passed | passed | 7,392 | 7,493 |
| playwright | browser-automation-docs | docs, static | passed | passed | 7,441 | 7,517 |
| postgres | database-docs | docs, static | passed | passed | 7,558 | 7,592 |
| prometheus | platform-docs | docs, static | passed | passed | 7,450 | 7,360 |
| pypi | package-registry | docs, static | passed | passed | 7,576 | 7,351 |
| python-org | language-docs | docs | passed | passed | 7,529 | 7,516 |
| rails | framework-docs | docs, static | passed | passed | 7,370 | 7,617 |
| react | framework-docs | docs, spa | passed | passed | 7,472 | 7,521 |
| redis | database-docs | docs, spa | passed | passed | 7,595 | 7,536 |
| reuters | news-site | media-heavy | passed | passed | 7,507 | 7,519 |
| rubygems | package-registry | docs | passed | passed | 7,654 | 7,439 |
| rust-lang | language-docs | docs, static | passed | passed | 7,399 | 7,513 |
| sannysoft | bot-fingerprint-test | bot-detection | passed | passed | 7,757 | 7,715 |
| selenium | browser-automation-docs | docs | passed | passed | 7,375 | 7,513 |
| shopify | commerce-platform | ecommerce, auth-entry, spa | passed | passed | 7,444 | 7,394 |
| spring | framework-docs | docs, spa | passed | passed | 7,459 | 7,448 |
| sqlite | database-docs | docs, static | passed | passed | 7,656 | 7,646 |
| stackoverflow | developer-platform | auth-entry, developer-platform | blocked | blocked | 8,628 | 8,538 |
| stripe | payments-platform | ecommerce, auth-entry, media-heavy | passed | passed | 7,589 | 7,538 |
| supabase | developer-platform | auth-entry, developer-platform, docs, spa | passed | passed | 7,445 | 7,482 |
| svelte | framework-docs | docs, spa | passed | passed | 7,464 | 7,514 |
| tailwind | framework-docs | docs, spa | passed | passed | 7,514 | 7,485 |
| target | marketplace | ecommerce, auth-entry, media-heavy | passed | passed | 8,001 | 8,172 |
| terraform | platform-docs | docs | passed | passed | 7,673 | 7,901 |
| uniqlo | marketplace | ecommerce, auth-entry, media-heavy, spa | passed | passed | 8,678 | 8,075 |
| vercel | cloud-platform | auth-entry, cloud-platform, docs, spa | passed | passed | 7,735 | 7,674 |
| vite | framework-docs | docs, spa | passed | passed | 7,471 | 7,406 |
| vue | framework-docs | docs, spa | passed | passed | 7,394 | 7,360 |
| walmart | marketplace | ecommerce, auth-entry, media-heavy | passed | passed | 7,402 | 7,528 |
| web-dev | browser-docs | docs, static | passed | passed | 7,751 | 8,192 |
| wikipedia | reference-site | static, media-heavy | passed | passed | 7,652 | 7,396 |
| yahoo-news | news-site | media-heavy, spa | passed | passed | 8,109 | 8,184 |
| ycombinator | startup-platform | auth-entry, static | passed | passed | 14,775 | 17,762 |
