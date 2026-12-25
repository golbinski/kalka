# Formal checks

`alloy/` holds the model of [docs/core-model.md](../docs/core-model.md) in the language of [Alloy 6](https://alloytools.org), one file per layer, and in `props.als` the properties of its section 8 as commands. `release.als` holds the model of [docs/release-model.md](../docs/release-model.md) with its own commands, and `session.als` the handshake of [docs/session-model.md](../docs/session-model.md). Alloy searches every structure up to the size a command states, for an example (`run`) or for a counterexample (`check`).

## Running them

You need Java 17 or later and the Alloy 6.2.0 jar:

```sh
curl -fLO https://github.com/AlloyTools/org.alloytools.alloy/releases/download/v6.2.0/org.alloytools.alloy.dist.jar
shasum -a 256 org.alloytools.alloy.dist.jar
# 6b8c1cb5bc93bedfc7c61435c4e1ab6e688a242dc702a394628d9a9801edb78d

ALLOY_JAR=$PWD/org.alloytools.alloy.dist.jar make formal
```

`make formal` compares each answer with the one its command expects, and fails when one differs. It is no part of `make test`. To run some commands only, or with a faster solver:

```sh
go run ./tools/formal -alloy org.alloytools.alloy.dist.jar -solver minisat -run 'K7|K11'
```

With `minisat` everything takes a few minutes on a laptop. The default, `sat4j`, runs on every system and is slower. The CI workflow *Formal* runs the same by hand.

## How the files differ from the document

- `after` and `releases` are words of Alloy: `cut`, `makes`.
- An error rule is a predicate, not a fact, so that a command can ask for a structure that breaks it. `valid` says that all are kept.
- `for` and `open` are words of Alloy: `forNode`, `openEdges`. A class such as *implementation-only* is `implementation_only`.
- The divergences take the links between live steps as an argument, so that a command can compare a trace with one link more or fewer.
- `Step.lane` may be missing, so that `step-before-lane` (SYNTAX21) can be broken.
- `Use` is the document's `use[p]`, `BareRef` a domain named without its team, and `lower` the lanes below a step's own.

## When a check finds a counterexample

Look at it with `-c <command> -t text` in Alloy's own `exec`, or in its window. Then make it a document or a trace in `testdata/model/`, and add it to the discrepancies of its document. A rule changes only by a decision.
