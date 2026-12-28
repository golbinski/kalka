# Conan: a download that is killed

A plan for a change that is not made yet. [Conan](https://github.com/conan-io/conan) installs C and C++ libraries. When it is killed in the middle, its cache can stay broken for every run after it: [#19178](https://github.com/conan-io/conan/issues/19178).

The plan was written from the project's public code and the discussion there. The project's authors did not write or review it.

- `cache-domain.md`: the words, and three rules the cache has to keep
- `survive-a-kill.md`: the new order for a recipe, a package and the sources

**What kalka says about the order of today:** Conan writes the entry of a recipe into its database first, and downloads the files after it. Written as a trace:

```
step A6: unestablished whole: not true on A1 → A6
```

The next run finds the entry (A1) and loads the recipe (A6), and nothing on that way makes sure that its files are complete.

**Tried in the code.** Conan was killed at each step that writes a file or opens the database, 505 times in five commands, and the same command was run again. Then the same with a small change that follows the plan, 523 times.

| Command | Conan today: wrong after the second run | With the change |
|---|---|---|
| `conan graph info` | 10 of 19 | 0 of 21 |
| `conan install` | 13 of 77 | 0 of 81 |
| `conan install --build` | 26 of 176, 15 of them built with only some of the sources, without an error | 0 of 181 |
| `conan download` | 85 of 98, without an error | 2 of 105: the sources are missing, and Conan gets them when it needs them |
| `conan cache restore` | 0 of 135 | 0 of 135 |

This was done on Linux, with Conan at the commit in `base_sha` and a small stand-in for a server.
