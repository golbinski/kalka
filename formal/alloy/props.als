-- The properties of docs/core-model.md, section 8, as commands. Each
-- command states its scope and, with `expect`, the answer: 1 where an
-- instance must exist, 0 where none may. `make formal` runs them all.
module props
open contracts

-- The rules of severity error, as things, so that a command can say which
-- ones a structure breaks. T008 is only a count and is left out.
abstract sig Rule {}
one sig rD002, rD003, rP003, rG001, rD006, rP008, rP009, rP011, rA004, rA005, rT001, rT002, rT005, rT006, rT009, rT015, rT016, rT017, rT018, rT020, rI003, rS018 extends Rule {}
fun broken: set Rule {
  { r: rD002 | not (D002) } +
  { r: rD003 | not (D003) } +
  { r: rP003 | not (P003) } +
  { r: rG001 | not (G001) } +
  { r: rD006 | not (D006) } +
  { r: rP008 | not (P008 and P008step) } +
  { r: rP009 | not (P009) } +
  { r: rP011 | not (P011) } +
  { r: rA004 | not (A004) } +
  { r: rA005 | not (A005) } +
  { r: rT001 | not (T001) } +
  { r: rT002 | not (T002) } +
  { r: rT005 | not (T005) } +
  { r: rT006 | not (T006) } +
  { r: rT009 | not (T009) } +
  { r: rT015 | not (T015) } +
  { r: rT016 | not (T016) } +
  { r: rT017 | not (T017) } +
  { r: rT018 | not (T018) } +
  { r: rT020 | not (T020) } +
  { r: rI003 | not (I003) } +
  { r: rS018 | not (S018) }
}
pred valid { no broken }
-- No warning and no note. T007, more than 20 steps, is left out: the
-- scopes below hold fewer, and 20 is past what their numbers reach.
pred quiet {
  no D004 and no D005 and no D010 and no G005 and no G006 and no D007 and no D008 and no D009
  no A006 and no P010 and no I004 and no D011
  no T003 and no T004 and no T012 and no T019 and no T021[R] and no T024
  no T027 and no T028 and no T029
}
pred noDivergence {
  no implementation_only[R] and no unrealized[R] and no merged[R] and no expanded[R]
  no scattered[R] and no reordered[R] and no skipped[R]
  no unestablished and no dropped[R] and no unguarded_change and no partly_reached
}

---- K5: every rule can fire, and can stay silent ----

-- Silent: one structure with something of every kind and no finding.
run K5_silent {
  valid and quiet and noDivergence
  some Story and some pin and some see and some Step <: realizes and some Goal <: realizes and some back
  some mentions and some changes and some requires and some ends and some guards and some reachesGoal and some Use
} for 4 but 6 Step, 6 Id, 8 Word, 8 Text, 5 Int, 3 seq expect 1

-- An error fires with every other error rule kept: no rule only repeats others.
run K5_D002_alone { broken = rD002 } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_D003 { not D003 } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_D003_alone { broken = rD003 } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 0
run K5_P003_alone { broken = rP003 } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_G001_alone { broken = rG001 } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_D006_alone { broken = rD006 } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_P008_alone { broken = rP008 } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_P009_alone { broken = rP009 } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_P011_alone { broken = rP011 } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_A004_alone { broken = rA004 } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_A005_alone { broken = rA005 } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_T001_alone { broken = rT001 } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 6 seq, 6 Lane expect 1
run K5_T002_alone { broken = rT002 } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_T005_alone { broken = rT005 } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_T006_alone { broken = rT006 } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_T009_alone { broken = rT009 } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_T015_alone { broken = rT015 } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_T016 { not T016 } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_T016_alone { broken = rT016 } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 0
run K5_T017_alone { broken = rT017 } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_T018_alone { broken = rT018 } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_T020_alone { broken = rT020 } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_I003_alone { broken = rI003 } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_S018_alone { broken = rS018 } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1

