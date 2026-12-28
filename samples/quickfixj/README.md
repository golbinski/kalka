# QuickFIX/J: how no order gets lost

[QuickFIX/J](https://github.com/quickfix-j/quickfixj) connects trading programs. Two sides number their messages, and ask again for those that did not arrive. This sample is a map of that whole part of the program, and a plan for a change in it: [#1114](https://github.com/quickfix-j/quickfixj/issues/1114).

The plans were written from the project's public code and the discussion there. The project's authors did not write or review them.

| Read | To see |
|---|---|
| `survive-a-lost-connection.md` | what it is all for; the other plans are its parts |
| `receive-a-message.md` | the heart of it, with a story: **how a lost message comes back** |
| `answer-a-resend-request.md` | the same from the other side |
| `log-on.md`, `notice-a-dead-connection.md` | how a connection begins and ends |
| `start-clean-at-logon.md` | the change, with a new rule for the domain and a story about why the first idea is not enough |
| `session-domain.md`, `gaps-domain.md` | the words, and the rules that several plans keep together |

**What kalka says about the program of today,** in `notice-a-dead-connection.md`:

```
step M4: unestablished clean: not true on M1 → M2 → M4
```

After a lost connection, the next one can start with what the last one left behind. Then the session is logged on, and gets no more messages.

**Tried in the code.** Two real sessions were connected in memory, and the connection was dropped at each step of the side that had missed messages. This is how often that side was still stuck after it had logged on again. The mark for the end of the connection was left out; with it, there was no failure in any version.

| | today | the fix proposed in the issue | with this plan |
|---|---|---|---|
| one request for the whole gap | 12 of 23 | 3 of 23 | 0 of 23 |
| requests for two messages at a time | 15 of 28 | 9 of 28 | 0 of 28 |

A reset while messages wait does not need a lost connection. Two orders from before the reset were given to the application in place of the new ones with these numbers, and the session ended. With this plan, all new orders arrived. The fix from the issue changes nothing there.

This was done with QuickFIX/J at the commit in `base_sha`, without its network part and without its own tests.
