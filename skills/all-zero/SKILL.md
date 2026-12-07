---
name: all-zero
description: Walk the repos yagura reports as not clean, one at a time from the top, and bring each to zero together with the user. Use when the user wants every repo clean and in sync, such as "all-zero にしたい" or "yagura を 0 にしたい".
---

# all-zero

Goal: every repo under yagura's roots is clean and in sync — on its default
branch with every count at 0.

The user decides; you investigate and carry out. Go through the repos as a
conversation, not as a batch.

## Loop

1. List the repos that are not clean:

   ```bash
   yagura --json | jq -r '.repos[] | select(.head_state != "default" or .changed != 0 or .main_ahead != 0 or .main_behind != 0 or .wip != 0 or .local_only != 0 or .remote_only != 0 or .fetch_failed) | .name'
   ```

2. Take the first repo in the list. Look at what keeps it from zero, and
   show the user the situation in a few lines with your recommendation.
3. Act only on the user's answer, then move to the next repo.
4. When the list is done, run step 1 again and report what is left.

## Rules

- Ask before every change; an earlier "yes" covers only the repo it was for
- Show personal notes by kind and size, not by content
- Leave a repo alone when someone is working in it right now, and say so
- Leave the deletion of a whole remote repository to the user
- Before reading a closed PR as the user's decision, check who closed it
- Recommend the standard fix when a repo's setup keeps producing the same drift
