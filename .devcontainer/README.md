# Dev Container

## First-time setup

1. Open the local checkout in an editor with Dev Containers support.
2. Run **Dev Containers: Rebuild and Reopen in Container**.
3. Initialize the checkout in a container terminal. The restore step preserves
   the configuration mounted by the editor.

   ```bash
   cd /workspaces/wat
   git init -b main
   git remote add origin https://github.com/sviatsviatsviat/wat.git
   git fetch origin main
   git reset --quiet --mixed origin/main
   git branch --set-upstream-to=origin/main
   git restore --worktree -- . ':(exclude).devcontainer'
   go mod download
   ```

4. Open `/workspaces/wat` as the workspace folder if it was not selected
   automatically.

Run the repository checks from the container checkout. [Commands](../AGENTS.md#commands)

## Updating the environment

Edit the configuration in the host checkout, then rebuild the container.
[Dockerfile](Dockerfile), [devcontainer.json](devcontainer.json), [CI and tool pins](../.agents/skills/ci-pins/SKILL.md)

## Troubleshooting

### No remote authority found

The editor is still in a local window or the container connection did not
complete. Reopen the local checkout and run **Rebuild and Reopen in Container**
again. Check the editor's Dev Containers output for build or server-install
errors.

### Workspace is empty

Rebuilds reuse the existing workspace volume. If the volume has no checkout,
follow the [first-time setup](#first-time-setup).

### Claude Code transcript or settings writes fail with `EACCES`

Restore ownership from inside the container.

```bash
sudo chown -R vscode:vscode /home/vscode/.claude
```

If the problem persists, back up your Claude Code authentication and settings,
stop the container, and remove the settings volume from the host before rebuilding.

```bash
docker volume rm wat-claude-config
```

## Volume lifecycle

Removing the workspace volume deletes the checkout and all unpushed work in it.
Back up that work before deliberately resetting the workspace.

```bash
docker volume rm wat-workspace
```
