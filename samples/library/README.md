# Library

An invented sample: a lending library that starts to hold a returned copy for the member next in line. It shows what a team does with a larger piece of work: a plan node with two stories below it, approvals, and a domain with a subdomain.

Read it in this order:

1. `team-lending-library-domain.md`: the words and rules of the whole library
2. `team-lending-library.reservations-domain.md`: a subdomain that adds words about reservations and holds
3. `holds-on-return.md`: the epic. Nothing realizes its goal G3 yet, and `kalka check` says so
4. `return-creates-hold.md` and `hold-blocks-lending.md`: the two stories, released and approved

Both stories help keep the same rules. See who guards which, and what the epic and its stories have in common:

```sh
kalka invariants samples/library/team-lending-library.reservations-domain.md --domain samples/library
kalka graph samples/library/return-creates-hold.md --domain samples/library
```

And what an agent reads before it works on a story, with one word explained, or with everything:

```sh
kalka context samples/library/return-creates-hold.md --domain samples/library
kalka context samples/library/return-creates-hold.md --domain samples/library --term hold
kalka context samples/library/return-creates-hold.md --domain samples/library --full
```

The files carry a team, an owner and a review log, as a team's documents do. `kalka samples` leaves the team and the log out of the copies it puts into Personal.
