-- Layer 1 of docs/core-model.md (section 3): the document graph.
-- A rule of severity error is a predicate that holds where the rule is
-- kept, so that props.als can also ask for structures that break it.
module graph
open names

abstract sig Holder {}
sig DomainVersion extends Holder {
  node: one Node,
  n:    one Int,
  pin:  lone DomainVersion
}
abstract sig Plan extends Holder { team: one Team }
sig TopPlan extends Plan { pins: set DomainVersion }
sig Story   extends Plan { epic: one Plan }
one sig Reader { held: set DomainVersion }
sig BareRef { holder: one Plan, name: one DomainName }  -- a domain named without its team

fact graph { all disj a, b: DomainVersion | a.node != b.node or a.n != b.n }

fun planAbove[p: Holder]: set Plan { p.^epic }
fun rootPlan[p: Holder]: set TopPlan { p.*epic & TopPlan }
fun domainPath[h: Holder]: set DomainVersion {
  (h & DomainVersion).*pin + rootPlan[h].pins.*pin
}
fun newest[s: set DomainVersion]: set DomainVersion {
  { d: s | no e: s | e.node = d.node and e.n > d.n }
}
fun knowledge[h: Holder]: set Holder {
  h in DomainVersion implies domainPath[h] else newest[domainPath[h]] + planAbove[h] + h
}

pred parent_cycle_domain { no d: DomainVersion | d.node in d.^pin.node }
pred parent_cycle_plan { no p: Plan | p in p.^epic }
pred subdomain_name_mismatch { all d: DomainVersion | some d.pin implies d.pin.node.name in d.node.name.^up }

fun ancestor_versions_differ: set DomainVersion {
  { a: DomainVersion | some p: Plan, b: domainPath[p] |
      a in domainPath[p] and a.node = b.node and a.n != b.n }
}
fun parent_domain_newer: set DomainVersion {
  { d: DomainVersion | some e: Reader.held | e.node = d.pin.node and e.n > d.pin.n }
}
fun domain_needs_team: set BareRef {
  { r: BareRef | not lone { m: domainPath[r.holder].node | m.name = r.name } }
}
