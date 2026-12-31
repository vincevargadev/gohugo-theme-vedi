---
title: "How HTTPS Works: A TLS Handshake in Plain English"
date: 2026-08-11
description: "What the padlock in your browser actually means, how a certificate proves a server's identity, and how TLS 1.3 sets up an encrypted connection."
tags:
  - tls
  - https
  - networking
  - mermaid
  - diagrams
  - callouts
mermaid: true
---

This page is AI-generated fake content for theme demonstration purposes.

HTTPS is simply HTTP sent inside a TLS connection. Before your browser sends a
password, a cookie, or even the first request for a web page, it and the server
run a short conversation called the TLS handshake. The handshake agrees on
encryption keys and checks that the server really is who it claims to be.

<!--more-->

TLS stands for Transport Layer Security; it is the successor to SSL, though
people still say "SSL certificate" out of habit. The details changed quite a
bit between versions, and modern sites use TLS 1.3. The ideas, however, are
easy to follow without reading a standards document.

## Three goals

TLS is designed to provide three things:

- **Confidentiality:** anyone listening on the network sees ciphertext, not
  your passwords, messages, or page contents.
- **Integrity:** if someone changes data in transit, the receiver can detect it.
- **Authentication:** your browser confirms it is talking to the domain in the
  address bar, not an impostor.

Encryption alone is not enough. If you encrypt a conversation with an attacker
who is pretending to be your bank, you have a private conversation with the
wrong person. That is why the certificate step matters.

## The certificate: a signed introduction

A TLS certificate is a small signed document. It contains the domain name, a
public key, validity dates, and the digital signature of a Certificate
Authority (CA) that issued it. Your browser and operating system ship with a
list of trusted root CAs.

When a server presents its certificate during the handshake, the browser
checks that:

1. every signature in the certificate chain leads back to a trusted root CA;
2. the certificate is valid for the hostname in the address bar;
3. the current date is within the certificate's validity period.

The server also has to prove it actually possesses the private key that matches
the certificate's public key, which it does by signing data from the handshake.
If all of that checks out, the browser knows that the server controls the
domain's certificate.

{{< callout note >}}
The padlock does not mean the site is honest or safe. It means the connection
is encrypted and the domain was verified.
{{< /callout >}}

Certificates used to cost money and required manual renewal. Today Let's
Encrypt and other CAs issue them for free through the ACME protocol, and web
servers such as Caddy and nginx can request and renew them automatically.

## The TLS 1.3 handshake

Here is the shape of a typical TLS 1.3 handshake for a new connection:

```mermaid
sequenceDiagram
    autonumber
    participant B as Browser
    participant S as Server
    Note over B,S: The server's certificate was signed earlier by a trusted CA
    B->>S: ClientHello with TLS versions, cipher suites, and key share
    S->>B: ServerHello with chosen cipher suite and key share
    S->>B: Certificate, CertificateVerify, and Finished
    Note over B,S: Both sides derive the same session keys
    B->>S: Finished
    B->>S: HTTP request, encrypted with the session key
    S->>B: HTTP response, encrypted with the session key
```

Walking through it:

1. **ClientHello.** The browser lists the TLS versions and cipher suites it
   supports, sends a public key share for a Diffie–Hellman exchange, and
   includes the hostname it wants to reach (the SNI extension).
2. **ServerHello.** The server picks the parameters and sends its own key
   share. Both sides can now combine their private key with the other side's
   public share to derive the same shared secret. That secret never travels
   across the network.
3. **Certificate and proof.** The server sends its certificate, a signature
   over the handshake transcript made with the certificate's private key, and a
   `Finished` message that authenticates the whole exchange.
4. **Client verification and Finished.** The browser verifies the certificate
   chain, hostname, signature, and transcript hash. If everything matches, it
   sends its own `Finished` message.
5. **Application data.** Both sides derive symmetric session keys and use an
   authenticated encryption mode such as AES-GCM or ChaCha20-Poly1305 to protect
   HTTP requests and responses. Symmetric encryption is much faster than
   public-key cryptography, which is why it handles the bulk of the traffic.

TLS 1.3 made this fast by shortening the handshake to one round trip. Resumed
connections can sometimes send application data on the first flight using 0-RTT
data, at the cost of weaker replay protection. Older versions such as TLS 1.2
needed more round trips and allowed older algorithms that TLS 1.3 removed.

The certificate is used to authenticate the key exchange, not to encrypt your
whole browsing session. The actual web traffic is protected by the temporary
symmetric keys created during the handshake.

## What HTTPS does not protect

It is just as useful to know what the padlock does not promise:

- **It does not prove good intentions.** Phishing sites can obtain valid
  certificates too. The padlock means the connection to that domain is
  encrypted, not that the owner is trustworthy.
- **It does not hide the destination from every observer.** A passive observer
  can usually see which IP address you connected to and, without Encrypted
  Client Hello (ECH), the hostname in the TLS handshake's SNI field. DNS queries
  can also reveal the hostname unless you use encrypted DNS. The contents of
  your requests and responses are protected.
- **It does not protect data after the server receives it.** If the server is
  compromised or logs your password, TLS cannot help.
- **It does not protect your device.** Malware or a malicious browser extension
  can read data before it ever reaches TLS.

So the padlock is best read as a receipt: your browser checked a certificate,
agreed on a key with the server, and is now encrypting the conversation
between them. That is a modest promise compared with "this site is safe", but
it is an enormously useful one.
