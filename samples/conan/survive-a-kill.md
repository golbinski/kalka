---
kalka_kind: blueprint
kalka_parent: cache
repo: conan-io/conan
base_sha: 9be915e55156f485e9b8f87a4b4e76597fedc893
---

# A download that is killed leaves nothing behind

When a CI job is cancelled in the middle of `conan install`, the cache can stay broken for every job after it: [conan-io/conan#19178](https://github.com/conan-io/conan/issues/19178). This plan changes the order of a download, so that running the command again is enough.

Conan writes the entry of a downloaded recipe first and its files after it. From that moment every command takes the recipe for complete. When Conan exports a recipe or builds a package itself, it does it the other way round: the entry comes last. This plan does the same for downloads.

No folder is moved to its place at the end. That was tried in Conan 2.25, and antivirus software on Windows refused the move.

```goals
goal G1: After a kill at any moment, the same command run again works
goal G2: Nothing is built from sources that are only partly there
```

## Download a recipe

```trace
lane code

step A1: Look for the recipe in the database
  ref gh:conan/internal/graph/proxy.py#L47-L60
  next A6: it has an entry
  next A2: it has none
step A2: Empty the recipe's folder
  ref gh:conan/internal/cache/cache.py#L195-L199
  change modified
  why Without an entry, what is there is left from a download that was killed. Until now the entry was written here.
  next A3
step A3: Download the recipe into the folder
  ref gh:conan/internal/rest/remote_manager.py#L64-L72
  ensures whole: the recipe's files are complete
  next A4
step A4: Write the entry
  change new
  why One write to the database: it happened or it did not
  requires whole
  ensures known: a recipe with an entry is complete
  guards cache#R1
  guards cache#R3
  next A5
step A6: Use the entry that is there
  why Only A4 writes it for a download, so the files are complete
  ensures known
  next A5
step A5: Load the recipe from its folder
  requires known
  realizes G1
```

`A4` must stay the only step of a download that writes the entry. `A6` relies on it.

## Download a package

```trace
lane code

step P1: Empty the package's folder
  ref gh:conan/internal/cache/cache.py#L206-L212
  change modified
  next P2
step P2: Download the package and unpack it
  ref gh:conan/internal/rest/remote_manager.py#L148-L151
  why The mark that is here today protects an install, but `conan download` does not look at it
  ensures unpacked: the package's files are complete
  next P3
step P3: Write the entry
  change new
  requires unpacked
  guards cache#R1
  guards cache#R3
  realizes G1
```

## Get the sources for a build

The sources come later than the recipe, or never, so the entry cannot speak for them. Here Conan takes the folder itself for a sign that they are complete.

```trace
lane code

step S1: Look for the folder with the sources, and for its mark
  ref gh:conan/internal/source.py#L32-L34
  change modified
  next S5: the folder is there, without a mark
  next S2: the folder is missing, or has a mark
step S2: Remove what is there, and set the mark
  change new
  next S3
step S3: Download the sources and unpack them
  ref gh:conan/internal/rest/remote_manager.py#L127-L140
  next S4
step S4: Take the mark away
  change new
  ensures all: the sources are complete
  guards cache#R2
  next S6
step S5: Use the sources that are there
  why They have no mark, so S4 was reached when they were downloaded
  ensures all
  next S6
step S6: Build
  requires all
  realizes G2
```

## What this does not change

- **Two Conan processes at once** in one cache stay unsupported. Both would empty and fill the same folder.
- **A cache that is broken already** stays broken: its half recipes have an entry. `conan remove` helps, as today.
- **`conan cache restore`** writes its entries first, and says that restoring again repairs it.
- **Power failure:** the files may not be on the disk yet when the entry is.