-- A warning, a note or a divergence fires in a valid structure.
run K5_D004 { valid and some D004 } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_D005 { valid and some D005 } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_D010 { valid and some D010 } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_G005 { valid and some G005 } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_G006 { valid and some G006 } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_D007 { valid and some D007 } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_D008 { valid and some D008 } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_D009 { valid and some D009 } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_A006 { valid and some A006 } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_P010 { valid and some P010 } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_I004 { valid and some I004 } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_D011 { valid and some D011 } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_T003 { valid and some T003 } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_T004 { valid and some T004 } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_T012 { valid and some T012 } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_T019 { valid and some T019 } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_T021 { valid and some T021[R] } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_T024 { valid and some T024 } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_T027 { valid and some T027 } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_T028 { valid and some T028 } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_T029 { valid and some T029 } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_implementation_only { valid and some implementation_only[R] } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_unrealized { valid and some unrealized[R] } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_merged { valid and some merged[R] } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_expanded { valid and some expanded[R] } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_scattered { valid and some scattered[R] } for 3 but 5 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_reordered { valid and some reordered[R] } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_skipped { valid and some skipped[R] } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_unestablished { valid and some unestablished } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_dropped { valid and some dropped[R] } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_unguarded_change { valid and some unguarded_change } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_partly_reached { valid and some partly_reached } for 3 but 4 Step, 6 Id, 6 Word, 4 Int, 3 seq expect 1
run K5_T007 { valid and some T007 } for 1 but 21 Step, 21 Id, 6 Int, 1 seq expect 1

---- K6: a trace without a warning, for each number of lanes ----

run K6_1 {
  valid and quiet and noDivergence and one Block and #Block.lanes = 1
  all l: Block.lanes.elems | not lone lane.l
} for 1 but 2 Step, 2 Id, 1 Lane, 4 Int, 5 seq expect 1
run K6_2 {
  valid and quiet and noDivergence and one Block and #Block.lanes = 2
  all l: Block.lanes.elems | not lone lane.l
} for 1 but 4 Step, 4 Id, 2 Lane, 4 Int, 5 seq expect 1
run K6_3 {
  valid and quiet and noDivergence and one Block and #Block.lanes = 3
  all l: Block.lanes.elems | not lone lane.l
} for 1 but 6 Step, 6 Id, 3 Lane, 4 Int, 5 seq expect 1
run K6_4 {
  valid and quiet and noDivergence and one Block and #Block.lanes = 4
  all l: Block.lanes.elems | not lone lane.l
} for 1 but 8 Step, 8 Id, 4 Lane, 4 Int, 5 seq expect 1
run K6_5 {
  valid and quiet and noDivergence and one Block and #Block.lanes = 5
  all l: Block.lanes.elems | not lone lane.l
} for 1 but 10 Step, 10 Id, 5 Lane, 4 Int, 5 seq expect 1

---- K7: doing what a warning says ----

-- (a) T021: without the direct link from s to m.
check K7a {
  valid implies all s, m: Step | s->m in T021[R] implies let q = R - s->m {
    skipped[q] in skipped[R]
    unrealized[q] in unrealized[R]
    implementation_only[q] in implementation_only[R]
  }
} for 1 but 6 Step, 6 Id, 4 Lane, 0 Term, 0 Invariant, 0 Goal, 0 Retire, 0 Use, 0 BareRef, 4 Int, 4 seq expect 0
-- The property names three classes, because a reordered record can appear.
run K7a_reordered {
  valid and some s, m: Step | s->m in T021[R] and some reordered[R - s->m] - reordered[R]
} for 1 but 7 Step, 7 Id, 4 Lane, 0 Term, 0 Invariant, 0 Goal, 0 Retire, 0 Use, 0 BareRef, 4 Int, 4 seq expect 1
-- (b), (c) T012, T019, T024: two blocks alike but for why and labels.
pred alike[b, c: Block, f: Step -> Step] {
  b.lanes = c.lanes and f in stepsOf[b] one -> one stepsOf[c]
  all s: stepsOf[b] {
    s.f.lane = s.lane and s.f.change = s.change
    s.f.next = s.next.f and s.f.back = s.back.f and s.f.realizes = s.realizes.f
  }
}
check K7bc {
  all disj b, c: Block, f: Step -> Step | valid and alike[b, c, f] implies {
    all s: stepsOf[b] {
      s in implementation_only[R] iff s.f in implementation_only[R]
      s in unrealized[R] iff s.f in unrealized[R]
      s.(merged[R]) = s.f.(merged[R])
      s.(expanded[R]) = s.f.(expanded[R])
      s.(scattered[R]) = s.f.(scattered[R])
      s.(skipped[R]) = s.f.(skipped[R])
      all t: stepsOf[b] | t.(s.(reordered[R])) = t.f.(s.f.(reordered[R]))
    }
  }
} for 1 but 2 Block, 8 Step, 8 Id, 3 Lane, 4 Int, 3 seq expect 0
run K7bc_not_empty {
  some disj b, c: Block, f: Step -> Step | valid and alike[b, c, f]
    and some reordered[R] and some s: stepsOf[b] | s.why != s.f.why
} for 1 but 2 Block, 8 Step, 8 Id, 3 Lane, 4 Int, 3 seq expect 1

