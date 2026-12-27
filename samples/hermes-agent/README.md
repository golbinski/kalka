# Hermes Agent

A sample about a real project, [Hermes Agent](https://github.com/NousResearch/hermes-agent), an AI agent that can run prompts on a schedule. It was written from the project's public code and documentation. The project's authors did not write or review it.

- `scheduled-jobs-domain.md`: the words, and five rules its page about the scheduler promises
- `scheduled-run.md`: how a job gets from "due" to "done", on 27 December 2026. kalka finds two places where a rule is not kept. Both were then shown by running the project's code.
  - A job waits for a free worker for more than five minutes. A second scheduler starts it, and later the first one does so again. Somebody else had just reported this one: [#177129](https://github.com/NousResearch/hermes-agent/pull/177129).
  - The gateway is down for longer than the job's grace time, and the system's crontab runs `hermes cron tick`. This run of the job is lost, although the log says that it will come.

The rules were written down first, from the documentation. Both places were noticed while the plan was written from the code, before `kalka check` named the same steps.
