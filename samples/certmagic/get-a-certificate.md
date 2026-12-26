---
kalka_kind: blueprint
kalka_parent: certificates
repo: caddyserver/certmagic
base_sha: fa33bb9d6ec47270b087859c1fef29fda52814cf
---

# How a site gets its certificate

How CertMagic found or obtained a certificate at start, as the code was before 22 December 2026.

```goals
goal G1: The site is served with a valid certificate, and nobody has to do anything
```

```trace
lane code

step C1: Load the certificate and the private key from storage
  ref gh:config.go#L516-L521
  next C2: they belong together
  next C3: nothing is stored
  next C5: they do not belong together
step C2: Serve the site with them
  realizes G1
step C3: Obtain a certificate, unless all its files are in storage
  ref gh:config.go#L700-L708
  ensures issued: there is a new certificate and the private key that belongs to it
  next C4
step C4: Save the private key, then the certificate, then the metadata
  changes certificate
  changes private key
  ref gh:crypto.go#L141-L161
  requires issued
  guards certificates#I1
  next C2
step C5: Report the error
  ref gh:config.go#L519-L521
```