---- K8: one more realizes link ----

pred newLink[n, m: Step] { valid and n + m in live and n.lane in m.lower and n->m not in R }
check K8_only {
  all n, m: Step | newLink[n, m] implies let q = R + n->m {
    implementation_only[q] in implementation_only[R]
    unrealized[q] in unrealized[R]
    merged[R] in merged[q]
    expanded[R] in expanded[q]
  }
} for 1 but 7 Step, 7 Id, 4 Lane, 0 Term, 0 Invariant, 0 Goal, 0 Retire, 0 Use, 0 BareRef, 4 Int, 4 seq expect 0
run K8_scattered_added { some n, m: Step | newLink[n, m] and some scattered[R + n->m] - scattered[R] } for 1 but 7 Step, 7 Id, 4 Lane, 0 Term, 0 Invariant, 0 Goal, 0 Retire, 0 Use, 0 BareRef, 4 Int, 4 seq expect 1
run K8_scattered_removed { some n, m: Step | newLink[n, m] and some scattered[R] - scattered[R + n->m] } for 1 but 7 Step, 7 Id, 4 Lane, 0 Term, 0 Invariant, 0 Goal, 0 Retire, 0 Use, 0 BareRef, 4 Int, 4 seq expect 1
run K8_reordered_added { some n, m: Step | newLink[n, m] and some reordered[R + n->m] - reordered[R] } for 1 but 7 Step, 7 Id, 4 Lane, 0 Term, 0 Invariant, 0 Goal, 0 Retire, 0 Use, 0 BareRef, 4 Int, 4 seq expect 1
run K8_reordered_removed { some n, m: Step | newLink[n, m] and some reordered[R] - reordered[R + n->m] } for 1 but 7 Step, 7 Id, 4 Lane, 0 Term, 0 Invariant, 0 Goal, 0 Retire, 0 Use, 0 BareRef, 4 Int, 4 seq expect 1
run K8_skipped_added { some n, m: Step | newLink[n, m] and some skipped[R + n->m] - skipped[R] } for 1 but 7 Step, 7 Id, 4 Lane, 0 Term, 0 Invariant, 0 Goal, 0 Retire, 0 Use, 0 BareRef, 4 Int, 4 seq expect 1
run K8_skipped_removed { some n, m: Step | newLink[n, m] and some skipped[R] - skipped[R + n->m] } for 1 but 7 Step, 7 Id, 4 Lane, 0 Term, 0 Invariant, 0 Goal, 0 Retire, 0 Use, 0 BareRef, 4 Int, 4 seq expect 1
run K8_dropped_added { some n, m: Step | newLink[n, m] and some dropped[R + n->m] - dropped[R] } for 1 but 7 Step, 7 Id, 4 Lane, 0 Term, 0 Invariant, 0 Goal, 0 Retire, 0 Use, 0 BareRef, 4 Int, 4 seq expect 1
run K8_dropped_removed { some n, m: Step | newLink[n, m] and some dropped[R] - dropped[R + n->m] } for 1 but 7 Step, 7 Id, 4 Lane, 0 Term, 0 Invariant, 0 Goal, 0 Retire, 0 Use, 0 BareRef, 4 Int, 4 seq expect 1

---- K11: the greatest solution equals all routes ----

-- IN and OUT as docs/trace.md, section 3, relates them. With loops they can
-- have several solutions. Alloy cannot ask for the greatest one, so two
-- checks do: the definition by routes is a solution, and holds every other.
one sig Sol { IN: Step -> Cond }
pred stillAfter[p: Step, c: Cond, i: Step -> Cond] {
  (p->c in i and not (p in live and c in p.ends)) or (p in live and c in p.ensures)
}
pred solves[i: Step -> Cond] {
  all s: Step, c: Cond |
    s->c in i iff (c.block = s.block and (no next.s implies c in assumed[s]) and all p: flow.s | stillAfter[p, c, i])
}
check K11_solution { valid implies solves[established] }
  for 1 but 6 Step, 7 Id, 1 Lane, 1 Cond, 0 Term, 0 Invariant, 0 Goal, 0 Retire, 0 Use, 0 BareRef, 4 Int, 1 seq expect 0
