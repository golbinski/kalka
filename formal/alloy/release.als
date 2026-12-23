-- The release chain of one document in one team: docs/release-model.md.
module release
open util/ordering[Ver] as vo

sig Ver {}                                  -- the first one is version 0, "before any"
sig Member, Text {}
abstract sig Base { owner: one Member }     -- what a release can be made on, and who releases on it
sig Anchor extends Base { cut: one Ver }    -- a reassignment, or an accepted transfer
sig Release extends Base { v: one Ver, by: one Member, text: one Text, on: lone Base }
sig Deletion in Release {}

fact entries {
  no v.first
  no b: Base | b in b.^on                   -- a release names what is there already
}

-- What one member knows: the releases held and the anchors that count.
sig World { held: set Release, anchors: set Anchor, counts: set Release }

fun at[w: World, x: Ver]: set Anchor { w.anchors & cut.x }
fun standing[w: World, x: Ver]: set Base { some at[w, x] => at[w, x] else w.counts & v.x }
pred ended[w: World, x: Ver] { some d: w.counts & Deletion | lt[d.v, x] }

pred candidate[w: World, r: Release] {
  r in w.held and not ended[w, r.v]
  (r.v.prev = first and no at[w, first])
    => (no r.on and r.by = r.owner)
    else (some r.on and r.on in standing[w, r.v.prev] and r.by = r.on.owner)
}
pred same[r, s: Release] { r.text = s.text and r.owner = s.owner and (r in Deletion iff s in Deletion) }
pred disputedAt[w: World, x: Ver] {
  some r, s: w.held & v.x | candidate[w, r] and candidate[w, s] and not same[r, s]
}

fact chain {
  all w: World {
    w.counts = { r: w.held | candidate[w, r] and not disputedAt[w, r.v] }
    all disj a, b: w.anchors | a.cut != b.cut      -- docs/teamlog.md, rule 8
  }
}

fun latest[w: World]: set Release { { r: w.counts | no s: w.counts | gt[s.v, r.v] } }
fun settled[w: World]: one Ver { max[w.counts.v + w.anchors.cut + first] }
fun last[w: World]: lone Anchor { { a: w.anchors | not ended[w, a.cut.next] and no b: w.anchors | gt[b.cut, a.cut] and not ended[w, b.cut.next] } }
pred disputed[w: World] { some x: Ver | disputedAt[w, x] and (no last[w] or lt[last[w].cut, x]) }
pred deleted[w: World] { some latest[w] & Deletion }
fun pending[w: World]: lone Anchor {
  { a: last[w] | not disputed[w] and no w.counts & v.(a.cut.next) }
}
fun next[w: World]: set Base {              -- what the next release is made on
  { b: Base | not disputed[w] and not deleted[w] and
      (some pending[w] => b = pending[w] else b in latest[w]) }
}

-- Steps a member can take, from what they know.
pred makes[w, u: World, r: Release] {
  r not in w.held and no on.r & w.held       -- it is new
  u.held = w.held + r and u.anchors = w.anchors
  r.on in next[w] and some r.on and r.by = r.on.owner
  r.v = (r.on in Anchor => r.on.cut else r.on.v).next
}
pred reassigns[w, u: World, a: Anchor] {
  a not in w.anchors
  not deleted[w] and some w.counts + w.anchors
  a.cut = settled[w]
  u.held = w.held and u.anchors = w.anchors - at[w, a.cut] + a
  no on.a & w.held                          -- nothing was released on it before
}

check R1_one_text {
  all w: World, r, s: w.counts | r.v = s.v implies same[r, s]
} for 5 but 1 World expect 0

check R2_release_counts {
  all disj w, u: World, r: Release | makes[w, u, r] implies
    r in latest[u] and w.counts in u.counts and not disputed[u]
} for 5 but 2 World expect 0
run R2_example { some disj w, u: World, r: Release | makes[w, u, r] and r.on in Anchor and some r.(on.cut) - first } for 4 but 2 World expect 1

check R3_reassignment_decides {
  all disj w, u: World, a: Anchor | reassigns[w, u, a] implies
    next[u] = a and u.counts = w.counts
} for 5 but 2 World expect 0
run R3_example { some disj w, u: World, a: Anchor | reassigns[w, u, a] and disputed[w] and some w.counts } for 4 but 2 World expect 1

-- Entries that arrive void nothing, but by a dispute or a deletion.
check R4_arrivals {
  all disj w, u: World | w.held in u.held and w.anchors = u.anchors and some w.counts - u.counts implies
    (some x: Ver | disputedAt[u, x] and not disputedAt[w, x]) or some (u.counts - w.counts) & Deletion
} for 5 but 2 World expect 0

-- A release that was void counts again when the anchor that voided it falls.
run R5_counts_again {
  some disj w, u: World, r: Release | r in u.counts - w.counts and r in w.held and u.held = w.held and u.anchors in w.anchors
} for 4 but 2 World expect 1

-- The last anchor decides, whatever stands below it, but a deletion.
check R6_last_anchor_decides {
  all w: World, a: w.anchors | (no b: w.anchors | gt[b.cut, a.cut]) and some a.cut.next implies
    a in pending[w] or some w.counts & v.(a.cut.next) or disputed[w] or ended[w, a.cut.next]
} for 5 but 1 World expect 0
run R6_overruled_by_deletion {              -- section 5 of the document
  some w: World, a: w.anchors, d: w.counts & Deletion | gte[a.cut, d.v]
} for 4 but 1 World expect 1
