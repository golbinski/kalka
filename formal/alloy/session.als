-- The handshake of docs/session-model.md: who is at the other end.
module session

sig Key, Print, Nonce {}
abstract sig Party { key: one Key }
sig Installation extends Party {}           -- a kalka that keeps the rules
one sig Attacker extends Party {}           -- also a rendezvous server in the middle

-- One end of an encrypted channel. DTLS gives this much: a fingerprint
-- belongs to who made it, and an end sees the true fingerprint of whoever
-- it is connected to, which need not be whom it asked for. What arrives comes
-- from there, so a kalka at the far end shows its own key.
sig End { owner: one Party, print: one Print, far: one End, nonce: one Nonce, heard: one Nonce, shown: one Key }

fact channel {
  all disj p, q: Party | p.key != q.key
  all d, e: End | d.print = e.print implies d.owner = e.owner
  all e: End | e.far.far = e and e.far != e
  all disj d, e: End | d.owner + e.owner in Installation implies d.nonce != e.nonce
  all e: End | e.far.owner in Installation implies e.shown = e.far.owner.key
}

-- The second message: what is signed, and by which key.
sig Auth { signer: one Key, own, peer: one Print, over: one Nonce }

-- An installation signs what it sees at one of its ends. The attacker signs
-- anything with its own key, and passes on what others signed.
pred signs[a: Auth] {
  a.signer in Attacker.key or
    some e: End | e.owner in Installation and e.owner.key = a.signer and
      a.own = e.print and a.peer = e.far.print and a.over = e.heard
}
pred accepts[e: End, a: Auth] {
  signs[a] and a.signer = e.shown and a.over = e.nonce and a.own = e.far.print and a.peer = e.print
}

check N1_no_one_between {
  all e: End, a: Auth | e.owner in Installation and accepts[e, a] implies e.far.owner.key = e.shown
} for 6 expect 0
run N1_example {
  some e: End, a, b: Auth | e.owner + e.far.owner in Installation and accepts[e, a] and accepts[e.far, b]
} for 4 expect 1

-- Without the fingerprints in what is signed, the attacker sits between two
-- installations, passes their nonces on, and both accept.
pred acceptsWithout[e: End, a: Auth] { signs[a] and a.signer = e.shown and a.over = e.nonce }
run N2_fingerprints_needed {
  some e: End, a: Auth | e.owner in Installation and acceptsWithout[e, a] and e.shown in Installation.key and e.far.owner = Attacker
} for 6 expect 1
