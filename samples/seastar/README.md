# Seastar

A sample about a complex real project, [Seastar](https://github.com/scylladb/seastar), a C++ framework for fast servers. ScyllaDB and Redpanda are built on it. The sample was written from the project's public code. The project's authors did not write or review it.

It covers one part of Seastar: how the threads work together without waiting for each other. Read it in this order:

1. `shards-domain.md`: the words and the two rules everything else keeps
2. `run-on-another-shard.md`: one shard asks another to run a function
3. `sleep-when-idle.md`: the hard part, how a shard sleeps without missing a message
4. `disk-domain.md` and `read-from-disk.md`: how requests wait for their turn at the disk

Try this: delete step C6 of `sleep-when-idle.md`, let C5 go to C7, and run `kalka check`.
