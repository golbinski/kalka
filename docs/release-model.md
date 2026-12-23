# The release chain model

This document writes down as one formal model which released versions of a team document count, who may release the next one, and what an approval says. It is for people who change these rules, and for tools that check them. It continues [core-model.md](core-model.md), which leaves releases out, and uses its notation.

**It is informative.** The [specification](../specification.md) (6.18, 7, 20.4, 20.6) and [teamlog.md](teamlog.md) define kalka here. Where this model and the program disagree, section 5 says so.

What is left out: how the team log decides which operations count ([teamlog.md](teamlog.md) and its harness), signatures (an entry is here only if its signature holds), how documents travel, and the texts themselves.

## 1. What a member knows

```text
sig Ver {}                                  -- 0, 1, 2, …; 0 is "before any"
abstract sig Base { owner: one Member }     -- what a release can be made on
sig Anchor extends Base { cut: one Ver }
sig Release extends Base { v: one Ver, by: one Member, text: one Text, on: lone Base }
sig Deletion in Release {}
sig World { held: set Release, anchors: set Anchor, counts: set Release }

fact { no b: Base | b in b.^on
       all w: World, disj a, b: w.anchors | a.cut != b.cut }
```

*In words:* an **anchor** is an operation of the team log that decides who goes on after version `cut`: a reassignment, or an accepted transfer (`cut` is 0 for a copy, and the source's version for a move). A **release** has a version, the member who signed it, a text, the owner it names for the next version, and what it was made `on`: a release, an anchor, or nothing. A **world** is what one member knows: the releases held, and the anchors that count in the log held, one for each `cut`. `counts` is computed from the other two, so members who know the same see the same.

## 2. Which releases count

```text
at[w, x]       = the anchor of w with cut x
standing[w, x] = at[w, x], or without one the releases in w.counts with version x
ended[w, x]    = some d: w.counts & Deletion | d.v < x

candidate[w, r] = r in w.held and not ended[w, r.v] and
  (if r.v is 1 and no at[w, 0]
     then no r.on and r.by = r.owner
     else r.on in standing[w, r.v - 1] and r.by = r.on.owner)
disputedAt[w, x] = two candidates of version x differ in text, owner or deletion

w.counts = { r | candidate[w, r] and not disputedAt[w, r.v] }
```

*In words:* a release counts when it was made on what stands at the version before, by the owner named there. An anchor stands in place of the version it names, so what lies below it does not matter. Version 1 is made on nothing, by the owner it names. When two different releases could both be one version, neither counts. Nothing after a deletion that counts does. The definition goes up version by version, so there is always exactly one result.

## 3. What follows from it

```text
latest[w]   = the releases that count with the highest version
settled[w]  = the highest of w.counts.v, w.anchors.cut and 0
last[w]     = the anchor with the highest cut that is not ended
disputed[w] = some x | disputedAt[w, x] and x is above last[w].cut
pending[w]  = last[w], when not disputed and no release of version cut + 1 counts
next[w]     = pending[w], or without one latest[w]; none when disputed or deleted
```

*In words:* the **next** release is made on the pending anchor, or on the latest version, by the owner named there. While the document is disputed or deleted nobody makes one. A team owner's reassignment names `settled` as its `cut`, so version numbers never go back.

### Approval

An approval cites a version and its text. It counts when that version counts with that text, and its author is the owner the release names. Of those that count, the one with the highest version applies. The document is *approved vN* while the body of the latest version is the body of version N, *changed since approved vN* otherwise, and *draft* when no approval counts. A deleted document has no such state.

## 4. Properties

**Alloy** means a command of `formal/alloy/release.als`: no structure up to 5 versions, 5 releases and anchors together, and 5 members breaks the property ([formal/README.md](../formal/README.md)). **Go** means `TestChainModel`: a second implementation of sections 2 and 3, compared with the program for every member at every step of random histories. Four members release, hand over, approve, delete, reassign, end each other's ownership and exchange what they know. In half of the histories releases are also signed out of turn, or twice.

| | Property | Checked by |
|---|---|---|
| R1 | A version that counts has one text, one owner, and is a deletion or not. | Alloy `R1` |
| R2 | A release made by the next owner, from what they know, counts at once as the latest version, and every version that counted still does. | Alloy `R2`, Go |
| R3 | A reassignment by a team owner of a document that is not deleted decides at once: whoever it names is next. It ends a dispute, and every version that counted still does. | Alloy `R3`, Go |
| R4 | Releases that arrive never void one that counted, but by a dispute or a deletion. | Alloy `R4` |
| R5 | A void release can count again when the anchor that voided it falls. That is intended; the texts are kept for it (specification 6.19). | Alloy `R5`, an example |
| R6 | The last anchor decides: its owner is awaited, or has released, or their version is disputed. A deletion is the exception, see section 5. | Alloy `R6` |
| R7 | When members who keep the rules know the same, the document is not disputed, and someone is next unless it is deleted. | Go |
| R8 | The program computes the versions that count, `settled`, a dispute, who is next and the approval as this model does. | Go |

`KALKA_HISTORIES=1500 go test ./internal/merge -run TestChainModel -v` runs more histories than the default.

## 5. Discrepancies

Places where the rules contradict each other, or the program differs from the model, until it is decided which side is right.

**A deletion that counts again overrules a later reassignment.** Ewa deletes a document as version 2. Zofia, who has not seen that, reassigns it to Olga after version 1, so the deletion is void, and Olga releases versions 2 and 3. Lena, another team owner, reassigns the document after version 3 to herself and releases version 4. Then Zofia's reassignment is discarded, because her ownership had ended. Ewa's deletion counts again, and nothing after it does: the document is gone for everyone, although Lena's reassignment stands. Without the deletion, Lena's version 4 would have counted, as for any gap below an anchor (section 2). The specification says both: an anchor restarts the chain whatever stands below it, and nothing above a tombstone counts (20.4). Example: Alloy `R6_overruled_by_deletion`.
