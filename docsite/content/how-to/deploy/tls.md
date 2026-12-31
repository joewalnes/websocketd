---
title: "Serve over wss://"
weight: 70
description: "Terminate TLS in websocketd with --ssl, require client certificates with --sslca, or terminate at a proxy and keep the origin policy working."
---

Pass `--ssl` with a certificate and a key, and websocketd serves `wss://`
instead of `ws://`:

```sh
websocketd --port=443 --ssl --url=https://example.com \
    --sslcert=/etc/ssl/certs/example.com.crt \
    --sslkey=/etc/ssl/private/example.com.key \
    /opt/myapp/myscript.sh
```

Clients connect to `wss://example.com/`. All three flags go together: give
all of them or none. `--sslcert` and `--sslkey` without `--ssl` are rejected
at startup.

The certificate file must contain the server certificate followed by any
intermediates, in PEM form. Browsers reject a chain they cannot complete.

websocketd negotiates TLS 1.2 at the lowest. A client that offers nothing
above TLS 1.1 fails the handshake.

## Requiring client certificates

`--sslca` names a CA certificate file, and clients must then present a
certificate that CA signed:

```sh
websocketd --port=443 --ssl --url=https://example.com \
    --sslcert=/etc/ssl/certs/example.com.crt \
    --sslkey=/etc/ssl/private/example.com.key \
    --sslca=/etc/ssl/certs/client-ca.crt \
    /opt/myapp/myscript.sh
```

Every connection is now verified against that CA, and an unverified client is
refused during the handshake, before any HTTP request exists.

**`--sslca` requires `--ssl`.** Drop `--ssl` from that command and
websocketd refuses to start, exiting with code 1 and a message naming
`--sslca` and `--ssl` on stderr, because mutual TLS has no handshake to
verify a client certificate in without a TLS listener.

The file `--sslca` points at holds the CA certificates in PEM form. If it
contains no parseable certificate, websocketd fails to start rather than
starting without verification.

## Terminating TLS at a proxy instead

Most deployments do this. The proxy holds the certificate on 443, and
websocketd runs plain on loopback behind it:

```sh
websocketd --port=8080 --address=127.0.0.1 --url=https://example.com /opt/myapp/myscript.sh
```

You get certificate renewal, HTTP/2 to the browser, and one place to manage
TLS for every service on the host. See [nginx](/how-to/deploy/nginx/),
[Apache](/how-to/deploy/apache/) and [HAProxy](/how-to/deploy/haproxy/) for
the proxy side.

### Why `--url` is needed

websocketd accepts a WebSocket only from its own pages, and it works out its
own address from the request. Behind a proxy that ends TLS, that goes wrong:

- The browser is on `https://example.com`, and says so in `Origin`.
- websocketd was reached over plain HTTP, so it takes itself to be
  `http://example.com`, or `http://127.0.0.1:8080` if the proxy rewrites
  `Host`.

The two differ, and the upgrade gets `403 Forbidden`. `--url` settles it: pages
from `https://example.com` are the server's own, and `example.com` is a name it
answers to. It makes no difference what `Host` the proxy forwards.

If the pages that connect come from somewhere else, add their origin with
`--origin`. It replaces the default, so list `https://example.com` as well if
pages there connect:

```sh
websocketd --port=8080 --address=127.0.0.1 --url=https://example.com \
    --origin=https://app.example.net,https://example.com /opt/myapp/myscript.sh
```

An entry stays strict about scheme, host and port: `https://example.com` with no
port matches only port 443.

## Redirecting plain HTTP

`--redirport` opens a second, plain-HTTP port that answers every request with
a permanent redirect to the canonical address:

```sh
websocketd --port=443 --ssl --url=https://example.com --sslcert=... --sslkey=... --redirport=80 /opt/myapp/myscript.sh
```

A browser sent to `http://example.com/` is redirected to
`https://example.com/`. It is only useful when websocketd itself terminates
TLS; a proxy in front already handles this.

## Next

- [The exposure checklist](/how-to/deploy/public-internet/) before this goes
  on a public address.
- [The security model](/understanding/security-model/) for what the
  origin policy protects and what it does not.
- [Add authentication](/how-to/patterns/add-auth/), which TLS does not
  give you.
- [CLI flags](/reference/cli-flags/) for the exact form of each flag above.
