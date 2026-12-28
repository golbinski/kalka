# Get a text back, and keep it safe

At the end you have your text again, and you know what kalka cannot do for you.

kalka keeps copies of the documents in your blueprint folder, on your computer and outside that folder. What you or an agent deletes or overwrites can be brought back for 30 days. Choose another time in *Settings > Storage*, under *Keep copies for*.

## I deleted a draft

Open *Personal*, then *Trash* below the list, and choose *Restore*. The draft is back where it was.

```sh
kalka trash                    # what is in the Trash, each with a short id
kalka trash restore 4f2a9c
```

## An agent rewrote my plan

Open the plan and choose *More*, then *Earlier copies…*. Pick a day, see what is different from now, and choose *Restore*. The text you had until then is kept too, so you can undo it the same way.

```sh
kalka trash copies hold-notice.md
kalka trash copies hold-notice.md --restore 2026-11-20T0915
```

For a team's plan you have to do less. If the agent wrote the whole file and lost the review, kalka puts the review back round the new text. The new text is then an edit that is not released yet, and only you can release it. If somebody deleted the file, kalka puts it back.

## The team's folder is gone

kalka asks before it brings a whole folder back, since you may have wanted to be rid of it. The team stays in the switcher at the top left as "its folder is gone". Open it and choose *Restore*. *Delete for good* takes the team off this computer. It does not make you leave the team: only a team owner can remove you.

If your blueprint folder itself is gone, kalka writes nothing and says so. Connect the drive it is on, or choose *Restore everything*.

```sh
kalka status
kalka trash restore folder     # the whole blueprint folder
```

## We deleted a document for the team

*Delete for the team* counts for everybody, and it stays. What you can have back is the text, as a new document. Open the team, then *Trash*, and choose *Restore*. Its review log starts again, and plans that named the old one as their parent have to name the new one.

```sh
kalka trash --team lending
kalka trash restore 81d0be
```

## What kalka cannot do for you

The copies are on the same disk as your folder. When the disk breaks, both are gone. So:

- **Back up two things:** your blueprint folder, and `identity.key`. The key is who you are to your teams.

  | System | The key is in |
  |---|---|
  | Windows | `%APPDATA%\kalka` |
  | macOS, Linux | `~/.config/kalka` |

  *Settings > General* and `kalka status` show where your blueprint folder is. Keep the backup of the key where only you can read it. `kalka setup --key <file>` takes it back.

- **Give each team two owners.** An owner who loses their key needs another owner to remove them and invite them again. On the *Team* page, open the ⋯ menu of a teammate and choose *Make team owner…*.

A project folder, where plans live beside the code, has no copies. Git has every version you committed.
