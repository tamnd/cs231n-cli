---
title: "Quick start"
description: "Run your first cs231n command."
weight: 30
---

Once `cs231n` is on your `PATH`:

```bash
cs231n --help       # see the command tree
cs231n version      # build info
```

This is a fresh scaffold, so the command tree is just `version` for now. Add
your first real command in `cli/`, build on the `cs231n` library package,
and document it here.

A good first command usually fetches one thing and prints it as JSON, so the
output pipes straight into `jq` and the rest of your tools.
