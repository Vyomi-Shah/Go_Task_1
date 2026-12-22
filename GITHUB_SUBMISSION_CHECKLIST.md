# GitHub submission checklist

The official Task 1 PDF asks for a GitHub repository, a root-level `TASK1.md`, an Integration Trial `README.md`, test instructions, and the repository link. Use this checklist before submitting.

## Before pushing

- [ ] Rewrite the explanation drafts in `TASK1.md` in your own words after understanding and testing each quest.
- [ ] Update the XP checkboxes and earned-XP total honestly.
- [ ] Run `gofmt -w .`.
- [ ] Run `go mod tidy` so Go creates/updates `go.sum` for the exact dependency graph on your machine.
- [ ] Run `go test ./...`.
- [ ] Run `go test -race ./...`.
- [ ] Start MongoDB and run the API locally.
- [ ] Test registration, login, refresh, protected task CRUD, `/health`, `/metrics`, the admin route, and the rate-limit response.
- [ ] Replace example email addresses and placeholder tokens in request examples if needed.
- [ ] Keep `.env` out of Git. Commit `.env.example` only, with placeholders and no real credentials.
- [ ] Check that no MongoDB URI, JWT secret, access token, refresh token, password, or private key appears in tracked files.

## GitHub repository setup

1. Sign in to GitHub and create a new repository named `dj-unicode-go-backend-quest` (or another clear name).
2. Choose Public if the assignment mentor needs to access it without an invitation; otherwise follow the mentor's specified visibility requirement.
3. Do not initialize the repository with another README if you are uploading this existing project with its own README.
4. Extract the ZIP. Open the `realm1-task-api` folder—the folder containing `go.mod`—in VS Code.
5. Open the VS Code terminal and confirm the folder with `go env GOMOD`. It should point to this project's `go.mod`.
6. Run `git init` if this folder is not already a Git repository.
7. Run `git status` and verify `.env` is not listed. If it is listed or was committed previously, stop and remove it from tracking before pushing.
8. Run `git add .`.
9. Run `git status` again and inspect the staged files. Confirm `.env` and secrets are absent.
10. Run `git commit -m "Complete Go Backend Quest realms 1 to 7"`.
11. Add the GitHub repository as the remote, replacing the URL with your own repository URL:

```bash
git remote add origin https://github.com/YOUR-USERNAME/dj-unicode-go-backend-quest.git
```

12. Rename the current branch to `main` and push:

```bash
git branch -M main
git push -u origin main
```

13. Refresh the GitHub repository page and check that `TASK1.md`, `README.md`, `go.mod`, source folders, tests, `.env.example`, and test request files are visible.
14. Open the repository link in a private/incognito browser window to confirm the mentor can access it if the repository is public.
15. Share the repository URL with the mentor. If any research/explanation is stored outside the repository in a Google Doc, share that link too, as requested in the assignment.

## If you accidentally committed `.env`

Do not simply delete it in a later commit and assume the secret is safe: the old value may remain in Git history. Rotate the exposed database password/JWT secret first. Then remove the file from tracking and, if necessary, clean the repository history before sharing it.

## Updating GitHub after later edits

```bash
git status
git add .
git commit -m "Update backend quest implementation and tests"
git push
```
