---
kalka_kind: domain
kalka_domain: certificates
---

# Certificates in CertMagic

CertMagic gives a website the certificate it needs for HTTPS, stores it, and renews it before it expires. The Caddy web server uses it.

```glossary
term certificate: The document that proves to a browser which site it talks to
  form certificates
term private key: The secret that belongs to exactly one certificate
  form private keys
term storage: Where certificates and private keys are kept, often shared by several servers
```

```invariants
invariant I1: The stored certificate and the stored private key belong together
  why a site cannot be served with a pair that does not match
```
