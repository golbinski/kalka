---
kalka_kind: domain
kalka_domain: cache
---

# The Conan cache

Conan keeps the recipes and packages it uses in a cache on the computer: files in folders, and a small database that says what is there. Every command asks the database first.

```glossary
term recipe: The Python file that says how to build a library, with the files it needs
  form recipes
term package: The built library for one configuration
  form packages
term entry: A line in the database that names a recipe or a package, and its folder
  form entries
term sources: The files a recipe brings for its own build. They are downloaded only when they are needed.
term mark: An empty file beside a folder, there while the folder is being filled
  form marks
```

```invariants
invariant R1: Every recipe and package with an entry is complete
  why Every command trusts the entry, and most check nothing else
invariant R2: Sources that are there without a mark are complete
  why Conan takes the folder for a sign that they were downloaded
invariant R3: After a kill, the same command run again gives what it would have given without the kill
```
