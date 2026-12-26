# Create a team

At the end you and a teammate share a folder of plans. kalka keeps it in step between your two computers, and no server stores it.

You both need the desktop app ([install it](../install.md#to-work-with-a-team)).

## 1. Set up kalka

Open kalka. It asks for three things:

- **Your email.** Your teammates know you by it.
- **Your team's kalka server**, the *rendezvous*. It introduces your computers to each other and never sees a plan. To try kalka, choose the public demo server.
- **Your blueprint folder.** The suggested one is fine.

## 2. Create the team

Click the name at the top left, choose *Create team…* and give it a name, such as `lending`. The Team page opens.

## 3. Invite a teammate

Enter their email on the Team page, choose *Create invite*, then *Copy invite message*. Paste the message into any chat. It says how to install kalka and holds the invite.

The invite works once, for this email, and only for a few days.

## 4. Your teammate joins

They install kalka and click the link in the message. If the link does nothing, they choose *Join with an invite…* at the top left and paste the code. They choose a folder and click *Save and join*.

They are in as soon as your kalka is running. From then on, neither of you has to be online for the other to read.

Then make one of them an owner too: ⋯ beside their name, *Make team owner…*. A team should have two owners. If you lose your key and are the only one, [nobody can invite you back](keep-safe.md#what-kalka-cannot-do-for-you).

## The same with commands

```sh
# You
kalka setup --email ewa@example.org --rendezvous peerjs-cloud --folder ~/blueprints
kalka team create lending
kalka team invite marek@example.org      # prints a link; send it any way you like

# Your teammate, after their own setup
kalka join 'kalka://join/…'
```

`kalka join --list` shows how a join is going.

## For real work

The public demo server is for trying kalka. For a team, [host your own](../rendezvous.md): one small program on one computer.

Next: [publish and review](review.md).
