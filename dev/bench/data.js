window.BENCHMARK_DATA = {
  "lastUpdate": 1798745624495,
  "repoUrl": "https://github.com/joewalnes/websocketd",
  "entries": {
    "websocketd Performance": [
      {
        "commit": {
          "author": {
            "email": "noreply@anthropic.com",
            "name": "Claude",
            "username": "claude"
          },
          "committer": {
            "email": "joe@walnes.com",
            "name": "Joe Walnes",
            "username": "joewalnes"
          },
          "distinct": true,
          "id": "8827e615aa21422c2ba34afc0316a9583069520d",
          "message": "Add leak regression test for the WebSocket endpoint\n\nThe done-channel fix landed in both endpoints but only ProcessEndpoint\nhad a regression test; the readFrames select path was covered only\nindirectly. Mirror the test with a real in-process WebSocket pair:\npark the reader by never draining Output(), Terminate, and require\nthe goroutine count to return to baseline. Verified it fails with the\nreadFrames fix reverted.\n\nCo-Authored-By: Claude Fable 5 <noreply@anthropic.com>\nClaude-Session: https://claude.ai/code/session_01M882UWfvyaq5KGvaV37idr",
          "timestamp": "2026-07-09T16:30:41-07:00",
          "tree_id": "57fe5ab8ff09f263391701bc439b6b01174c8b10",
          "url": "https://github.com/joewalnes/websocketd/commit/8827e615aa21422c2ba34afc0316a9583069520d"
        },
        "date": 1783639936002,
        "tool": "customSmallerIsBetter",
        "benches": [
          {
            "name": "backpressure_msgs_echoed",
            "value": 149,
            "unit": "msgs (info only)"
          },
          {
            "name": "backpressure_delivery_ratio",
            "value": 0.0149,
            "unit": "ratio (info only)"
          },
          {
            "name": "backpressure_peak_rss_kb",
            "value": 12984,
            "unit": "KB"
          },
          {
            "name": "binary_10k_MB_sec",
            "value": 0.98,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_10k_peak_rss_kb",
            "value": 13500,
            "unit": "KB"
          },
          {
            "name": "binary_1k_MB_sec",
            "value": 0.1,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_1k_peak_rss_kb",
            "value": 13468,
            "unit": "KB"
          },
          {
            "name": "binary_64k_MB_sec",
            "value": 6.25,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_64k_peak_rss_kb",
            "value": 15640,
            "unit": "KB"
          },
          {
            "name": "connection_churn_avg_ms",
            "value": 1.52,
            "unit": "ms"
          },
          {
            "name": "connection_churn_conns_sec",
            "value": 657.9,
            "unit": "conn/sec (info only)"
          },
          {
            "name": "connection_churn_peak_rss_kb",
            "value": 8788,
            "unit": "KB"
          },
          {
            "name": "connection_storm_100_p95",
            "value": 63.25,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_avg",
            "value": 54.64,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_peak_rss_kb",
            "value": 8552,
            "unit": "KB"
          },
          {
            "name": "connection_storm_10_p95",
            "value": 10,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_avg",
            "value": 8.4,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_peak_rss_kb",
            "value": 10952,
            "unit": "KB"
          },
          {
            "name": "connection_storm_500_p95",
            "value": 305,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_avg",
            "value": 196.37,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_peak_rss_kb",
            "value": 8552,
            "unit": "KB"
          },
          {
            "name": "echo_latency_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_avg",
            "value": 0.15,
            "unit": "ms"
          },
          {
            "name": "echo_latency_peak_rss_kb",
            "value": 8784,
            "unit": "KB"
          },
          {
            "name": "echo_throughput_us_per_msg",
            "value": 30.983,
            "unit": "µs/msg"
          },
          {
            "name": "echo_throughput_msgs_sec",
            "value": 32276,
            "unit": "msgs/sec (info only)"
          },
          {
            "name": "echo_throughput_peak_rss_kb",
            "value": 15544,
            "unit": "KB"
          },
          {
            "name": "sustained_load_rtt_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_total_msgs",
            "value": 174950,
            "unit": "msgs (info only)"
          },
          {
            "name": "sustained_load_peak_rss_kb",
            "value": 16240,
            "unit": "KB"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "joe@walnes.com",
            "name": "Joe Walnes",
            "username": "joewalnes"
          },
          "committer": {
            "email": "noreply@github.com",
            "name": "GitHub",
            "username": "web-flow"
          },
          "distinct": true,
          "id": "5ec965a9648813aad10d537ec712156c46c29409",
          "message": "Add PowerShell examples (count, greeter, dump-env)\n\nMirrors the existing windows-vbscript/windows-jscript example\ndirectories, but PowerShell Core also runs on Linux/macOS via the\n#!/usr/bin/env pwsh shebang, so this isn't Windows-only like its\nsiblings. count.ps1's 10-iteration/500ms timing matches\nbash/count.sh; dump-env.ps1 reads the same CGI variable list as the\nother dump-env examples; greeter.ps1 only interpolates input into a\nWrite-Host format string (no eval), so there's no injection surface.\n\nMentions PowerShell in the README language list and adds a QA plan\nentry (WIN-007) alongside the existing VBScript/JScript ones.\n\nOriginally proposed in #423 by @kshahar (tested on Windows 10 /\nPowerShell 5.1 and Ubuntu 18.04 / PowerShell 7.2); rebased onto\ncurrent master and given a CHANGES entry.\n\n\n\nClaude-Session: https://claude.ai/code/session_01M882UWfvyaq5KGvaV37idr\n\nCo-authored-by: Claude <noreply@anthropic.com>\nCo-authored-by: Kobi Shahar <kshahar@users.noreply.github.com>",
          "timestamp": "2026-07-09T16:45:41-07:00",
          "tree_id": "fd892fa83df255c2a04ae25965ca7555144a12c7",
          "url": "https://github.com/joewalnes/websocketd/commit/5ec965a9648813aad10d537ec712156c46c29409"
        },
        "date": 1783640828854,
        "tool": "customSmallerIsBetter",
        "benches": [
          {
            "name": "backpressure_msgs_echoed",
            "value": 149,
            "unit": "msgs (info only)"
          },
          {
            "name": "backpressure_delivery_ratio",
            "value": 0.0149,
            "unit": "ratio (info only)"
          },
          {
            "name": "backpressure_peak_rss_kb",
            "value": 12980,
            "unit": "KB"
          },
          {
            "name": "binary_10k_MB_sec",
            "value": 0.98,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_10k_peak_rss_kb",
            "value": 13528,
            "unit": "KB"
          },
          {
            "name": "binary_1k_MB_sec",
            "value": 0.1,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_1k_peak_rss_kb",
            "value": 13464,
            "unit": "KB"
          },
          {
            "name": "binary_64k_MB_sec",
            "value": 6.25,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_64k_peak_rss_kb",
            "value": 13528,
            "unit": "KB"
          },
          {
            "name": "connection_churn_avg_ms",
            "value": 1.58,
            "unit": "ms"
          },
          {
            "name": "connection_churn_conns_sec",
            "value": 632.9,
            "unit": "conn/sec (info only)"
          },
          {
            "name": "connection_churn_peak_rss_kb",
            "value": 10856,
            "unit": "KB"
          },
          {
            "name": "connection_storm_100_p95",
            "value": 62.05,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_avg",
            "value": 41.22,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_peak_rss_kb",
            "value": 8548,
            "unit": "KB"
          },
          {
            "name": "connection_storm_10_p95",
            "value": 8,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_avg",
            "value": 6.7,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_peak_rss_kb",
            "value": 10920,
            "unit": "KB"
          },
          {
            "name": "connection_storm_500_p95",
            "value": 301.05,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_avg",
            "value": 178.456,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_peak_rss_kb",
            "value": 8548,
            "unit": "KB"
          },
          {
            "name": "echo_latency_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_avg",
            "value": 0.13,
            "unit": "ms"
          },
          {
            "name": "echo_latency_peak_rss_kb",
            "value": 8772,
            "unit": "KB"
          },
          {
            "name": "echo_throughput_us_per_msg",
            "value": 26.11,
            "unit": "µs/msg"
          },
          {
            "name": "echo_throughput_msgs_sec",
            "value": 38299,
            "unit": "msgs/sec (info only)"
          },
          {
            "name": "echo_throughput_peak_rss_kb",
            "value": 15684,
            "unit": "KB"
          },
          {
            "name": "sustained_load_rtt_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_total_msgs",
            "value": 174950,
            "unit": "msgs (info only)"
          },
          {
            "name": "sustained_load_peak_rss_kb",
            "value": 16096,
            "unit": "KB"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "joe@walnes.com",
            "name": "Joe Walnes",
            "username": "joewalnes"
          },
          "committer": {
            "email": "noreply@github.com",
            "name": "GitHub",
            "username": "web-flow"
          },
          "distinct": true,
          "id": "e40012e5ed06bd49c167ee7534540d9f61bc85e1",
          "message": "Add --unixsocket to listen on a Unix domain socket\n\n* Add --unixsocket to listen on a Unix domain socket\n\nRebase and rework of #435 (by @matvore), renamed from --uds to\n--unixsocket to match this codebase's flag naming (no hyphens:\n--staticdir, --cgidir, --reverselookup, etc).\n\nServes alongside --address/--port by default; given alone (no --port,\n--address, or --redirport), no TCP listener is started at all - for\nexposing websocketd only to processes on the same host, e.g. behind\nan SSH-forwarded or reverse-proxied socket.\n\nChanges from the original PR:\n- TCP and Unix listeners now share one serve() helper (also handling\n  plain HTTP, TLS, and mutual TLS) instead of duplicating the\n  Ssl/SslCaFile branch inline; avoids a merge conflict with the\n  mutual-TLS support added after this PR was opened\n- GetRemoteInfo returns a stable unix-socket placeholder instead of\n  erroring on a Unix peer address (which has no host:port to parse),\n  fixed in the shared function itself rather than special-cased at\n  the handler.go call site, so every caller benefits\n- A stale socket file left behind by an unclean shutdown (a killed\n  process never gets to unlink it) is now removed automatically\n  before binding, rather than failing with address already in use\n- Added unit tests (wantsUnixSocketOnly, GetRemoteInfo) and two\n  integration tests (echo round-trip over a real socket, stale-socket\n  recovery), plus a QA plan entry and docs (--help, README, man page)\n\nVerified manually end-to-end: real WebSocket handshake + echo over a\nUnix socket, unixsocket-only mode confirmed to skip the TCP listener,\nand stale-socket cleanup after a simulated SIGKILL crash.\n\nCo-Authored-By: matvore <matvore@users.noreply.github.com>\nCo-Authored-By: Claude Fable 5 <noreply@anthropic.com>\nClaude-Session: https://claude.ai/code/session_01M882UWfvyaq5KGvaV37idr\n\n* Fix UDS integration tests on macOS: sun_path 104-byte limit\n\nt.TempDir() on macOS CI nests under a long $TMPDIR plus the test\nname and a /001/ subdir, routinely exceeding sockaddr_un.sun_path's\n104-byte limit (108 on Linux) and failing bind with EINVAL. Use a\nshort path under /tmp directly instead.\n\nCo-Authored-By: Claude Fable 5 <noreply@anthropic.com>\nClaude-Session: https://claude.ai/code/session_01M882UWfvyaq5KGvaV37idr\n\n---------\n\nCo-authored-by: Claude <noreply@anthropic.com>\nCo-authored-by: matvore <matvore@users.noreply.github.com>",
          "timestamp": "2026-07-09T17:09:25-07:00",
          "tree_id": "11d0d9bcc644f022261aa4ecf82da8cb5d35bb93",
          "url": "https://github.com/joewalnes/websocketd/commit/e40012e5ed06bd49c167ee7534540d9f61bc85e1"
        },
        "date": 1783642247798,
        "tool": "customSmallerIsBetter",
        "benches": [
          {
            "name": "backpressure_msgs_echoed",
            "value": 149,
            "unit": "msgs (info only)"
          },
          {
            "name": "backpressure_delivery_ratio",
            "value": 0.0149,
            "unit": "ratio (info only)"
          },
          {
            "name": "backpressure_peak_rss_kb",
            "value": 12976,
            "unit": "KB"
          },
          {
            "name": "binary_10k_MB_sec",
            "value": 0.98,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_10k_peak_rss_kb",
            "value": 13508,
            "unit": "KB"
          },
          {
            "name": "binary_1k_MB_sec",
            "value": 0.1,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_1k_peak_rss_kb",
            "value": 13464,
            "unit": "KB"
          },
          {
            "name": "binary_64k_MB_sec",
            "value": 6.25,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_64k_peak_rss_kb",
            "value": 13456,
            "unit": "KB"
          },
          {
            "name": "connection_churn_avg_ms",
            "value": 1.5,
            "unit": "ms"
          },
          {
            "name": "connection_churn_conns_sec",
            "value": 666.7,
            "unit": "conn/sec (info only)"
          },
          {
            "name": "connection_churn_peak_rss_kb",
            "value": 10872,
            "unit": "KB"
          },
          {
            "name": "connection_storm_100_p95",
            "value": 66,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_avg",
            "value": 45.46,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_peak_rss_kb",
            "value": 8552,
            "unit": "KB"
          },
          {
            "name": "connection_storm_10_p95",
            "value": 8.55,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_avg",
            "value": 7,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_peak_rss_kb",
            "value": 10872,
            "unit": "KB"
          },
          {
            "name": "connection_storm_500_p95",
            "value": 370,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_avg",
            "value": 286.768,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_peak_rss_kb",
            "value": 8552,
            "unit": "KB"
          },
          {
            "name": "echo_latency_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_avg",
            "value": 0.14,
            "unit": "ms"
          },
          {
            "name": "echo_latency_peak_rss_kb",
            "value": 10840,
            "unit": "KB"
          },
          {
            "name": "echo_throughput_us_per_msg",
            "value": 30.664,
            "unit": "µs/msg"
          },
          {
            "name": "echo_throughput_msgs_sec",
            "value": 32611,
            "unit": "msgs/sec (info only)"
          },
          {
            "name": "echo_throughput_peak_rss_kb",
            "value": 15412,
            "unit": "KB"
          },
          {
            "name": "sustained_load_rtt_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_total_msgs",
            "value": 174950,
            "unit": "msgs (info only)"
          },
          {
            "name": "sustained_load_peak_rss_kb",
            "value": 16120,
            "unit": "KB"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "joe@walnes.com",
            "name": "Joe Walnes",
            "username": "joewalnes"
          },
          "committer": {
            "email": "noreply@github.com",
            "name": "GitHub",
            "username": "web-flow"
          },
          "distinct": true,
          "id": "16d3db0fe81e4346d18fce8949df3d12f0539db4",
          "message": "Add --passstderr to forward STDERR to WebSocket clients as tagged JSON\n\nRebase and rework of #459 (by @Formatted) onto current master.\n\nForwards STDERR to WebSocket clients as tagged JSON, alongside tagged\nSTDOUT, so a client can tell the two apart:\n  {\"stream\":\"stdout\",\"data\":\"...\"}\n  {\"stream\":\"stderr\",\"data\":\"...\"}\nSTDERR is still logged server-side either way, same as without the\nflag. Addresses #403 (open since 2021).\n\nChanges from the original PR:\n- The tagged stdout/stderr readers now integrate with the done-channel\n  leak fix from the earlier goroutine-leak PR: each select{}s on the\n  output send against Terminate's done signal, same as the plain text\n  and binary readers, instead of blocking unconditionally. Verified\n  by temporarily reverting just that part and watching the new\n  regression test fail (3 leaked goroutines), then restoring it.\n- --binary and --passstderr are now mutually exclusive, rejected at\n  startup with a clear error. The original PR silently dropped\n  --binary whenever --passstderr was set (StartReading branched on\n  passStderr before bin), which would corrupt binary output instead\n  of erroring - tagging arbitrary binary chunks as JSON string data\n  isn't implemented, so refusing the combination is safer than a\n  partial implementation.\n- JSON encoding now goes through encoding/json (a small taggedMessage\n  struct) instead of a hand-rolled escaper, so it can't emit invalid\n  JSON for control characters or non-UTF8 bytes the original escaper\n  didn't handle.\n- Added a --binary/--passstderr validation unit test, a goroutine-leak\n  regression test mirroring the process-endpoint one, an integration\n  test asserting the tagged JSON over a real WebSocket connection (and\n  that STDERR still reaches the server log), and a QA plan entry.\n\n\n\nClaude-Session: https://claude.ai/code/session_01M882UWfvyaq5KGvaV37idr\n\nCo-authored-by: Claude <noreply@anthropic.com>\nCo-authored-by: Formatted <14853553+Formatted@users.noreply.github.com>",
          "timestamp": "2026-07-09T17:35:10-07:00",
          "tree_id": "cfeaf6e01dd4d51a979499956894217b7fc7d88b",
          "url": "https://github.com/joewalnes/websocketd/commit/16d3db0fe81e4346d18fce8949df3d12f0539db4"
        },
        "date": 1783643791958,
        "tool": "customSmallerIsBetter",
        "benches": [
          {
            "name": "backpressure_msgs_echoed",
            "value": 149,
            "unit": "msgs (info only)"
          },
          {
            "name": "backpressure_delivery_ratio",
            "value": 0.0149,
            "unit": "ratio (info only)"
          },
          {
            "name": "backpressure_peak_rss_kb",
            "value": 10952,
            "unit": "KB"
          },
          {
            "name": "binary_10k_MB_sec",
            "value": 0.98,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_10k_peak_rss_kb",
            "value": 13620,
            "unit": "KB"
          },
          {
            "name": "binary_1k_MB_sec",
            "value": 0.1,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_1k_peak_rss_kb",
            "value": 13552,
            "unit": "KB"
          },
          {
            "name": "binary_64k_MB_sec",
            "value": 6.25,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_64k_peak_rss_kb",
            "value": 13620,
            "unit": "KB"
          },
          {
            "name": "connection_churn_avg_ms",
            "value": 1.6,
            "unit": "ms"
          },
          {
            "name": "connection_churn_conns_sec",
            "value": 625,
            "unit": "conn/sec (info only)"
          },
          {
            "name": "connection_churn_peak_rss_kb",
            "value": 10964,
            "unit": "KB"
          },
          {
            "name": "connection_storm_100_p95",
            "value": 72.1,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_avg",
            "value": 51.39,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_peak_rss_kb",
            "value": 8580,
            "unit": "KB"
          },
          {
            "name": "connection_storm_10_p95",
            "value": 8,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_avg",
            "value": 6.2,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_peak_rss_kb",
            "value": 8588,
            "unit": "KB"
          },
          {
            "name": "connection_storm_500_p95",
            "value": 304.05,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_avg",
            "value": 175.692,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_peak_rss_kb",
            "value": 8576,
            "unit": "KB"
          },
          {
            "name": "echo_latency_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_avg",
            "value": 0.139,
            "unit": "ms"
          },
          {
            "name": "echo_latency_peak_rss_kb",
            "value": 8580,
            "unit": "KB"
          },
          {
            "name": "echo_throughput_us_per_msg",
            "value": 29.466,
            "unit": "µs/msg"
          },
          {
            "name": "echo_throughput_msgs_sec",
            "value": 33937,
            "unit": "msgs/sec (info only)"
          },
          {
            "name": "echo_throughput_peak_rss_kb",
            "value": 15168,
            "unit": "KB"
          },
          {
            "name": "sustained_load_rtt_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_total_msgs",
            "value": 174951,
            "unit": "msgs (info only)"
          },
          {
            "name": "sustained_load_peak_rss_kb",
            "value": 16252,
            "unit": "KB"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "joe@walnes.com",
            "name": "Joe Walnes",
            "username": "joewalnes"
          },
          "committer": {
            "email": "noreply@github.com",
            "name": "GitHub",
            "username": "web-flow"
          },
          "distinct": true,
          "id": "450ea3abb1f342dafd1e3dfab423d41be96932e5",
          "message": "Run each benchmark scenario 3x and report the median; bump alert threshold\n\nA single k6 run on shared GitHub Actions runners can vary 20%+ between\notherwise-identical commits (observed directly this session: a docs-\nonly PR that touches zero Go code got flagged for a 24% peak-RSS\n\"regression\", and another PR was flagged 39-70% \"worse\" when the\nunderlying throughput numbers had actually improved). That noise was\nproducing false-positive regression alerts.\n\nrun.sh now repeats each scenario RUNS_PER_SCENARIO times (default 3,\n--runs=N to override; --runs=1 restores the old single-run behavior)\nand merges the results before handing off to the existing report/\nregression-detection scripts, which are otherwise unchanged:\n\n- lib/merge-runs.py takes the per-metric median across all N\n  *_summary.run{i}.json files (recursively, matching by JSON path -\n  robust to new metrics without code changes here) and writes it to\n  *_summary.json, same filename to-benchmark-action.py and\n  generate-report.py already read.\n- For server RSS/FDs, merging the time series wouldn't produce a real\n  one, so the run whose peak RSS is closest to the group's median is\n  used as *_server.ndjson instead - the HTML report's memory chart\n  still shows one genuine run, not a synthetic average.\n- If any of the N runs fails outright, the whole scenario is reported\n  as failed rather than silently averaging over fewer runs.\n\nVerified with a stub k6 emitting distinct per-invocation values: the\nmerged summary reports the correct median (tested {20,30,40} -> 30),\nthe server.ndjson selection picks the run with the median peak RSS\n(tested with synthetic {6000,9000,8000} KB -> correctly picked the\n8000 KB run), and a mid-run k6 failure correctly fails the whole\nscenario (exit code 1, no merged summary.json produced) exactly as\nthe prior single-run behavior did.\n\nAlso bumped alert-threshold from 15% to 25% - median-of-3 already\nremoves most of the noise, so this covers what's left rather than\ncarrying the full slack alone - and fixed bench/README's CI\nIntegration section, which still claimed regressions \"block merges\"\nthough that's been advisory-only (fail-on-alert: false) since the\nk6-install fix earlier this session.\n\n\nClaude-Session: https://claude.ai/code/session_01M882UWfvyaq5KGvaV37idr\n\nCo-authored-by: Claude <noreply@anthropic.com>",
          "timestamp": "2026-07-09T18:01:51-07:00",
          "tree_id": "7d6594c540d943c1f285ea1b05e20277e6437fcd",
          "url": "https://github.com/joewalnes/websocketd/commit/450ea3abb1f342dafd1e3dfab423d41be96932e5"
        },
        "date": 1783645528313,
        "tool": "customSmallerIsBetter",
        "benches": [
          {
            "name": "backpressure_msgs_echoed",
            "value": 149,
            "unit": "msgs (info only)"
          },
          {
            "name": "backpressure_delivery_ratio",
            "value": 0.0149,
            "unit": "ratio (info only)"
          },
          {
            "name": "backpressure_peak_rss_kb",
            "value": 13012,
            "unit": "KB"
          },
          {
            "name": "binary_10k_MB_sec",
            "value": 0.98,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_10k_peak_rss_kb",
            "value": 13588,
            "unit": "KB"
          },
          {
            "name": "binary_1k_MB_sec",
            "value": 0.1,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_1k_peak_rss_kb",
            "value": 13544,
            "unit": "KB"
          },
          {
            "name": "binary_64k_MB_sec",
            "value": 6.25,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_64k_peak_rss_kb",
            "value": 15700,
            "unit": "KB"
          },
          {
            "name": "connection_churn_avg_ms",
            "value": 1.505,
            "unit": "ms"
          },
          {
            "name": "connection_churn_conns_sec",
            "value": 664.5,
            "unit": "conn/sec (info only)"
          },
          {
            "name": "connection_churn_peak_rss_kb",
            "value": 10904,
            "unit": "KB"
          },
          {
            "name": "connection_storm_100_p95",
            "value": 67.1,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_avg",
            "value": 46.26,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_peak_rss_kb",
            "value": 8580,
            "unit": "KB"
          },
          {
            "name": "connection_storm_10_p95",
            "value": 8.55,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_avg",
            "value": 6.5,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_peak_rss_kb",
            "value": 11088,
            "unit": "KB"
          },
          {
            "name": "connection_storm_500_p95",
            "value": 303,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_avg",
            "value": 187.016,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_peak_rss_kb",
            "value": 8584,
            "unit": "KB"
          },
          {
            "name": "echo_latency_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_avg",
            "value": 0.134,
            "unit": "ms"
          },
          {
            "name": "echo_latency_peak_rss_kb",
            "value": 8836,
            "unit": "KB"
          },
          {
            "name": "echo_throughput_us_per_msg",
            "value": 28.57,
            "unit": "µs/msg"
          },
          {
            "name": "echo_throughput_msgs_sec",
            "value": 35002,
            "unit": "msgs/sec (info only)"
          },
          {
            "name": "echo_throughput_peak_rss_kb",
            "value": 15596,
            "unit": "KB"
          },
          {
            "name": "sustained_load_rtt_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_total_msgs",
            "value": 174951,
            "unit": "msgs (info only)"
          },
          {
            "name": "sustained_load_peak_rss_kb",
            "value": 16352,
            "unit": "KB"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "joe@walnes.com",
            "name": "Joe Walnes",
            "username": "joewalnes"
          },
          "committer": {
            "email": "noreply@github.com",
            "name": "GitHub",
            "username": "web-flow"
          },
          "distinct": true,
          "id": "bb93b58f01d2870718f1a807f21bbc83aff3427a",
          "message": "Modernize JS in examples and README tutorial (#465) (#469)\n\nexamples/nodejs/count.js, examples/nodejs/greeter.js,\nexamples/html/count.html, and the README's inline tutorial snippet\nstill used pre-ES6 style (var, function expressions, string\nconcatenation, nested setTimeout callbacks). Updated to const/let,\narrow functions, template literals, and async/await, with no change\nin observable behavior (count.js still waits 500ms before the first\nprint, matching the existing bash/count.sh-vs-count.js inconsistency\nrather than \"fixing\" it as an out-of-scope behavior change).\n\nLeft examples/windows-jscript/* (intentionally legacy demo target),\nbench/scenarios/* (already modern), and libwebsocketd/console.go's\nembedded JS (separate dev-console refresh, #466) untouched.\n\n\nClaude-Session: https://claude.ai/code/session_01M882UWfvyaq5KGvaV37idr\n\nCo-authored-by: Claude <noreply@anthropic.com>",
          "timestamp": "2026-07-09T23:25:32-07:00",
          "tree_id": "c497ac1dc7abc3536bd1e87779cb54b3ce1a1489",
          "url": "https://github.com/joewalnes/websocketd/commit/bb93b58f01d2870718f1a807f21bbc83aff3427a"
        },
        "date": 1783664945877,
        "tool": "customSmallerIsBetter",
        "benches": [
          {
            "name": "backpressure_msgs_echoed",
            "value": 149,
            "unit": "msgs (info only)"
          },
          {
            "name": "backpressure_delivery_ratio",
            "value": 0.0149,
            "unit": "ratio (info only)"
          },
          {
            "name": "backpressure_peak_rss_kb",
            "value": 13080,
            "unit": "KB"
          },
          {
            "name": "binary_10k_MB_sec",
            "value": 0.98,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_10k_peak_rss_kb",
            "value": 11192,
            "unit": "KB"
          },
          {
            "name": "binary_1k_MB_sec",
            "value": 0.1,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_1k_peak_rss_kb",
            "value": 13584,
            "unit": "KB"
          },
          {
            "name": "binary_64k_MB_sec",
            "value": 6.25,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_64k_peak_rss_kb",
            "value": 13668,
            "unit": "KB"
          },
          {
            "name": "connection_churn_avg_ms",
            "value": 1.255,
            "unit": "ms"
          },
          {
            "name": "connection_churn_conns_sec",
            "value": 796.8,
            "unit": "conn/sec (info only)"
          },
          {
            "name": "connection_churn_peak_rss_kb",
            "value": 10928,
            "unit": "KB"
          },
          {
            "name": "connection_storm_100_p95",
            "value": 58,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_avg",
            "value": 42.89,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_peak_rss_kb",
            "value": 8648,
            "unit": "KB"
          },
          {
            "name": "connection_storm_10_p95",
            "value": 7,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_avg",
            "value": 6.1,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_peak_rss_kb",
            "value": 8860,
            "unit": "KB"
          },
          {
            "name": "connection_storm_500_p95",
            "value": 255,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_avg",
            "value": 181.606,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_peak_rss_kb",
            "value": 8644,
            "unit": "KB"
          },
          {
            "name": "echo_latency_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_avg",
            "value": 0.1,
            "unit": "ms"
          },
          {
            "name": "echo_latency_peak_rss_kb",
            "value": 8888,
            "unit": "KB"
          },
          {
            "name": "echo_throughput_us_per_msg",
            "value": 26.856,
            "unit": "µs/msg"
          },
          {
            "name": "echo_throughput_msgs_sec",
            "value": 37235,
            "unit": "msgs/sec (info only)"
          },
          {
            "name": "echo_throughput_peak_rss_kb",
            "value": 15812,
            "unit": "KB"
          },
          {
            "name": "sustained_load_rtt_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_total_msgs",
            "value": 174950,
            "unit": "msgs (info only)"
          },
          {
            "name": "sustained_load_peak_rss_kb",
            "value": 16504,
            "unit": "KB"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "joe@walnes.com",
            "name": "Joe Walnes",
            "username": "joewalnes"
          },
          "committer": {
            "email": "noreply@github.com",
            "name": "GitHub",
            "username": "web-flow"
          },
          "distinct": true,
          "id": "d1a43cab937a6a534ca18a44b971a9eb0ea55515",
          "message": "Modernize dev console's embedded JS (part 1 of #466) (#470)\n\nlibwebsocketd/console.go embeds the --devconsole page as a Go raw\nstring literal, and its inline <script> still used pre-ES6 style\n(var, function expressions). Updated to let/const and arrow functions.\n\nString concatenation was deliberately left as `+` rather than template\nliterals: the whole page is a Go raw string delimited by backticks, so\na JS template literal's backticks would terminate the Go string early\nand fail to build.\n\nWhile touching the var declarations, fixed a real scoping bug: a stray\nsemicolon after `var maxSendHistorySize = 100;` broke what looked like\na comma-separated var chain, leaving currentSendHistoryPosition and\nsendHistoryRollback as accidental implicit globals instead of properly\nscoped variables. Declaring them explicitly with let closes that gap.\n\nVerified with go build/test, a node --check syntax pass on the\nextracted script, and an end-to-end Playwright run against a live\nwebsocketd --devconsole instance exercising connect, message receipt,\nsend, send-history recall (which exercises the scoping fix above), and\ndisconnect — no page errors, all checks passed.\n\nVisual/behavioral refresh and feature additions to the console are\nleft for separate follow-up issues; this is syntax-only.\n\n\nClaude-Session: https://claude.ai/code/session_01M882UWfvyaq5KGvaV37idr\n\nCo-authored-by: Claude <noreply@anthropic.com>",
          "timestamp": "2026-07-10T07:37:20-07:00",
          "tree_id": "71f6a0871f20c58f36626ddb406d0edc82c0abdd",
          "url": "https://github.com/joewalnes/websocketd/commit/d1a43cab937a6a534ca18a44b971a9eb0ea55515"
        },
        "date": 1783694451665,
        "tool": "customSmallerIsBetter",
        "benches": [
          {
            "name": "backpressure_msgs_echoed",
            "value": 149,
            "unit": "msgs (info only)"
          },
          {
            "name": "backpressure_delivery_ratio",
            "value": 0.0149,
            "unit": "ratio (info only)"
          },
          {
            "name": "backpressure_peak_rss_kb",
            "value": 13020,
            "unit": "KB"
          },
          {
            "name": "binary_10k_MB_sec",
            "value": 0.98,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_10k_peak_rss_kb",
            "value": 13596,
            "unit": "KB"
          },
          {
            "name": "binary_1k_MB_sec",
            "value": 0.1,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_1k_peak_rss_kb",
            "value": 13572,
            "unit": "KB"
          },
          {
            "name": "binary_64k_MB_sec",
            "value": 6.25,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_64k_peak_rss_kb",
            "value": 13608,
            "unit": "KB"
          },
          {
            "name": "connection_churn_avg_ms",
            "value": 1.505,
            "unit": "ms"
          },
          {
            "name": "connection_churn_conns_sec",
            "value": 664.5,
            "unit": "conn/sec (info only)"
          },
          {
            "name": "connection_churn_peak_rss_kb",
            "value": 10908,
            "unit": "KB"
          },
          {
            "name": "connection_storm_100_p95",
            "value": 62,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_avg",
            "value": 46.13,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_peak_rss_kb",
            "value": 8580,
            "unit": "KB"
          },
          {
            "name": "connection_storm_10_p95",
            "value": 8,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_avg",
            "value": 6.6,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_peak_rss_kb",
            "value": 10956,
            "unit": "KB"
          },
          {
            "name": "connection_storm_500_p95",
            "value": 337.05,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_avg",
            "value": 238.024,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_peak_rss_kb",
            "value": 8580,
            "unit": "KB"
          },
          {
            "name": "echo_latency_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_avg",
            "value": 0.145,
            "unit": "ms"
          },
          {
            "name": "echo_latency_peak_rss_kb",
            "value": 8824,
            "unit": "KB"
          },
          {
            "name": "echo_throughput_us_per_msg",
            "value": 29.148,
            "unit": "µs/msg"
          },
          {
            "name": "echo_throughput_msgs_sec",
            "value": 34307,
            "unit": "msgs/sec (info only)"
          },
          {
            "name": "echo_throughput_peak_rss_kb",
            "value": 15692,
            "unit": "KB"
          },
          {
            "name": "sustained_load_rtt_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_total_msgs",
            "value": 174950,
            "unit": "msgs (info only)"
          },
          {
            "name": "sustained_load_peak_rss_kb",
            "value": 16244,
            "unit": "KB"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "joe@walnes.com",
            "name": "Joe Walnes",
            "username": "joewalnes"
          },
          "committer": {
            "email": "joe@walnes.com",
            "name": "Joe Walnes",
            "username": "joewalnes"
          },
          "distinct": false,
          "id": "1393cbf5e95c341a60af1e0e473ecdc9d06de308",
          "message": "Stop the static file server following symlinks out of --staticdir\n\nhttp.FileServer(http.Dir(StaticDir)) blocks \"..\" traversal but still\nfollows a symlink placed inside StaticDir that points outside it, serving\nthe target's contents — read-only disclosure of arbitrary files. It needs a\nsymlink to already exist inside the served directory, so this is lower\nseverity than the CGI escape, but the server should still hold the boundary.\n\nWrap the filesystem in a boundedDir that defers to http.Dir for cleaning,\n\"..\" rejection, and os error semantics (missing files stay 404), then reuses\ncheckPathBoundary on the resolved path and returns os.ErrNotExist if it\nescapes. Wrapping the FileSystem rather than pre-checking in serveStatic\nguards every Open the FileServer performs (index.html, directory entries),\nnot just the top-level request path. Symlinks that stay within the directory\nstill resolve.\n\nCo-Authored-By: Claude Opus 4.8 <noreply@anthropic.com>",
          "timestamp": "2026-08-17T11:21:07-07:00",
          "tree_id": "90b15ffbae8ba65ad08b10e1fd80652aa239b9bc",
          "url": "https://github.com/joewalnes/websocketd/commit/1393cbf5e95c341a60af1e0e473ecdc9d06de308"
        },
        "date": 1786991507123,
        "tool": "customSmallerIsBetter",
        "benches": [
          {
            "name": "backpressure_msgs_echoed",
            "value": 149,
            "unit": "msgs (info only)"
          },
          {
            "name": "backpressure_delivery_ratio",
            "value": 0.0149,
            "unit": "ratio (info only)"
          },
          {
            "name": "backpressure_peak_rss_kb",
            "value": 13160,
            "unit": "KB"
          },
          {
            "name": "binary_10k_MB_sec",
            "value": 0.98,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_10k_peak_rss_kb",
            "value": 13660,
            "unit": "KB"
          },
          {
            "name": "binary_1k_MB_sec",
            "value": 0.1,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_1k_peak_rss_kb",
            "value": 13648,
            "unit": "KB"
          },
          {
            "name": "binary_64k_MB_sec",
            "value": 6.25,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_64k_peak_rss_kb",
            "value": 9132,
            "unit": "KB"
          },
          {
            "name": "connection_churn_avg_ms",
            "value": 1.235,
            "unit": "ms"
          },
          {
            "name": "connection_churn_conns_sec",
            "value": 809.7,
            "unit": "conn/sec (info only)"
          },
          {
            "name": "connection_churn_peak_rss_kb",
            "value": 11016,
            "unit": "KB"
          },
          {
            "name": "connection_storm_100_p95",
            "value": 50,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_avg",
            "value": 36.7,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_peak_rss_kb",
            "value": 8600,
            "unit": "KB"
          },
          {
            "name": "connection_storm_10_p95",
            "value": 7,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_avg",
            "value": 6.6,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_peak_rss_kb",
            "value": 11064,
            "unit": "KB"
          },
          {
            "name": "connection_storm_500_p95",
            "value": 264.05,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_avg",
            "value": 181.166,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_peak_rss_kb",
            "value": 8600,
            "unit": "KB"
          },
          {
            "name": "echo_latency_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_avg",
            "value": 0.104,
            "unit": "ms"
          },
          {
            "name": "echo_latency_peak_rss_kb",
            "value": 11016,
            "unit": "KB"
          },
          {
            "name": "echo_throughput_us_per_msg",
            "value": 25.921,
            "unit": "µs/msg"
          },
          {
            "name": "echo_throughput_msgs_sec",
            "value": 38579,
            "unit": "msgs/sec (info only)"
          },
          {
            "name": "echo_throughput_peak_rss_kb",
            "value": 15688,
            "unit": "KB"
          },
          {
            "name": "sustained_load_rtt_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_total_msgs",
            "value": 174951,
            "unit": "msgs (info only)"
          },
          {
            "name": "sustained_load_peak_rss_kb",
            "value": 16392,
            "unit": "KB"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "joe@walnes.com",
            "name": "Joe Walnes",
            "username": "joewalnes"
          },
          "committer": {
            "email": "joe@walnes.com",
            "name": "Joe Walnes",
            "username": "joewalnes"
          },
          "distinct": true,
          "id": "53c73db387748851b33e437aac9e0b60ee907bdb",
          "message": "Fix the Windows CGI path test, which asserted the wrong outcome\n\nTestResolveCgiPathBackslash has been red on Windows CI since the --cgidir\nconfinement landed. It looked like a traversal gap but was not: the paths it\nflagged were C:\\srv\\cgi\\windows\\system32\\cmd.exe and C:\\srv\\cgi\\evil.bat,\nboth inside the CGI directory.\n\nfilepath.ToSlash rewrites every backslash to a slash before path.Clean runs,\nso a \"..\\\" segment folds back inside cgiDir exactly like \"../\" does — which\nis the behavior the slash cases in the sibling table deliberately accept. The\ntest demanded refusal for one spelling and fold-back for the other.\n\nAssert the property that actually matters instead: the resolved path is\ncontained in cgiDir, checked with containsPath on every accepted result\nindependently of the expected string. Adds a nested backslash path and two\ncases that must still be refused because they reduce to the directory itself.\n\nAlso corrects the comment in resolveCgiPath (and the matching diary entry)\nthat credited the containsPath call with catching Windows separators that\nslash-space cleaning never saw. That mechanism does not exist; the check is\nkept as a fail-closed guard and is now commented as such.\n\nNo behavior change and no security impact.\n\nCo-Authored-By: Claude Opus 5 (1M context) <noreply@anthropic.com>",
          "timestamp": "2026-08-17T11:39:49-07:00",
          "tree_id": "58ced5f0115904ba05e83da5e2640e05c2123b8b",
          "url": "https://github.com/joewalnes/websocketd/commit/53c73db387748851b33e437aac9e0b60ee907bdb"
        },
        "date": 1786992219023,
        "tool": "customSmallerIsBetter",
        "benches": [
          {
            "name": "backpressure_msgs_echoed",
            "value": 149,
            "unit": "msgs (info only)"
          },
          {
            "name": "backpressure_delivery_ratio",
            "value": 0.0149,
            "unit": "ratio (info only)"
          },
          {
            "name": "backpressure_peak_rss_kb",
            "value": 13096,
            "unit": "KB"
          },
          {
            "name": "binary_10k_MB_sec",
            "value": 0.98,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_10k_peak_rss_kb",
            "value": 13628,
            "unit": "KB"
          },
          {
            "name": "binary_1k_MB_sec",
            "value": 0.1,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_1k_peak_rss_kb",
            "value": 13580,
            "unit": "KB"
          },
          {
            "name": "binary_64k_MB_sec",
            "value": 6.25,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_64k_peak_rss_kb",
            "value": 13672,
            "unit": "KB"
          },
          {
            "name": "connection_churn_avg_ms",
            "value": 1.515,
            "unit": "ms"
          },
          {
            "name": "connection_churn_conns_sec",
            "value": 660.1,
            "unit": "conn/sec (info only)"
          },
          {
            "name": "connection_churn_peak_rss_kb",
            "value": 10984,
            "unit": "KB"
          },
          {
            "name": "connection_storm_100_p95",
            "value": 61,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_avg",
            "value": 42.55,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_peak_rss_kb",
            "value": 8536,
            "unit": "KB"
          },
          {
            "name": "connection_storm_10_p95",
            "value": 9,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_avg",
            "value": 7.8,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_peak_rss_kb",
            "value": 11032,
            "unit": "KB"
          },
          {
            "name": "connection_storm_500_p95",
            "value": 336.05,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_avg",
            "value": 228.378,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_peak_rss_kb",
            "value": 8536,
            "unit": "KB"
          },
          {
            "name": "echo_latency_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_avg",
            "value": 0.155,
            "unit": "ms"
          },
          {
            "name": "echo_latency_peak_rss_kb",
            "value": 8904,
            "unit": "KB"
          },
          {
            "name": "echo_throughput_us_per_msg",
            "value": 28.968,
            "unit": "µs/msg"
          },
          {
            "name": "echo_throughput_msgs_sec",
            "value": 34521,
            "unit": "msgs/sec (info only)"
          },
          {
            "name": "echo_throughput_peak_rss_kb",
            "value": 15648,
            "unit": "KB"
          },
          {
            "name": "sustained_load_rtt_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_total_msgs",
            "value": 174950,
            "unit": "msgs (info only)"
          },
          {
            "name": "sustained_load_peak_rss_kb",
            "value": 16280,
            "unit": "KB"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "joe@walnes.com",
            "name": "Joe Walnes",
            "username": "joewalnes"
          },
          "committer": {
            "email": "joe@walnes.com",
            "name": "Joe Walnes",
            "username": "joewalnes"
          },
          "distinct": true,
          "id": "5b01d24a739908aaa964e17e2e27efb070e5a5f9",
          "message": "Stop one failing platform cancelling the rest of the test matrix\n\nThe default fail-fast cancelled the Windows job 57s in because the ARM64 job\nhad failed on an unrelated flake, so the run reported nothing about the\nplatform whose result was actually being waited on. A cross-platform matrix\nis least informative exactly when it stops at the first red runner.\n\nCo-Authored-By: Claude Opus 5 (1M context) <noreply@anthropic.com>",
          "timestamp": "2026-08-17T11:57:36-07:00",
          "tree_id": "7d1b77d8551e262dc7ea260c752dbcc6b26fc523",
          "url": "https://github.com/joewalnes/websocketd/commit/5b01d24a739908aaa964e17e2e27efb070e5a5f9"
        },
        "date": 1786993281454,
        "tool": "customSmallerIsBetter",
        "benches": [
          {
            "name": "backpressure_msgs_echoed",
            "value": 149,
            "unit": "msgs (info only)"
          },
          {
            "name": "backpressure_delivery_ratio",
            "value": 0.0149,
            "unit": "ratio (info only)"
          },
          {
            "name": "backpressure_peak_rss_kb",
            "value": 13104,
            "unit": "KB"
          },
          {
            "name": "binary_10k_MB_sec",
            "value": 0.98,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_10k_peak_rss_kb",
            "value": 13640,
            "unit": "KB"
          },
          {
            "name": "binary_1k_MB_sec",
            "value": 0.1,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_1k_peak_rss_kb",
            "value": 13564,
            "unit": "KB"
          },
          {
            "name": "binary_64k_MB_sec",
            "value": 6.25,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_64k_peak_rss_kb",
            "value": 15732,
            "unit": "KB"
          },
          {
            "name": "connection_churn_avg_ms",
            "value": 1.54,
            "unit": "ms"
          },
          {
            "name": "connection_churn_conns_sec",
            "value": 649.4,
            "unit": "conn/sec (info only)"
          },
          {
            "name": "connection_churn_peak_rss_kb",
            "value": 10960,
            "unit": "KB"
          },
          {
            "name": "connection_storm_100_p95",
            "value": 71,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_avg",
            "value": 49.26,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_peak_rss_kb",
            "value": 8532,
            "unit": "KB"
          },
          {
            "name": "connection_storm_10_p95",
            "value": 9,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_avg",
            "value": 7.2,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_peak_rss_kb",
            "value": 11024,
            "unit": "KB"
          },
          {
            "name": "connection_storm_500_p95",
            "value": 316,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_avg",
            "value": 211.63,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_peak_rss_kb",
            "value": 8536,
            "unit": "KB"
          },
          {
            "name": "echo_latency_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_avg",
            "value": 0.157,
            "unit": "ms"
          },
          {
            "name": "echo_latency_peak_rss_kb",
            "value": 10948,
            "unit": "KB"
          },
          {
            "name": "echo_throughput_us_per_msg",
            "value": 30.357,
            "unit": "µs/msg"
          },
          {
            "name": "echo_throughput_msgs_sec",
            "value": 32942,
            "unit": "msgs/sec (info only)"
          },
          {
            "name": "echo_throughput_peak_rss_kb",
            "value": 15344,
            "unit": "KB"
          },
          {
            "name": "sustained_load_rtt_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_total_msgs",
            "value": 174950,
            "unit": "msgs (info only)"
          },
          {
            "name": "sustained_load_peak_rss_kb",
            "value": 16248,
            "unit": "KB"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "joe@walnes.com",
            "name": "Joe Walnes",
            "username": "joewalnes"
          },
          "committer": {
            "email": "joe@walnes.com",
            "name": "Joe Walnes",
            "username": "joewalnes"
          },
          "distinct": true,
          "id": "618423b032298c24ea95d4f5a68a76611d26dc86",
          "message": "Note the qa/integration test-cache gotcha in CLAUDE.md\n\nA 1 MiB --maxframesize default silently broke two 2 MiB integration tests, and\n`go test ./...` reported them cached-green because changing libwebsocketd/main\ndoes not invalidate the qa/integration cache (it keys on that package's own\nsources, not the websocketd binary those tests build). Document the -count=1\nrequirement so the next cross-package change does not ship on a stale pass.\n\nCo-Authored-By: Claude Opus 4.8 <noreply@anthropic.com>",
          "timestamp": "2026-08-17T15:43:52-07:00",
          "tree_id": "2d61a36164f8b29b2a03e79d24c0805faac00f51",
          "url": "https://github.com/joewalnes/websocketd/commit/618423b032298c24ea95d4f5a68a76611d26dc86"
        },
        "date": 1787006893883,
        "tool": "customSmallerIsBetter",
        "benches": [
          {
            "name": "backpressure_msgs_echoed",
            "value": 149,
            "unit": "msgs (info only)"
          },
          {
            "name": "backpressure_delivery_ratio",
            "value": 0.0149,
            "unit": "ratio (info only)"
          },
          {
            "name": "backpressure_peak_rss_kb",
            "value": 13044,
            "unit": "KB"
          },
          {
            "name": "binary_10k_MB_sec",
            "value": 0.98,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_10k_peak_rss_kb",
            "value": 13600,
            "unit": "KB"
          },
          {
            "name": "binary_1k_MB_sec",
            "value": 0.1,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_1k_peak_rss_kb",
            "value": 13540,
            "unit": "KB"
          },
          {
            "name": "binary_64k_MB_sec",
            "value": 6.25,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_64k_peak_rss_kb",
            "value": 13604,
            "unit": "KB"
          },
          {
            "name": "connection_churn_avg_ms",
            "value": 1.61,
            "unit": "ms"
          },
          {
            "name": "connection_churn_conns_sec",
            "value": 621.1,
            "unit": "conn/sec (info only)"
          },
          {
            "name": "connection_churn_peak_rss_kb",
            "value": 10908,
            "unit": "KB"
          },
          {
            "name": "connection_storm_100_p95",
            "value": 66,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_avg",
            "value": 44.62,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_peak_rss_kb",
            "value": 8540,
            "unit": "KB"
          },
          {
            "name": "connection_storm_10_p95",
            "value": 8.55,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_avg",
            "value": 6.9,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_peak_rss_kb",
            "value": 10968,
            "unit": "KB"
          },
          {
            "name": "connection_storm_500_p95",
            "value": 339.25,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_avg",
            "value": 248.636,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_peak_rss_kb",
            "value": 8548,
            "unit": "KB"
          },
          {
            "name": "echo_latency_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_avg",
            "value": 0.15,
            "unit": "ms"
          },
          {
            "name": "echo_latency_peak_rss_kb",
            "value": 10888,
            "unit": "KB"
          },
          {
            "name": "echo_throughput_us_per_msg",
            "value": 30.23,
            "unit": "µs/msg"
          },
          {
            "name": "echo_throughput_msgs_sec",
            "value": 33079,
            "unit": "msgs/sec (info only)"
          },
          {
            "name": "echo_throughput_peak_rss_kb",
            "value": 13912,
            "unit": "KB"
          },
          {
            "name": "sustained_load_rtt_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_total_msgs",
            "value": 174951,
            "unit": "msgs (info only)"
          },
          {
            "name": "sustained_load_peak_rss_kb",
            "value": 16192,
            "unit": "KB"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "joe@walnes.com",
            "name": "Joe Walnes",
            "username": "joewalnes"
          },
          "committer": {
            "email": "joe@walnes.com",
            "name": "Joe Walnes",
            "username": "joewalnes"
          },
          "distinct": true,
          "id": "e254d6500f3e5ee93aacb80e1444c71deda9ad0a",
          "message": "Refuse to start --unixsocket over a socket another server is using\n\nserveUnixSocket unlinked any socket file at the configured path before\nbinding, without checking whether a server was still listening on it.\nStarting a second instance on a path a healthy one already owned silently\nstole it: the incumbent kept running and kept its child processes, but\nnothing could reach it again, and neither process logged anything.\n\nProbe before unlinking. A successful dial to an AF_UNIX path proves someone\nis listening, so refuse to start; a refused connection proves the file is\nstale and safe to remove. This matches what a TCP listener already does when\nits port is taken, which is the behavior the Unix socket path was missing.\n\nNote for anyone restarting websocketd: a start that used to appear to\nsucceed is now a hard failure, so a script that launches the replacement\nbefore stopping the incumbent must stop it first.\n\nDeliberately not paired with socket cleanup on exit. websocketd installs no\nsignal handlers, so doing that would have meant adding them — either only on\nthe --unixsocket path, making an identical SIGTERM exit 143 for a TCP-only\nserver and 0 for a socket one, or globally, changing Ctrl+C and SIGTERM\nsemantics for every user to serve a niche feature. Socket files keep\noutliving their server exactly as before, and startup recovery remains the\nonly cleanup mechanism.\n\nCo-Authored-By: Claude Opus 5 <noreply@anthropic.com>",
          "timestamp": "2026-08-20T06:00:07-07:00",
          "tree_id": "06e93a0478700bfae4c71661c6a11bdeb63ac34e",
          "url": "https://github.com/joewalnes/websocketd/commit/e254d6500f3e5ee93aacb80e1444c71deda9ad0a"
        },
        "date": 1787231167895,
        "tool": "customSmallerIsBetter",
        "benches": [
          {
            "name": "backpressure_msgs_echoed",
            "value": 149,
            "unit": "msgs (info only)"
          },
          {
            "name": "backpressure_delivery_ratio",
            "value": 0.0149,
            "unit": "ratio (info only)"
          },
          {
            "name": "backpressure_peak_rss_kb",
            "value": 13048,
            "unit": "KB"
          },
          {
            "name": "binary_10k_MB_sec",
            "value": 0.98,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_10k_peak_rss_kb",
            "value": 13580,
            "unit": "KB"
          },
          {
            "name": "binary_1k_MB_sec",
            "value": 0.1,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_1k_peak_rss_kb",
            "value": 13552,
            "unit": "KB"
          },
          {
            "name": "binary_64k_MB_sec",
            "value": 6.25,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_64k_peak_rss_kb",
            "value": 13600,
            "unit": "KB"
          },
          {
            "name": "connection_churn_avg_ms",
            "value": 1.685,
            "unit": "ms"
          },
          {
            "name": "connection_churn_conns_sec",
            "value": 593.5,
            "unit": "conn/sec (info only)"
          },
          {
            "name": "connection_churn_peak_rss_kb",
            "value": 10936,
            "unit": "KB"
          },
          {
            "name": "connection_storm_100_p95",
            "value": 66,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_avg",
            "value": 46.12,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_peak_rss_kb",
            "value": 8644,
            "unit": "KB"
          },
          {
            "name": "connection_storm_10_p95",
            "value": 8,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_avg",
            "value": 6.7,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_peak_rss_kb",
            "value": 11008,
            "unit": "KB"
          },
          {
            "name": "connection_storm_500_p95",
            "value": 311,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_avg",
            "value": 209.384,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_peak_rss_kb",
            "value": 8644,
            "unit": "KB"
          },
          {
            "name": "echo_latency_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_avg",
            "value": 0.129,
            "unit": "ms"
          },
          {
            "name": "echo_latency_peak_rss_kb",
            "value": 10920,
            "unit": "KB"
          },
          {
            "name": "echo_throughput_us_per_msg",
            "value": 26.455,
            "unit": "µs/msg"
          },
          {
            "name": "echo_throughput_msgs_sec",
            "value": 37800,
            "unit": "msgs/sec (info only)"
          },
          {
            "name": "echo_throughput_peak_rss_kb",
            "value": 14100,
            "unit": "KB"
          },
          {
            "name": "sustained_load_rtt_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_total_msgs",
            "value": 174950,
            "unit": "msgs (info only)"
          },
          {
            "name": "sustained_load_peak_rss_kb",
            "value": 16268,
            "unit": "KB"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "joe@walnes.com",
            "name": "Joe Walnes",
            "username": "joewalnes"
          },
          "committer": {
            "email": "joe@walnes.com",
            "name": "Joe Walnes",
            "username": "joewalnes"
          },
          "distinct": true,
          "id": "a4e07977e08d83f4bffe83982717a314939f810d",
          "message": "Serve the website from website/ on main via GitHub Actions\n\nThe site lived on the gh-pages branch, which is the legacy Pages layout and\nmeant the website was invisible during normal work — a change to the CLI or\nthe tutorial had to be remembered separately, on another branch, and usually\nwas not.\n\nMove the site to website/ on main and publish it with actions/deploy-pages.\nDeploying from a workflow rather than a branch also leaves room for a build\nstep later, which is what makes a generated manual (#467) practical without\ncommitting built HTML.\n\nwebsite/CNAME carries the custom domain and is part of the deployed artifact.\nPages reads the custom domain from the published site, so a deploy without it\ncan clear the domain and the TLS cert with it; the workflow fails fast if the\nfile is missing rather than publishing a site that silently drops it.\n\nThe gh-pages branch is kept, because bench.yml still pushes benchmark results\nthere, but it is no longer served. https://websocketd.com/dev/bench/ will\nstart returning 404 — the data remains on the branch and the benchmark\ntooling is untouched.\n\nCo-Authored-By: Claude Opus 5 <noreply@anthropic.com>",
          "timestamp": "2026-08-20T06:14:07-07:00",
          "tree_id": "90f3111e36189d35f811a519356edc0e81211f5d",
          "url": "https://github.com/joewalnes/websocketd/commit/a4e07977e08d83f4bffe83982717a314939f810d"
        },
        "date": 1787231869313,
        "tool": "customSmallerIsBetter",
        "benches": [
          {
            "name": "backpressure_msgs_echoed",
            "value": 149,
            "unit": "msgs (info only)"
          },
          {
            "name": "backpressure_delivery_ratio",
            "value": 0.0149,
            "unit": "ratio (info only)"
          },
          {
            "name": "backpressure_peak_rss_kb",
            "value": 13052,
            "unit": "KB"
          },
          {
            "name": "binary_10k_MB_sec",
            "value": 0.98,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_10k_peak_rss_kb",
            "value": 13584,
            "unit": "KB"
          },
          {
            "name": "binary_1k_MB_sec",
            "value": 0.1,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_1k_peak_rss_kb",
            "value": 13504,
            "unit": "KB"
          },
          {
            "name": "binary_64k_MB_sec",
            "value": 6.25,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_64k_peak_rss_kb",
            "value": 13604,
            "unit": "KB"
          },
          {
            "name": "connection_churn_avg_ms",
            "value": 1.6,
            "unit": "ms"
          },
          {
            "name": "connection_churn_conns_sec",
            "value": 625,
            "unit": "conn/sec (info only)"
          },
          {
            "name": "connection_churn_peak_rss_kb",
            "value": 10928,
            "unit": "KB"
          },
          {
            "name": "connection_storm_100_p95",
            "value": 59,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_avg",
            "value": 43.38,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_peak_rss_kb",
            "value": 8624,
            "unit": "KB"
          },
          {
            "name": "connection_storm_10_p95",
            "value": 8,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_avg",
            "value": 6.9,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_peak_rss_kb",
            "value": 10988,
            "unit": "KB"
          },
          {
            "name": "connection_storm_500_p95",
            "value": 346.05,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_avg",
            "value": 259.272,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_peak_rss_kb",
            "value": 8640,
            "unit": "KB"
          },
          {
            "name": "echo_latency_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_avg",
            "value": 0.128,
            "unit": "ms"
          },
          {
            "name": "echo_latency_peak_rss_kb",
            "value": 10888,
            "unit": "KB"
          },
          {
            "name": "echo_throughput_us_per_msg",
            "value": 26.435,
            "unit": "µs/msg"
          },
          {
            "name": "echo_throughput_msgs_sec",
            "value": 37829,
            "unit": "msgs/sec (info only)"
          },
          {
            "name": "echo_throughput_peak_rss_kb",
            "value": 15212,
            "unit": "KB"
          },
          {
            "name": "sustained_load_rtt_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_total_msgs",
            "value": 174950,
            "unit": "msgs (info only)"
          },
          {
            "name": "sustained_load_peak_rss_kb",
            "value": 16188,
            "unit": "KB"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "joe@walnes.com",
            "name": "Joe Walnes",
            "username": "joewalnes"
          },
          "committer": {
            "email": "joe@walnes.com",
            "name": "Joe Walnes",
            "username": "joewalnes"
          },
          "distinct": true,
          "id": "1c4c5185ded4605ceb7913c4c505f1c05eaf5242",
          "message": "Point site links at https and drop the dead benchmark dashboard link\n\nwebsocketd.com now enforces HTTPS, so the http:// links in --help, the dev\nconsole, the man page and the fpm package metadata only served a redirect.\n\nbench/README.md linked to https://websocketd.com/dev/bench/, which stopped\nresolving when the site moved off the gh-pages branch. The benchmark action\nstill publishes there and the data is intact, so point at the branch instead\nof a URL that 404s.\n\nCo-Authored-By: Claude Opus 5 <noreply@anthropic.com>",
          "timestamp": "2026-08-20T07:52:33-07:00",
          "tree_id": "ba8f28db0251e86b04f37fe9e84616592576c30e",
          "url": "https://github.com/joewalnes/websocketd/commit/1c4c5185ded4605ceb7913c4c505f1c05eaf5242"
        },
        "date": 1787237779494,
        "tool": "customSmallerIsBetter",
        "benches": [
          {
            "name": "backpressure_msgs_echoed",
            "value": 149,
            "unit": "msgs (info only)"
          },
          {
            "name": "backpressure_delivery_ratio",
            "value": 0.0149,
            "unit": "ratio (info only)"
          },
          {
            "name": "backpressure_peak_rss_kb",
            "value": 13052,
            "unit": "KB"
          },
          {
            "name": "binary_10k_MB_sec",
            "value": 0.98,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_10k_peak_rss_kb",
            "value": 13516,
            "unit": "KB"
          },
          {
            "name": "binary_1k_MB_sec",
            "value": 0.1,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_1k_peak_rss_kb",
            "value": 13564,
            "unit": "KB"
          },
          {
            "name": "binary_64k_MB_sec",
            "value": 6.25,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_64k_peak_rss_kb",
            "value": 13604,
            "unit": "KB"
          },
          {
            "name": "connection_churn_avg_ms",
            "value": 1.545,
            "unit": "ms"
          },
          {
            "name": "connection_churn_conns_sec",
            "value": 647.2,
            "unit": "conn/sec (info only)"
          },
          {
            "name": "connection_churn_peak_rss_kb",
            "value": 10908,
            "unit": "KB"
          },
          {
            "name": "connection_storm_100_p95",
            "value": 62.05,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_avg",
            "value": 39.56,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_peak_rss_kb",
            "value": 8628,
            "unit": "KB"
          },
          {
            "name": "connection_storm_10_p95",
            "value": 9,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_avg",
            "value": 6.9,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_peak_rss_kb",
            "value": 10940,
            "unit": "KB"
          },
          {
            "name": "connection_storm_500_p95",
            "value": 316,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_avg",
            "value": 187.086,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_peak_rss_kb",
            "value": 8640,
            "unit": "KB"
          },
          {
            "name": "echo_latency_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_avg",
            "value": 0.156,
            "unit": "ms"
          },
          {
            "name": "echo_latency_peak_rss_kb",
            "value": 10900,
            "unit": "KB"
          },
          {
            "name": "echo_throughput_us_per_msg",
            "value": 30.222,
            "unit": "µs/msg"
          },
          {
            "name": "echo_throughput_msgs_sec",
            "value": 33089,
            "unit": "msgs/sec (info only)"
          },
          {
            "name": "echo_throughput_peak_rss_kb",
            "value": 14048,
            "unit": "KB"
          },
          {
            "name": "sustained_load_rtt_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_total_msgs",
            "value": 174950,
            "unit": "msgs (info only)"
          },
          {
            "name": "sustained_load_peak_rss_kb",
            "value": 16220,
            "unit": "KB"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "joe@walnes.com",
            "name": "Joe Walnes",
            "username": "joewalnes"
          },
          "committer": {
            "email": "joe@walnes.com",
            "name": "Joe Walnes",
            "username": "joewalnes"
          },
          "distinct": true,
          "id": "fa6373a1be4001dce6ce8eb50b9c0e456384d29e",
          "message": "Drop FreeBSD, OpenBSD and Solaris release targets\n\nNobody used the published binaries for these, and the download links on the\nhomepage still pointed at v0.3.0. Releases now cover Linux (amd64/386/arm/\narm64), macOS (amd64) and Windows (amd64/386).\n\nThis is about shipped artifacts only. The source still compiles for all three\nwith a plain `go build`, verified, and their defaultPassEnv entries in\nconfig.go are left alone so building from source on those systems keeps the\nright CGI environment defaults.\n\nRemoved alongside: the BSD/Solaris download block and its inline FreeBSD and\nSolaris logos from the homepage, the OpenBSD logo asset, and the matching QA\nplan cases (BUILD-018/019/020, the FreeBSD/OpenBSD/Solaris sections of\n08-platform-unix.md, and the coverage lists in qa/plans/README.md).\n\nTwo dead things in release/Makefile went with them: UNAME_SYS and UNAME_ARCH\nwere computed but never referenced by any rule, and FLAGS_darwin_386 had no\nentry in PLATFORMS.\n\nAlso deletes six unused PNGs under website/icons/. Each icon is referenced as\nan SVG; the PNG siblings were unreferenced. The Noun Project license.txt files\nstay with their icons.\n\nCo-Authored-By: Claude Opus 5 <noreply@anthropic.com>",
          "timestamp": "2026-08-20T07:57:53-07:00",
          "tree_id": "9a4599e00539da99a8e39b74395b63fb020d8bbb",
          "url": "https://github.com/joewalnes/websocketd/commit/fa6373a1be4001dce6ce8eb50b9c0e456384d29e"
        },
        "date": 1787238097721,
        "tool": "customSmallerIsBetter",
        "benches": [
          {
            "name": "backpressure_msgs_echoed",
            "value": 149,
            "unit": "msgs (info only)"
          },
          {
            "name": "backpressure_delivery_ratio",
            "value": 0.0149,
            "unit": "ratio (info only)"
          },
          {
            "name": "backpressure_peak_rss_kb",
            "value": 13052,
            "unit": "KB"
          },
          {
            "name": "binary_10k_MB_sec",
            "value": 0.98,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_10k_peak_rss_kb",
            "value": 13584,
            "unit": "KB"
          },
          {
            "name": "binary_1k_MB_sec",
            "value": 0.1,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_1k_peak_rss_kb",
            "value": 13544,
            "unit": "KB"
          },
          {
            "name": "binary_64k_MB_sec",
            "value": 6.25,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_64k_peak_rss_kb",
            "value": 13636,
            "unit": "KB"
          },
          {
            "name": "connection_churn_avg_ms",
            "value": 1.625,
            "unit": "ms"
          },
          {
            "name": "connection_churn_conns_sec",
            "value": 615.4,
            "unit": "conn/sec (info only)"
          },
          {
            "name": "connection_churn_peak_rss_kb",
            "value": 10924,
            "unit": "KB"
          },
          {
            "name": "connection_storm_100_p95",
            "value": 72,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_avg",
            "value": 53.96,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_peak_rss_kb",
            "value": 8628,
            "unit": "KB"
          },
          {
            "name": "connection_storm_10_p95",
            "value": 9.55,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_avg",
            "value": 8.7,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_peak_rss_kb",
            "value": 10988,
            "unit": "KB"
          },
          {
            "name": "connection_storm_500_p95",
            "value": 346.05,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_avg",
            "value": 216.674,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_peak_rss_kb",
            "value": 8628,
            "unit": "KB"
          },
          {
            "name": "echo_latency_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_avg",
            "value": 0.13,
            "unit": "ms"
          },
          {
            "name": "echo_latency_peak_rss_kb",
            "value": 8852,
            "unit": "KB"
          },
          {
            "name": "echo_throughput_us_per_msg",
            "value": 26.233,
            "unit": "µs/msg"
          },
          {
            "name": "echo_throughput_msgs_sec",
            "value": 38119,
            "unit": "msgs/sec (info only)"
          },
          {
            "name": "echo_throughput_peak_rss_kb",
            "value": 15400,
            "unit": "KB"
          },
          {
            "name": "sustained_load_rtt_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_total_msgs",
            "value": 174950,
            "unit": "msgs (info only)"
          },
          {
            "name": "sustained_load_peak_rss_kb",
            "value": 16340,
            "unit": "KB"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "joe@walnes.com",
            "name": "Joe Walnes",
            "username": "joewalnes"
          },
          "committer": {
            "email": "joe@walnes.com",
            "name": "Joe Walnes",
            "username": "joewalnes"
          },
          "distinct": true,
          "id": "0a38c72ee298a2c6b438b0794b1dc95e1f317ef8",
          "message": "Point downloads at v0.4.1, build Apple Silicon, rename OS X to macOS\n\nThe homepage still offered v0.3.0 binaries, four years after v0.4.1 shipped.\nEvery download link now points at v0.4.1, verified to return 200.\n\nTwo links could not simply be renumbered:\n\n  - OS X 32-bit is gone. v0.4.1 ships no darwin_386, Go dropped the target,\n    and the last 32-bit-only Macs predate 2007.\n  - Linux ARM64 is added. v0.4.1 ships one and PLATFORMS already built it,\n    but the page never linked it.\n\nApple Silicon had no build at all: PLATFORMS covered darwin_amd64 only, so\nM-series Macs ran under Rosetta 2 — even though the QA plan has covered macOS\nARM64 as BUILD-015 all along. Added darwin_arm64 to the release Makefile and\nverified it compiles. v0.4.1 predates it, so the homepage cannot link an\nApple Silicon asset yet; a comment there marks where to add it once a release\nships one.\n\nAlso renamed OS X/OSX to macOS across the site, README and the bash example,\nand upgraded two links that only redirected: en.wikipedia.org to https, and\ngolang.org to its current home at go.dev. The twitter.com profile links are\nleft as-is; they still resolve and the handles are personal.\n\nCo-Authored-By: Claude Opus 5 <noreply@anthropic.com>",
          "timestamp": "2026-08-20T08:04:12-07:00",
          "tree_id": "241d2ae1d0019c8a5eedd0aa91b8fbc747911ebc",
          "url": "https://github.com/joewalnes/websocketd/commit/0a38c72ee298a2c6b438b0794b1dc95e1f317ef8"
        },
        "date": 1787238477594,
        "tool": "customSmallerIsBetter",
        "benches": [
          {
            "name": "backpressure_msgs_echoed",
            "value": 149,
            "unit": "msgs (info only)"
          },
          {
            "name": "backpressure_delivery_ratio",
            "value": 0.0149,
            "unit": "ratio (info only)"
          },
          {
            "name": "backpressure_peak_rss_kb",
            "value": 13040,
            "unit": "KB"
          },
          {
            "name": "binary_10k_MB_sec",
            "value": 0.98,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_10k_peak_rss_kb",
            "value": 13564,
            "unit": "KB"
          },
          {
            "name": "binary_1k_MB_sec",
            "value": 0.1,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_1k_peak_rss_kb",
            "value": 13520,
            "unit": "KB"
          },
          {
            "name": "binary_64k_MB_sec",
            "value": 6.25,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_64k_peak_rss_kb",
            "value": 13600,
            "unit": "KB"
          },
          {
            "name": "connection_churn_avg_ms",
            "value": 1.57,
            "unit": "ms"
          },
          {
            "name": "connection_churn_conns_sec",
            "value": 636.9,
            "unit": "conn/sec (info only)"
          },
          {
            "name": "connection_churn_peak_rss_kb",
            "value": 10940,
            "unit": "KB"
          },
          {
            "name": "connection_storm_100_p95",
            "value": 66,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_avg",
            "value": 46.46,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_peak_rss_kb",
            "value": 8632,
            "unit": "KB"
          },
          {
            "name": "connection_storm_10_p95",
            "value": 8.55,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_avg",
            "value": 6.8,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_peak_rss_kb",
            "value": 10984,
            "unit": "KB"
          },
          {
            "name": "connection_storm_500_p95",
            "value": 354,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_avg",
            "value": 225.01,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_peak_rss_kb",
            "value": 8632,
            "unit": "KB"
          },
          {
            "name": "echo_latency_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_avg",
            "value": 0.155,
            "unit": "ms"
          },
          {
            "name": "echo_latency_peak_rss_kb",
            "value": 8856,
            "unit": "KB"
          },
          {
            "name": "echo_throughput_us_per_msg",
            "value": 29.796,
            "unit": "µs/msg"
          },
          {
            "name": "echo_throughput_msgs_sec",
            "value": 33562,
            "unit": "msgs/sec (info only)"
          },
          {
            "name": "echo_throughput_peak_rss_kb",
            "value": 15600,
            "unit": "KB"
          },
          {
            "name": "sustained_load_rtt_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_total_msgs",
            "value": 174950,
            "unit": "msgs (info only)"
          },
          {
            "name": "sustained_load_peak_rss_kb",
            "value": 16208,
            "unit": "KB"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "joe@walnes.com",
            "name": "Joe Walnes",
            "username": "joewalnes"
          },
          "committer": {
            "email": "joe@walnes.com",
            "name": "Joe Walnes",
            "username": "joewalnes"
          },
          "distinct": false,
          "id": "c7b13e1a687d3dcc45a370ed5f4d4cc6be29a569",
          "message": "Strip client-supplied Proxy header (httpoxy, CVE-2016-5385)\n\nThe WebSocket environment builder turned every request header into an\nHTTP_<NAME> variable with no exclusion list, so a client-sent \"Proxy\"\nheader became HTTP_PROXY in the child process. Many HTTP clients honour\nthat variable, letting a remote caller redirect the backend's outbound\ntraffic through a proxy they control with a single request.\n\nDrop the Proxy header in createEnv, matching net/http/cgi (which already\nprotected the --cgidir path). Adds TestSEC013 as a regression test.\n\nCo-Authored-By: Claude Opus 4.8 <noreply@anthropic.com>\nClaude-Session: https://claude.ai/code/session_01AY1oW7PzRYtaHx2DPAeHNh",
          "timestamp": "2026-08-28T19:27:28-07:00",
          "tree_id": "3c500a4c144be3d474b9a456137101b59f56a42d",
          "url": "https://github.com/joewalnes/websocketd/commit/c7b13e1a687d3dcc45a370ed5f4d4cc6be29a569"
        },
        "date": 1787970703408,
        "tool": "customSmallerIsBetter",
        "benches": [
          {
            "name": "backpressure_msgs_echoed",
            "value": 149,
            "unit": "msgs (info only)"
          },
          {
            "name": "backpressure_delivery_ratio",
            "value": 0.0149,
            "unit": "ratio (info only)"
          },
          {
            "name": "backpressure_peak_rss_kb",
            "value": 13052,
            "unit": "KB"
          },
          {
            "name": "binary_10k_MB_sec",
            "value": 0.98,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_10k_peak_rss_kb",
            "value": 13580,
            "unit": "KB"
          },
          {
            "name": "binary_1k_MB_sec",
            "value": 0.1,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_1k_peak_rss_kb",
            "value": 13516,
            "unit": "KB"
          },
          {
            "name": "binary_64k_MB_sec",
            "value": 6.25,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_64k_peak_rss_kb",
            "value": 15716,
            "unit": "KB"
          },
          {
            "name": "connection_churn_avg_ms",
            "value": 1.625,
            "unit": "ms"
          },
          {
            "name": "connection_churn_conns_sec",
            "value": 615.4,
            "unit": "conn/sec (info only)"
          },
          {
            "name": "connection_churn_peak_rss_kb",
            "value": 10988,
            "unit": "KB"
          },
          {
            "name": "connection_storm_100_p95",
            "value": 67,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_avg",
            "value": 46.74,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_peak_rss_kb",
            "value": 8632,
            "unit": "KB"
          },
          {
            "name": "connection_storm_10_p95",
            "value": 8,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_avg",
            "value": 6.6,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_peak_rss_kb",
            "value": 11144,
            "unit": "KB"
          },
          {
            "name": "connection_storm_500_p95",
            "value": 310.05,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_avg",
            "value": 197.172,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_peak_rss_kb",
            "value": 8632,
            "unit": "KB"
          },
          {
            "name": "echo_latency_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_avg",
            "value": 0.13,
            "unit": "ms"
          },
          {
            "name": "echo_latency_peak_rss_kb",
            "value": 10904,
            "unit": "KB"
          },
          {
            "name": "echo_throughput_us_per_msg",
            "value": 26.358,
            "unit": "µs/msg"
          },
          {
            "name": "echo_throughput_msgs_sec",
            "value": 37939,
            "unit": "msgs/sec (info only)"
          },
          {
            "name": "echo_throughput_peak_rss_kb",
            "value": 15324,
            "unit": "KB"
          },
          {
            "name": "sustained_load_rtt_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_total_msgs",
            "value": 174951,
            "unit": "msgs (info only)"
          },
          {
            "name": "sustained_load_peak_rss_kb",
            "value": 16388,
            "unit": "KB"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "joe@walnes.com",
            "name": "Joe Walnes",
            "username": "joewalnes"
          },
          "committer": {
            "email": "joe@walnes.com",
            "name": "Joe Walnes",
            "username": "joewalnes"
          },
          "distinct": true,
          "id": "7a8683dc7f9778dc615945aaed2a8dc77290227b",
          "message": "Remove SECURITY_AUDIT.md\n\nThe audit has served its purpose: every finding is either fixed (with\nregression tests and commit references) or recorded as WONTFIX with\nrationale. Keeping a detailed vulnerability write-up - complete with\nreproduction recipes - in-tree hands a roadmap to anyone running an\nolder version. The disposition summary lives on in the DIARY entries\nand CHANGES; the full audit text remains recoverable from history\n(f6d4d52, c58ae74, 9752805) if it is ever needed again.",
          "timestamp": "2026-09-01T17:38:30-07:00",
          "tree_id": "1f28ed64360efead8514f8d919f62d219d2aa585",
          "url": "https://github.com/joewalnes/websocketd/commit/7a8683dc7f9778dc615945aaed2a8dc77290227b"
        },
        "date": 1788309835615,
        "tool": "customSmallerIsBetter",
        "benches": [
          {
            "name": "backpressure_msgs_echoed",
            "value": 149,
            "unit": "msgs (info only)"
          },
          {
            "name": "backpressure_delivery_ratio",
            "value": 0.0149,
            "unit": "ratio (info only)"
          },
          {
            "name": "backpressure_peak_rss_kb",
            "value": 13068,
            "unit": "KB"
          },
          {
            "name": "binary_10k_MB_sec",
            "value": 0.98,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_10k_peak_rss_kb",
            "value": 10988,
            "unit": "KB"
          },
          {
            "name": "binary_1k_MB_sec",
            "value": 0.1,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_1k_peak_rss_kb",
            "value": 8888,
            "unit": "KB"
          },
          {
            "name": "binary_64k_MB_sec",
            "value": 6.25,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_64k_peak_rss_kb",
            "value": 13040,
            "unit": "KB"
          },
          {
            "name": "connection_churn_avg_ms",
            "value": 1.545,
            "unit": "ms"
          },
          {
            "name": "connection_churn_conns_sec",
            "value": 647.2,
            "unit": "conn/sec (info only)"
          },
          {
            "name": "connection_churn_peak_rss_kb",
            "value": 11008,
            "unit": "KB"
          },
          {
            "name": "connection_storm_100_p95",
            "value": 65,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_avg",
            "value": 42.55,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_peak_rss_kb",
            "value": 8652,
            "unit": "KB"
          },
          {
            "name": "connection_storm_10_p95",
            "value": 9.55,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_avg",
            "value": 8,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_peak_rss_kb",
            "value": 10976,
            "unit": "KB"
          },
          {
            "name": "connection_storm_500_p95",
            "value": 313,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_avg",
            "value": 188.972,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_peak_rss_kb",
            "value": 8652,
            "unit": "KB"
          },
          {
            "name": "echo_latency_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_avg",
            "value": 0.148,
            "unit": "ms"
          },
          {
            "name": "echo_latency_peak_rss_kb",
            "value": 8880,
            "unit": "KB"
          },
          {
            "name": "echo_throughput_us_per_msg",
            "value": 30.101,
            "unit": "µs/msg"
          },
          {
            "name": "echo_throughput_msgs_sec",
            "value": 33222,
            "unit": "msgs/sec (info only)"
          },
          {
            "name": "echo_throughput_peak_rss_kb",
            "value": 14072,
            "unit": "KB"
          },
          {
            "name": "sustained_load_rtt_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_total_msgs",
            "value": 174950,
            "unit": "msgs (info only)"
          },
          {
            "name": "sustained_load_peak_rss_kb",
            "value": 16324,
            "unit": "KB"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "joe@walnes.com",
            "name": "Joe Walnes",
            "username": "joewalnes"
          },
          "committer": {
            "email": "joe@walnes.com",
            "name": "Joe Walnes",
            "username": "joewalnes"
          },
          "distinct": true,
          "id": "a9fa1f1da4a1b4edc1f61d9242addfc680837cdf",
          "message": "Rename examples/c# and examples/f# to csharp and fsharp\n\nA \"#\" starts the fragment in a URL, so every link to a file inside those\ndirectories truncated at the directory name. github.com/.../examples/c#/README.md\nreaches examples/ and drops the rest, and the same is true of any relative\nlink on the docs site or in a README.\n\nThe contents are unchanged, including the .sln and .cmd files, which refer\nto their projects by relative path and do not name the parent directory.\n\nThe reference page's language table and the CHANGES entry listing the\nexample directories are updated to match. DIARY.md keeps the old names\nwhere it records what was true at the time.\n\nCo-Authored-By: Claude Opus 5 <noreply@anthropic.com>",
          "timestamp": "2026-09-07T09:05:00-07:00",
          "tree_id": "03db194202b323704beeced75252cd349a810ffa",
          "url": "https://github.com/joewalnes/websocketd/commit/a9fa1f1da4a1b4edc1f61d9242addfc680837cdf"
        },
        "date": 1788798799120,
        "tool": "customSmallerIsBetter",
        "benches": [
          {
            "name": "backpressure_msgs_echoed",
            "value": 149,
            "unit": "msgs (info only)"
          },
          {
            "name": "backpressure_delivery_ratio",
            "value": 0.0149,
            "unit": "ratio (info only)"
          },
          {
            "name": "backpressure_peak_rss_kb",
            "value": 13008,
            "unit": "KB"
          },
          {
            "name": "binary_10k_MB_sec",
            "value": 0.98,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_10k_peak_rss_kb",
            "value": 10904,
            "unit": "KB"
          },
          {
            "name": "binary_1k_MB_sec",
            "value": 0.1,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_1k_peak_rss_kb",
            "value": 10856,
            "unit": "KB"
          },
          {
            "name": "binary_64k_MB_sec",
            "value": 6.25,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_64k_peak_rss_kb",
            "value": 10944,
            "unit": "KB"
          },
          {
            "name": "connection_churn_avg_ms",
            "value": 1.535,
            "unit": "ms"
          },
          {
            "name": "connection_churn_conns_sec",
            "value": 651.5,
            "unit": "conn/sec (info only)"
          },
          {
            "name": "connection_churn_peak_rss_kb",
            "value": 10888,
            "unit": "KB"
          },
          {
            "name": "connection_storm_100_p95",
            "value": 68,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_avg",
            "value": 42.1,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_peak_rss_kb",
            "value": 8520,
            "unit": "KB"
          },
          {
            "name": "connection_storm_10_p95",
            "value": 8.1,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_avg",
            "value": 6.3,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_peak_rss_kb",
            "value": 10940,
            "unit": "KB"
          },
          {
            "name": "connection_storm_500_p95",
            "value": 343.05,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_avg",
            "value": 233.81,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_peak_rss_kb",
            "value": 8520,
            "unit": "KB"
          },
          {
            "name": "echo_latency_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_avg",
            "value": 0.15,
            "unit": "ms"
          },
          {
            "name": "echo_latency_peak_rss_kb",
            "value": 10860,
            "unit": "KB"
          },
          {
            "name": "echo_throughput_us_per_msg",
            "value": 28.93,
            "unit": "µs/msg"
          },
          {
            "name": "echo_throughput_msgs_sec",
            "value": 34566,
            "unit": "msgs/sec (info only)"
          },
          {
            "name": "echo_throughput_peak_rss_kb",
            "value": 15648,
            "unit": "KB"
          },
          {
            "name": "sustained_load_rtt_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_total_msgs",
            "value": 174950,
            "unit": "msgs (info only)"
          },
          {
            "name": "sustained_load_peak_rss_kb",
            "value": 16268,
            "unit": "KB"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "joe@walnes.com",
            "name": "Joe Walnes",
            "username": "joewalnes"
          },
          "committer": {
            "email": "joe@walnes.com",
            "name": "Joe Walnes",
            "username": "joewalnes"
          },
          "distinct": false,
          "id": "edc19faef848a9a4d7b6ff0f4988cb2196c10637",
          "message": "Refresh homepage with the 10-second tutorial",
          "timestamp": "2026-11-08T19:38:14-08:00",
          "tree_id": "95903c60eaade70be99e371cc2174a6b4bfea8a8",
          "url": "https://github.com/joewalnes/websocketd/commit/edc19faef848a9a4d7b6ff0f4988cb2196c10637"
        },
        "date": 1794195842158,
        "tool": "customSmallerIsBetter",
        "benches": [
          {
            "name": "backpressure_msgs_echoed",
            "value": 147,
            "unit": "msgs (info only)"
          },
          {
            "name": "backpressure_delivery_ratio",
            "value": 0.0147,
            "unit": "ratio (info only)"
          },
          {
            "name": "backpressure_peak_rss_kb",
            "value": 9984,
            "unit": "KB"
          },
          {
            "name": "binary_10k_MB_sec",
            "value": 0.98,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_10k_peak_rss_kb",
            "value": 7076,
            "unit": "KB"
          },
          {
            "name": "binary_1k_MB_sec",
            "value": 0.1,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_1k_peak_rss_kb",
            "value": 7076,
            "unit": "KB"
          },
          {
            "name": "binary_64k_MB_sec",
            "value": 6.25,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_64k_peak_rss_kb",
            "value": 7080,
            "unit": "KB"
          },
          {
            "name": "connection_churn_avg_ms",
            "value": 2.225,
            "unit": "ms"
          },
          {
            "name": "connection_churn_conns_sec",
            "value": 449.4,
            "unit": "conn/sec (info only)"
          },
          {
            "name": "connection_churn_peak_rss_kb",
            "value": 12832,
            "unit": "KB"
          },
          {
            "name": "connection_storm_100_p95",
            "value": 89,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_avg",
            "value": 58.83,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_peak_rss_kb",
            "value": 7072,
            "unit": "KB"
          },
          {
            "name": "connection_storm_10_p95",
            "value": 12.55,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_avg",
            "value": 9.7,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_peak_rss_kb",
            "value": 7124,
            "unit": "KB"
          },
          {
            "name": "connection_storm_500_p95",
            "value": 428.05,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_avg",
            "value": 256.72,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_peak_rss_kb",
            "value": 23320,
            "unit": "KB"
          },
          {
            "name": "echo_latency_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_avg",
            "value": 0.063,
            "unit": "ms"
          },
          {
            "name": "echo_latency_peak_rss_kb",
            "value": 7124,
            "unit": "KB"
          },
          {
            "name": "echo_throughput_us_per_msg",
            "value": 15.004,
            "unit": "µs/msg"
          },
          {
            "name": "echo_throughput_msgs_sec",
            "value": 66650,
            "unit": "msgs/sec (info only)"
          },
          {
            "name": "echo_throughput_peak_rss_kb",
            "value": 13252,
            "unit": "KB"
          },
          {
            "name": "sustained_load_rtt_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_total_msgs",
            "value": 174950,
            "unit": "msgs (info only)"
          },
          {
            "name": "sustained_load_peak_rss_kb",
            "value": 15176,
            "unit": "KB"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "joe@walnes.com",
            "name": "Joe Walnes",
            "username": "joewalnes"
          },
          "committer": {
            "email": "joe@walnes.com",
            "name": "Joe Walnes",
            "username": "joewalnes"
          },
          "distinct": true,
          "id": "a7718e073f947c6d3e15539f47152cd43c878f94",
          "message": "CLAUDE.md: correct the single-sourcing rule and the structure list\n\nThe rule named --help as the single source of truth for flag text and\nforbade hand-writing a third copy. It has this backwards. tools/gendocs\nreads internal/cliflags, not help.go; docsdrift guards the man page and\nreference/cli-flags; and help.go is itself the hand-written copy, which\ncliflags.go openly tells you to maintain by hand. So the file the rule\nnamed as authoritative is the one unguarded duplicate, and an agent\nfollowing the rule would look in the wrong place.\n\nThe Structure list was stale in the other direction, naming seven entries\nwhile the rest of the document discusses docsite, website, qa/browser,\nqa/capture, qa/integration, tools/gendocs and docs-archive. It now lists\nwhat is actually there, and marks the two directories that carry their\nown go.mod, since that is what makes ./... from the root miss them.\n\nCo-Authored-By: Claude Opus 5 <noreply@anthropic.com>\nClaude-Session: https://claude.ai/code/session_01E29xoYyrkhxbhC9Xiz6uud",
          "timestamp": "2026-12-29T10:10:21-08:00",
          "tree_id": "bcf320809e7d09eae11c0ae5c2403935a62ef172",
          "url": "https://github.com/joewalnes/websocketd/commit/a7718e073f947c6d3e15539f47152cd43c878f94"
        },
        "date": 1798568127006,
        "tool": "customSmallerIsBetter",
        "benches": [
          {
            "name": "backpressure_msgs_echoed",
            "value": 147,
            "unit": "msgs (info only)"
          },
          {
            "name": "backpressure_delivery_ratio",
            "value": 0.0147,
            "unit": "ratio (info only)"
          },
          {
            "name": "backpressure_peak_rss_kb",
            "value": 9932,
            "unit": "KB"
          },
          {
            "name": "binary_10k_MB_sec",
            "value": 0.98,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_10k_peak_rss_kb",
            "value": 7064,
            "unit": "KB"
          },
          {
            "name": "binary_1k_MB_sec",
            "value": 0.1,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_1k_peak_rss_kb",
            "value": 7076,
            "unit": "KB"
          },
          {
            "name": "binary_64k_MB_sec",
            "value": 6.25,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_64k_peak_rss_kb",
            "value": 7068,
            "unit": "KB"
          },
          {
            "name": "connection_churn_avg_ms",
            "value": 1.985,
            "unit": "ms"
          },
          {
            "name": "connection_churn_conns_sec",
            "value": 503.8,
            "unit": "conn/sec (info only)"
          },
          {
            "name": "connection_churn_peak_rss_kb",
            "value": 7064,
            "unit": "KB"
          },
          {
            "name": "connection_storm_100_p95",
            "value": 78,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_avg",
            "value": 53.44,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_peak_rss_kb",
            "value": 7064,
            "unit": "KB"
          },
          {
            "name": "connection_storm_10_p95",
            "value": 9,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_avg",
            "value": 6.9,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_peak_rss_kb",
            "value": 7072,
            "unit": "KB"
          },
          {
            "name": "connection_storm_500_p95",
            "value": 432,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_avg",
            "value": 318.506,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_peak_rss_kb",
            "value": 35312,
            "unit": "KB"
          },
          {
            "name": "echo_latency_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_avg",
            "value": 0.056,
            "unit": "ms"
          },
          {
            "name": "echo_latency_peak_rss_kb",
            "value": 7112,
            "unit": "KB"
          },
          {
            "name": "echo_throughput_us_per_msg",
            "value": 12.923,
            "unit": "µs/msg"
          },
          {
            "name": "echo_throughput_msgs_sec",
            "value": 77384,
            "unit": "msgs/sec (info only)"
          },
          {
            "name": "echo_throughput_peak_rss_kb",
            "value": 13312,
            "unit": "KB"
          },
          {
            "name": "sustained_load_rtt_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_total_msgs",
            "value": 174950,
            "unit": "msgs (info only)"
          },
          {
            "name": "sustained_load_peak_rss_kb",
            "value": 15044,
            "unit": "KB"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "joe@walnes.com",
            "name": "Joe Walnes",
            "username": "joewalnes"
          },
          "committer": {
            "email": "joe@walnes.com",
            "name": "Joe Walnes",
            "username": "joewalnes"
          },
          "distinct": false,
          "id": "d2dab0bfec53c26369da97955be182188be97ef5",
          "message": "Close idle keep-alive connections after 120 seconds\n\nThe main servers set no IdleTimeout, so an idle HTTP connection was held\nfor as long as the client liked. All three are now built by newServer, which\nsets it alongside ReadHeaderTimeout. WebSockets are unaffected: net/http\nstops applying its timeouts once the connection is hijacked.\n\nCo-Authored-By: Claude Opus 5.6 <noreply@anthropic.com>",
          "timestamp": "2026-12-31T09:49:24-08:00",
          "tree_id": "3a9dfd2a4ec91d4cb271c3536631a7040af06d8e",
          "url": "https://github.com/joewalnes/websocketd/commit/d2dab0bfec53c26369da97955be182188be97ef5"
        },
        "date": 1798739898936,
        "tool": "customSmallerIsBetter",
        "benches": [
          {
            "name": "backpressure_msgs_echoed",
            "value": 147,
            "unit": "msgs (info only)"
          },
          {
            "name": "backpressure_delivery_ratio",
            "value": 0.0147,
            "unit": "ratio (info only)"
          },
          {
            "name": "backpressure_peak_rss_kb",
            "value": 11496,
            "unit": "KB"
          },
          {
            "name": "binary_10k_MB_sec",
            "value": 0.98,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_10k_peak_rss_kb",
            "value": 7160,
            "unit": "KB"
          },
          {
            "name": "binary_1k_MB_sec",
            "value": 0.1,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_1k_peak_rss_kb",
            "value": 7092,
            "unit": "KB"
          },
          {
            "name": "binary_64k_MB_sec",
            "value": 6.25,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_64k_peak_rss_kb",
            "value": 7108,
            "unit": "KB"
          },
          {
            "name": "connection_churn_avg_ms",
            "value": 3.13,
            "unit": "ms"
          },
          {
            "name": "connection_churn_conns_sec",
            "value": 319.5,
            "unit": "conn/sec (info only)"
          },
          {
            "name": "connection_churn_peak_rss_kb",
            "value": 12796,
            "unit": "KB"
          },
          {
            "name": "connection_storm_100_p95",
            "value": 117.05,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_avg",
            "value": 80.06,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_peak_rss_kb",
            "value": 7048,
            "unit": "KB"
          },
          {
            "name": "connection_storm_10_p95",
            "value": 16.1,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_avg",
            "value": 12.8,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_peak_rss_kb",
            "value": 7100,
            "unit": "KB"
          },
          {
            "name": "connection_storm_500_p95",
            "value": 626.25,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_avg",
            "value": 397.416,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_peak_rss_kb",
            "value": 31784,
            "unit": "KB"
          },
          {
            "name": "echo_latency_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_avg",
            "value": 0.153,
            "unit": "ms"
          },
          {
            "name": "echo_latency_peak_rss_kb",
            "value": 7104,
            "unit": "KB"
          },
          {
            "name": "echo_throughput_us_per_msg",
            "value": 35.826,
            "unit": "µs/msg"
          },
          {
            "name": "echo_throughput_msgs_sec",
            "value": 27913,
            "unit": "msgs/sec (info only)"
          },
          {
            "name": "echo_throughput_peak_rss_kb",
            "value": 13160,
            "unit": "KB"
          },
          {
            "name": "sustained_load_rtt_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_total_msgs",
            "value": 174951,
            "unit": "msgs (info only)"
          },
          {
            "name": "sustained_load_peak_rss_kb",
            "value": 15312,
            "unit": "KB"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "220977873+iskhakovzak@users.noreply.github.com",
            "name": "WS_ZR",
            "username": "iskhakovzak"
          },
          "committer": {
            "email": "noreply@github.com",
            "name": "GitHub",
            "username": "web-flow"
          },
          "distinct": true,
          "id": "c74b4d3c135b8ab24459adece93512a878b38e35",
          "message": "Log everything a program writes to stderr as it exits (#488)\n\ncmd.Wait closes the stderr pipe once the process has exited, so whatever\nrelayStderr had not read by then never reached the log. The pipe is now\nours and is closed after it has been read, or one second after the exit\nif a process that outlives the session still holds it.\n\nWith --passstderr, relayStderr also stopped at the first line after the\nclient had left. It now goes on logging without forwarding.\n\nCo-authored-by: Claude Opus 5.6 <noreply@anthropic.com>\nCo-authored-by: Joe Walnes <joe@walnes.com>",
          "timestamp": "2026-12-31T10:58:54-08:00",
          "tree_id": "5cab1d559e1bff6dea19896fa3aaa9903a5ec162",
          "url": "https://github.com/joewalnes/websocketd/commit/c74b4d3c135b8ab24459adece93512a878b38e35"
        },
        "date": 1798743756785,
        "tool": "customSmallerIsBetter",
        "benches": [
          {
            "name": "backpressure_msgs_echoed",
            "value": 146,
            "unit": "msgs (info only)"
          },
          {
            "name": "backpressure_delivery_ratio",
            "value": 0.0146,
            "unit": "ratio (info only)"
          },
          {
            "name": "backpressure_peak_rss_kb",
            "value": 11568,
            "unit": "KB"
          },
          {
            "name": "binary_10k_MB_sec",
            "value": 0.98,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_10k_peak_rss_kb",
            "value": 7124,
            "unit": "KB"
          },
          {
            "name": "binary_1k_MB_sec",
            "value": 0.1,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_1k_peak_rss_kb",
            "value": 7104,
            "unit": "KB"
          },
          {
            "name": "binary_64k_MB_sec",
            "value": 6.25,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_64k_peak_rss_kb",
            "value": 7048,
            "unit": "KB"
          },
          {
            "name": "connection_churn_avg_ms",
            "value": 3.005,
            "unit": "ms"
          },
          {
            "name": "connection_churn_conns_sec",
            "value": 332.8,
            "unit": "conn/sec (info only)"
          },
          {
            "name": "connection_churn_peak_rss_kb",
            "value": 12736,
            "unit": "KB"
          },
          {
            "name": "connection_storm_100_p95",
            "value": 107.05,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_avg",
            "value": 74.07,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_peak_rss_kb",
            "value": 7044,
            "unit": "KB"
          },
          {
            "name": "connection_storm_10_p95",
            "value": 14.55,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_avg",
            "value": 11.7,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_peak_rss_kb",
            "value": 7048,
            "unit": "KB"
          },
          {
            "name": "connection_storm_500_p95",
            "value": 543.05,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_avg",
            "value": 364.126,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_peak_rss_kb",
            "value": 30068,
            "unit": "KB"
          },
          {
            "name": "echo_latency_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_avg",
            "value": 0.102,
            "unit": "ms"
          },
          {
            "name": "echo_latency_peak_rss_kb",
            "value": 7048,
            "unit": "KB"
          },
          {
            "name": "echo_throughput_us_per_msg",
            "value": 20.411,
            "unit": "µs/msg"
          },
          {
            "name": "echo_throughput_msgs_sec",
            "value": 48993,
            "unit": "msgs/sec (info only)"
          },
          {
            "name": "echo_throughput_peak_rss_kb",
            "value": 13160,
            "unit": "KB"
          },
          {
            "name": "sustained_load_rtt_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_total_msgs",
            "value": 174950,
            "unit": "msgs (info only)"
          },
          {
            "name": "sustained_load_peak_rss_kb",
            "value": 15084,
            "unit": "KB"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "joe@walnes.com",
            "name": "Joe Walnes",
            "username": "joewalnes"
          },
          "committer": {
            "email": "joe@walnes.com",
            "name": "Joe Walnes",
            "username": "joewalnes"
          },
          "distinct": true,
          "id": "17e47b8c43edf48c4f943c34fff82b40efffb67d",
          "message": "Test --closems and --reverselookup\n\nNeither flag had an automated test. For --closems, a child that ignores\nSIGINT and SIGTERM must take longer to be killed with the flag, through the\nsame sequence of signals, and a child that exits when stdin closes must not be\ndelayed. For --reverselookup, REMOTE_HOST is compared with and without the\nflag, and the fallback to the address is covered.\n\nThe timings in the manual test plan for --closems were wrong and now match.\n\nCo-Authored-By: Claude Opus 5.6 <noreply@anthropic.com>",
          "timestamp": "2026-12-31T11:07:35-08:00",
          "tree_id": "aa220ecde93f9cab9da2a8bcbf910d0cc5e9f7a6",
          "url": "https://github.com/joewalnes/websocketd/commit/17e47b8c43edf48c4f943c34fff82b40efffb67d"
        },
        "date": 1798744278326,
        "tool": "customSmallerIsBetter",
        "benches": [
          {
            "name": "backpressure_msgs_echoed",
            "value": 146,
            "unit": "msgs (info only)"
          },
          {
            "name": "backpressure_delivery_ratio",
            "value": 0.0146,
            "unit": "ratio (info only)"
          },
          {
            "name": "backpressure_peak_rss_kb",
            "value": 11692,
            "unit": "KB"
          },
          {
            "name": "binary_10k_MB_sec",
            "value": 0.98,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_10k_peak_rss_kb",
            "value": 6996,
            "unit": "KB"
          },
          {
            "name": "binary_1k_MB_sec",
            "value": 0.1,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_1k_peak_rss_kb",
            "value": 7060,
            "unit": "KB"
          },
          {
            "name": "binary_64k_MB_sec",
            "value": 6.25,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_64k_peak_rss_kb",
            "value": 7096,
            "unit": "KB"
          },
          {
            "name": "connection_churn_avg_ms",
            "value": 3.3,
            "unit": "ms"
          },
          {
            "name": "connection_churn_conns_sec",
            "value": 303,
            "unit": "conn/sec (info only)"
          },
          {
            "name": "connection_churn_peak_rss_kb",
            "value": 12836,
            "unit": "KB"
          },
          {
            "name": "connection_storm_100_p95",
            "value": 89,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_avg",
            "value": 61.65,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_peak_rss_kb",
            "value": 7052,
            "unit": "KB"
          },
          {
            "name": "connection_storm_10_p95",
            "value": 16,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_avg",
            "value": 12.9,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_peak_rss_kb",
            "value": 7052,
            "unit": "KB"
          },
          {
            "name": "connection_storm_500_p95",
            "value": 636.05,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_avg",
            "value": 421.136,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_peak_rss_kb",
            "value": 30880,
            "unit": "KB"
          },
          {
            "name": "echo_latency_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_avg",
            "value": 0.128,
            "unit": "ms"
          },
          {
            "name": "echo_latency_peak_rss_kb",
            "value": 7052,
            "unit": "KB"
          },
          {
            "name": "echo_throughput_us_per_msg",
            "value": 26.512,
            "unit": "µs/msg"
          },
          {
            "name": "echo_throughput_msgs_sec",
            "value": 37718,
            "unit": "msgs/sec (info only)"
          },
          {
            "name": "echo_throughput_peak_rss_kb",
            "value": 13552,
            "unit": "KB"
          },
          {
            "name": "sustained_load_rtt_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_total_msgs",
            "value": 174950,
            "unit": "msgs (info only)"
          },
          {
            "name": "sustained_load_peak_rss_kb",
            "value": 15224,
            "unit": "KB"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "joe@walnes.com",
            "name": "Joe Walnes",
            "username": "joewalnes"
          },
          "committer": {
            "email": "noreply@github.com",
            "name": "GitHub",
            "username": "web-flow"
          },
          "distinct": true,
          "id": "a0efd69dfc62a373b793d8d3aad01a90206e90b3",
          "message": "Make the ignore-stdin test helper stay alive (#490)\n\nIt printed \"started\" and blocked on a bare select{}, which the Go runtime\nreports as a deadlock, so it exited at once. TestEDGE011 never noticed: it\naccepted a failed write, so it passed without ever testing a process that\nignores its input. It now requires the session to stay open and silent.\n\nThe helper, and \"hang\" with it, exits once websocketd is gone, because the\ntests kill the server without waiting for its sessions to end.\n\nCo-authored-by: Claude Opus 5.6 <noreply@anthropic.com>",
          "timestamp": "2026-12-31T11:21:07-08:00",
          "tree_id": "b286d5b50ef632e726894f42dd9692f478118223",
          "url": "https://github.com/joewalnes/websocketd/commit/a0efd69dfc62a373b793d8d3aad01a90206e90b3"
        },
        "date": 1798745091653,
        "tool": "customSmallerIsBetter",
        "benches": [
          {
            "name": "backpressure_msgs_echoed",
            "value": 146,
            "unit": "msgs (info only)"
          },
          {
            "name": "backpressure_delivery_ratio",
            "value": 0.0146,
            "unit": "ratio (info only)"
          },
          {
            "name": "backpressure_peak_rss_kb",
            "value": 11708,
            "unit": "KB"
          },
          {
            "name": "binary_10k_MB_sec",
            "value": 0.98,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_10k_peak_rss_kb",
            "value": 7036,
            "unit": "KB"
          },
          {
            "name": "binary_1k_MB_sec",
            "value": 0.1,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_1k_peak_rss_kb",
            "value": 7084,
            "unit": "KB"
          },
          {
            "name": "binary_64k_MB_sec",
            "value": 6.25,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_64k_peak_rss_kb",
            "value": 7060,
            "unit": "KB"
          },
          {
            "name": "connection_churn_avg_ms",
            "value": 2.805,
            "unit": "ms"
          },
          {
            "name": "connection_churn_conns_sec",
            "value": 356.5,
            "unit": "conn/sec (info only)"
          },
          {
            "name": "connection_churn_peak_rss_kb",
            "value": 12916,
            "unit": "KB"
          },
          {
            "name": "connection_storm_100_p95",
            "value": 106.05,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_avg",
            "value": 70.88,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_peak_rss_kb",
            "value": 7048,
            "unit": "KB"
          },
          {
            "name": "connection_storm_10_p95",
            "value": 14,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_avg",
            "value": 11.1,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_peak_rss_kb",
            "value": 7000,
            "unit": "KB"
          },
          {
            "name": "connection_storm_500_p95",
            "value": 508.05,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_avg",
            "value": 360.234,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_peak_rss_kb",
            "value": 35088,
            "unit": "KB"
          },
          {
            "name": "echo_latency_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_avg",
            "value": 0.108,
            "unit": "ms"
          },
          {
            "name": "echo_latency_peak_rss_kb",
            "value": 7052,
            "unit": "KB"
          },
          {
            "name": "echo_throughput_us_per_msg",
            "value": 22.006,
            "unit": "µs/msg"
          },
          {
            "name": "echo_throughput_msgs_sec",
            "value": 45442,
            "unit": "msgs/sec (info only)"
          },
          {
            "name": "echo_throughput_peak_rss_kb",
            "value": 13360,
            "unit": "KB"
          },
          {
            "name": "sustained_load_rtt_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_total_msgs",
            "value": 174950,
            "unit": "msgs (info only)"
          },
          {
            "name": "sustained_load_peak_rss_kb",
            "value": 15152,
            "unit": "KB"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "joe@walnes.com",
            "name": "Joe Walnes",
            "username": "joewalnes"
          },
          "committer": {
            "email": "noreply@github.com",
            "name": "GitHub",
            "username": "web-flow"
          },
          "distinct": true,
          "id": "5edc7af5b30e16057c1f9136d3a2ecd4464d7cfc",
          "message": "Move the agent instructions to AGENTS.md (#491)\n\n* Move the agent instructions to AGENTS.md\n\nCodex and most other agents read AGENTS.md, while Claude reads CLAUDE.md, so\nthe rules existed twice and the untracked copy had gone stale. AGENTS.md is\nnow the only copy and CLAUDE.md imports it.\n\nAlso track the Codex version of the foreman agent, with the path to its\nskill corrected.\n\nCo-Authored-By: Claude Opus 5.6 <noreply@anthropic.com>\n\n* Keep personal agent definitions out of the repo\n\nThe foreman agent only works with a skill in the maintainer's home directory,\nso it does nothing for other contributors.\n\nCo-Authored-By: Claude Opus 5.6 <noreply@anthropic.com>\n\n---------\n\nCo-authored-by: Claude Opus 5.6 <noreply@anthropic.com>",
          "timestamp": "2026-12-31T11:30:08-08:00",
          "tree_id": "e74f96e6749a684d2ae8e19e7fdcc4912d655bd4",
          "url": "https://github.com/joewalnes/websocketd/commit/5edc7af5b30e16057c1f9136d3a2ecd4464d7cfc"
        },
        "date": 1798745624066,
        "tool": "customSmallerIsBetter",
        "benches": [
          {
            "name": "backpressure_msgs_echoed",
            "value": 147,
            "unit": "msgs (info only)"
          },
          {
            "name": "backpressure_delivery_ratio",
            "value": 0.0147,
            "unit": "ratio (info only)"
          },
          {
            "name": "backpressure_peak_rss_kb",
            "value": 11560,
            "unit": "KB"
          },
          {
            "name": "binary_10k_MB_sec",
            "value": 0.98,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_10k_peak_rss_kb",
            "value": 7084,
            "unit": "KB"
          },
          {
            "name": "binary_1k_MB_sec",
            "value": 0.1,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_1k_peak_rss_kb",
            "value": 7004,
            "unit": "KB"
          },
          {
            "name": "binary_64k_MB_sec",
            "value": 6.25,
            "unit": "MB/s (info only)"
          },
          {
            "name": "binary_64k_peak_rss_kb",
            "value": 7084,
            "unit": "KB"
          },
          {
            "name": "connection_churn_avg_ms",
            "value": 2.035,
            "unit": "ms"
          },
          {
            "name": "connection_churn_conns_sec",
            "value": 491.4,
            "unit": "conn/sec (info only)"
          },
          {
            "name": "connection_churn_peak_rss_kb",
            "value": 7012,
            "unit": "KB"
          },
          {
            "name": "connection_storm_100_p95",
            "value": 83,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_avg",
            "value": 58.46,
            "unit": "ms"
          },
          {
            "name": "connection_storm_100_peak_rss_kb",
            "value": 7000,
            "unit": "KB"
          },
          {
            "name": "connection_storm_10_p95",
            "value": 10,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_avg",
            "value": 7.9,
            "unit": "ms"
          },
          {
            "name": "connection_storm_10_peak_rss_kb",
            "value": 7000,
            "unit": "KB"
          },
          {
            "name": "connection_storm_500_p95",
            "value": 434,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_avg",
            "value": 346.708,
            "unit": "ms"
          },
          {
            "name": "connection_storm_500_peak_rss_kb",
            "value": 31028,
            "unit": "KB"
          },
          {
            "name": "echo_latency_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "echo_latency_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "echo_latency_avg",
            "value": 0.089,
            "unit": "ms"
          },
          {
            "name": "echo_latency_peak_rss_kb",
            "value": 7000,
            "unit": "KB"
          },
          {
            "name": "echo_throughput_us_per_msg",
            "value": 14.953,
            "unit": "µs/msg"
          },
          {
            "name": "echo_throughput_msgs_sec",
            "value": 66878,
            "unit": "msgs/sec (info only)"
          },
          {
            "name": "echo_throughput_peak_rss_kb",
            "value": 13320,
            "unit": "KB"
          },
          {
            "name": "sustained_load_rtt_p50",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p95",
            "value": 1,
            "unit": "ms"
          },
          {
            "name": "sustained_load_rtt_p99",
            "value": 0,
            "unit": "ms"
          },
          {
            "name": "sustained_load_total_msgs",
            "value": 174950,
            "unit": "msgs (info only)"
          },
          {
            "name": "sustained_load_peak_rss_kb",
            "value": 14840,
            "unit": "KB"
          }
        ]
      }
    ]
  }
}