check K11_greatest { valid and solves[Sol.IN] implies Sol.IN in established }
  for 1 but 6 Step, 7 Id, 1 Lane, 1 Cond, 0 Term, 0 Invariant, 0 Goal, 0 Retire, 0 Use, 0 BareRef, 4 Int, 1 seq expect 0
run K11_not_empty { valid and solves[Sol.IN] and some Sol.IN and some back and some Step - live and some c: Cond | some ended[c] and some s: Step | not lone flow.s }
  for 1 but 6 Step, 7 Id, 1 Lane, 1 Cond, 0 Term, 0 Invariant, 0 Goal, 0 Retire, 0 Use, 0 BareRef, 4 Int, 1 seq expect 1
-- Why the greatest: a smaller one misses what holds all the way round a loop.
run K11_smaller { valid and solves[Sol.IN] and Sol.IN != established }
  for 1 but 6 Step, 7 Id, 1 Lane, 1 Cond, 0 Term, 0 Invariant, 0 Goal, 0 Retire, 0 Use, 0 BareRef, 4 Int, 1 seq expect 1

---- K16: loops only add findings ----

fun straight: Step -> Step { Step <: next }  -- the routes without back
check K16_unestablished {
  valid implies unestablishedBy[straight] in unestablished
} for 1 but 6 Step, 7 Id, 1 Lane, 1 Cond, 0 Term, 0 Invariant, 0 Goal, 0 Retire, 0 Use, 0 BareRef, 4 Int, 1 seq expect 0
check K16_partly_reached {
  valid implies partlyReachedBy[straight] in partly_reached
} for 1 but 6 Step, 7 Id, 1 Lane, 0 Cond, 0 Term, 0 Invariant, 1 Goal, 0 Retire, 0 Use, 0 BareRef, 4 Int, 1 seq expect 0
check K16_without_back {
  valid and no back implies unestablishedBy[straight] = unestablished and partlyReachedBy[straight] = partly_reached
} for 1 but 6 Step, 8 Id, 1 Lane, 1 Cond, 0 Term, 0 Invariant, 1 Goal, 0 Retire, 0 Use, 0 BareRef, 4 Int, 1 seq expect 0
run K16_unestablished_added { valid and some unestablished - unestablishedBy[straight] }
  for 1 but 6 Step, 7 Id, 1 Lane, 1 Cond, 0 Term, 0 Invariant, 0 Goal, 0 Retire, 0 Use, 0 BareRef, 4 Int, 1 seq expect 1
run K16_partly_reached_added { valid and some partly_reached - partlyReachedBy[straight] }
  for 1 but 6 Step, 7 Id, 1 Lane, 0 Cond, 0 Term, 0 Invariant, 1 Goal, 0 Retire, 0 Use, 0 BareRef, 4 Int, 1 seq expect 1

---- K12 to K14: the hierarchy ----

check K12 {
  valid implies {
    no h: Holder | h in h.^(pin + epic + pins)
    all s: Story | domainPath[s] = domainPath[s.epic]
  }
} for 5 but 0 Block, 0 Step, 0 Cond, 0 Term, 0 Invariant, 0 Goal, 0 Retire, 0 Use, 4 Int, 1 seq expect 0
check K13 {
  valid implies all d: DomainVersion {
    visibleTerms[d.pin] in visibleTerms[d]
    no t: holder.d & Term, s: visibleTerms[d.pin] | some s.words & t.words and s.def != t.def
  }
} for 5 but 0 Block, 0 Step, 0 Cond, 0 Invariant, 0 Goal, 0 Retire, 0 Use, 4 Int, 1 seq expect 0
check K14 {
  valid implies all p: Plan, x: saidIn[p] | some aboutNode[x] implies
    some m: domainPath[p].node | aboutNode[x] = m or aboutNode[x].name.up = m.name
} for 5 but 0 Block, 0 Step, 0 Cond, 0 Goal, 0 Use, 4 Int, 1 seq expect 0
