---
kalka_kind: blueprint
kalka_parent: certificates
repo: caddyserver/certmagic
base_sha: fa33bb9d6ec47270b087859c1fef29fda52814cf
---

# Replace a certificate that does not match its key

If CertMagic is stopped while it saves, storage can hold the new private key and the old certificate. Loading them fails. Obtaining a new certificate does nothing, because all the files are there. So the site stays without a certificate until someone deletes the files.

Certificate authorities limit how many certificates they issue, so one that works must not be obtained again.

## Goals

```goals
goal G1: A site with a broken pair in storage gets a new certificate by itself
goal G2: A certificate that works is never obtained again
```

## Plan

```trace
lane code

step C1: Load the certificate and the private key from storage
  ref gh:config.go#L516-L521
  next C2: they belong together
  next C3: nothing stored, or no match
  change modified
step C2: Serve the site with them
  realizes G2
step C3: Look again whether storage has a certificate and a private key that belong together
  ref gh:config.go#L700-L708
  why another server may have saved a new pair in the meantime
  next C2: it has
  next C4: it has not
  change modified
step C4: Obtain a certificate
  ensures issued: there is a new certificate and the private key that belongs to it
  realizes G1
  next C5
step C5: Save the private key, then the certificate, then the metadata
  changes certificate
  changes private key
  ref gh:crypto.go#L141-L161
  requires issued
  guards certificates#I1
  next C2
```
