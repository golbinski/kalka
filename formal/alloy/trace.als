-- Layer 3 of docs/core-model.md (section 5): traces. Nothing here can
-- read `requires`, `ensures`, `ends` or `changes`: contracts.als declares them.
--
-- Each divergence takes the links between live steps as an argument, `r`,
-- where the document writes R, so that props.als can compare the links
-- with one more or one fewer.
module trace
open items

sig Lane {}
sig Block { holder: one Holder, lanes: seq Lane }
abstract sig Change {}
one sig new, modified, removed extends Change {}
sig Step {
  block: one Block, lane: lone Lane, id: one Id,
  next, back, realizes: set Step,
  reachesGoal: set Goal,
  guards: set Invariant,
  change: lone Change,
  ref: lone Text, why: lone Text,
  labelled: set Step
}

fact trace {
  all s: Step {
    (s.next + s.back + s.realizes).block in s.block
    s.lane in s.block.lanes.elems
    s.labelled in s.next + s.back
  }
}

fun stepsOf[b: Block]: set Step { { s: Step | s.block = b } }
fun live: set Step { { s: Step | s.change != removed } }
fun prec: Step -> Step { ^(Step <: next) }
fun first[s: Step]: lone Lane { s.block.lanes.first }
fun last[s: Step]: lone Lane { s.block.lanes.last }
-- The lanes below a step's own, in its block.
fun lower: Step -> Lane {
  { s: Step, l: Lane | l in (s.block.lanes).(s.lane).^(fun/next).(s.block.lanes) }
}

pred too_many_lanes { all b: Block | #b.lanes >= 1 and #b.lanes <= 5 }
pred lane_name_invalid { all b: Block | no disj i, j: b.lanes.inds | b.lanes[i] = b.lanes[j] }
pred step_before_lane { all s: Step | one s.lane }
pred no_steps { all b: Block | some stepsOf[b] }
pred too_many_steps { all b: Block | #stepsOf[b] <= 40 }
pred name_used_twice_step { no disj s, t: Step | s.block = t.block and s.id = t.id }
pred edge_across_lanes { all s: Step | (s.next + s.back).lane in s.lane }
pred next_to_itself { no s: Step | s in s.next }
pred next_cycle { no s: Step | s in s.^next }
pred back_goes_forward { all s: Step | s.back in s + { b: Step | s in b.prec } }
pred realizes_not_above {
  all s: Step {
    all m: s.realizes | s.lane in m.lower
    some s.reachesGoal implies s.lane = first[s]
  }
}
-- unknown_goal and unknown_invariant for what a step names.
pred unknown_goal_step { all s: Step | s.reachesGoal.holder in s.block.holder + planAbove[s.block.holder] }
pred unknown_invariant { all s: Step | s.guards in visibleInvariants[s.block.holder] }

fun lane_empty: Block -> Lane { { b: Block, l: b.lanes.elems | no lane.l & block.b } }
fun flow: Step -> Step { (Step <: next) + back }
fun lane_disconnected: Block -> Lane {
  { b: Block, l: Lane | some x, y: live & lane.l & block.b | y not in x.*(flow + ~flow) }
}
fun many_steps: set Block { { b: Block | #stepsOf[b] > 20 } }
fun step_without_why: set Step { { s: live | s.lane != first[s] and no s.realizes & live and no s.why } }
fun next_unlabelled: set Step { { s: Step | not lone s.next and some s.next & s.labelled and s.next not in s.labelled } }
fun realizes_redundant[r: Step -> Step]: Step -> Step { { s, m: Step | m in s.r and some k: s.r - m | m in k.^r } }
fun back_unlabelled: Step -> Step { back - labelled }

pred traced[h: Holder] { some h.~(Block <: holder) }
fun goal_unclaimed: set Goal {
  { g: Goal | no (Goal <: realizes).g and no live & reachesGoal.g
      and (traced[g.holder] or some b: epic.(g.holder) | traced[b] or some b) }
}
fun invariant_unguarded: set Invariant {
  { i: Invariant | traced[i.holder] and no live & guards.i & block.(Block <: holder).(i.holder) }
}
fun ref_in_domain: set Step { { s: Step | s.block.holder in DomainVersion and some s.ref } }

-- 5.2. The links between live steps.
fun R: Step -> Step { live <: (Step <: realizes) :> live }
fun up[r: Step -> Step, n: Step, u: Lane]: set Step { n.r & lane.u }
fun real[r: Step -> Step, m: Step, l: Lane]: set Step { r.m & lane.l }

fun implementation_only[r: Step -> Step]: set Step { { n: live | n.lane != first[n] and no n.r } }
fun unrealized[r: Step -> Step]: set Step { { m: live | m.lane != last[m] and no r.m } }
fun merged[r: Step -> Step]: Step -> Lane {
  { n: live, u: Lane | not lone up[r, n, u] }
}
fun expanded[r: Step -> Step]: Step -> Lane {
  { m: live, l: m.lower | not lone real[r, m, l] }
}
fun scattered[r: Step -> Step]: Step -> Lane {
  { m: live, l: m.lower | let q = real[r, m, l] | not lone q and
      some x: live - q | x.lane = l and some x.r and
        some r1, r2: q | x in r1.prec and r2 in x.prec }
}
fun inverted[r: Step -> Step]: Step -> Step -> Lane {
  { a, b: live, l: a.lower | a.lane = b.lane and b in a.prec and
      (some rb: real[r, b, l], ra: real[r, a, l] - rb | ra in rb.prec) and
      no ra: real[r, a, l], rb: real[r, b, l] - ra | rb in ra.prec }
}
fun reordered[r: Step -> Step]: Step -> Step -> Lane {
  let inv = inverted[r] |
    { a, b: live, l: Lane | a->b->l in inv and
        no c: live & lane.(a.lane) | c in a.prec and b in c.prec and
          (a->c->l in inv or c->b->l in inv) }
}
fun skipped[r: Step -> Step]: Step -> Lane {
  { m: live, k: m.lower | k != last[m] and
      some n: r.m | n.lane in lowerThan[m.block, k] and
        no s: live & lane.k | s in n.^r and m in s.^r }
}
fun lowerThan[b: Block, k: Lane]: set Lane { (b.lanes).k.^(fun/next).(b.lanes) }
