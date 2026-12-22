-- Layer 0 of docs/core-model.md (section 2): names.
module names

sig Team, Text {}
sig Word {}
sig Id { word: one Word }                   -- the id read without case
sig DomainName { up: lone DomainName }      -- the name with its last segment dropped
sig Node { team: one Team, name: one DomainName }

fact names {
  no n: DomainName | n in n.^up
  all disj a, b: Node | a.team != b.team or a.name != b.name
}
