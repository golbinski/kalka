---
kalka_kind: domain
kalka_domain: seastar.net.http
kalka_parent: seastar.net
---

# The HTTP server

A client sends requests on a connection, one after the other, and gets a reply for each.

```glossary
term request: What a client asks of the HTTP server: a method, an address, headers and perhaps a body
  form requests

term reply: What the server sends back for one request
  form replies

term body: The data after the headers of a request or a reply
  form bodies

term handler: The function of the application that makes the reply to a request
  form handlers
```

```invariants
invariant replies-in-order: The replies on a connection leave in the order of their requests
  why in HTTP/1.1 nothing else says which reply belongs to which request

invariant every-request-is-answered: Every request gets a reply, also when its handler fails

invariant body-before-the-next: The next request is read only after the body of the one before it, or the connection is closed
  why the rest of a body would be taken for a request

invariant one-length: A request that gives its length in two ways is refused
  why two servers in a row could read it differently, and an attacker could hide a request

invariant refused-when-too-large: A request with more headers or a longer body than allowed is refused

invariant few-replies-wait: At most ten replies of a connection wait to be sent
  why a client that does not read would fill the memory of the shard

invariant started-is-finished: When the server stops gently, a request it began to read still gets its reply
```

## Where this was checked

In Seastar's code and documentation of 31 December 2026:

- `replies-in-order`: [httpd.cc](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/src/http/httpd.cc#L75-L86)
- `every-request-is-answered`: [routes.cc](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/src/http/routes.cc#L103), [routes.cc](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/src/http/routes.cc#L82)
- `body-before-the-next`: [httpd.cc](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/src/http/httpd.cc#L295-L299)
- `one-length`: [httpd.cc](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/src/http/httpd.cc#L242-L245)
- `refused-when-too-large`: [httpd.cc](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/src/http/httpd.cc#L231-L237), [httpd.cc](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/src/http/httpd.cc#L251-L255)
- `few-replies-wait`: [httpd.hh](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/include/seastar/http/httpd.hh#L149)
- `started-is-finished`: [httpd.cc](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/src/http/httpd.cc#L376-L389)
