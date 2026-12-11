<!-- TOC -->

- [Contributing](#contributing)
- [About VSCode](#about-vscode)

<!-- TOC -->

# Contributing

> Configure authentication on your account to use the SSH protocol instead of HTTP. See this [tutorial](https://confluence.atlassian.com/bitbucketserver/ssh-access-keys-for-system-use-776639781.html)

- Install the [requirements](REQUIREMENTS.md).

- Create a fork this repository.

- Clone the forked repository to your local system:

```bash
git clone URL_FORKED_REPOSITORY
```

- Add the address for the remote original repository:

```bash
git remote -v
git remote add upstream git@github.com:aeciopires/countdown.git
git remote -v
```

- Create a branch. Example:

```bash
git checkout -b BRANCH_NAME
```

- Make sure you are on the correct branch using the following command. The branch in use contains the '*' before the name.

```bash
git branch
```

- Make your changes and tests to the new branch. Before committing, run:

```bash
make check-deps
make app-test app-lint      # if you changed app/
make chart-lint chart-docs  # if you changed helm-chart/
```

- Go code (including tests) must follow the [Modern Go Guidelines](https://github.com/JetBrains/go-modern-guidelines) for the Go version in [app/go.mod](app/go.mod). With Claude Code, install the plugin from that repository and use the `modern-go-guidelines:use-modern-go` skill (see [CLAUDE.md](CLAUDE.md)). See [How to apply the guidelines](docs/03-backend-go.md#how-to-apply-the-guidelines).
- Web interface changes (`app/static/`) must keep it self-contained (no CDN, web fonts, inline scripts or inline styles: the Content-Security-Policy blocks them), use the Material 3 tokens of `style.css` in both light and dark themes, and stay accessible (keyboard, screen reader, contrast). Update the screenshots in [docs/images/](docs/images/) when the interface changes. See [docs/04-frontend.md](docs/04-frontend.md).
- If you are releasing a new image, run `make set-version NEW_VERSION=X.Y.Z` in the root. It writes the [VERSION](VERSION) file (the single source of truth) and updates `appVersion` in [helm-chart/Chart.yaml](helm-chart/Chart.yaml) and the image tag shown in the docs. Then add the `# vX.Y.Z` section to [app/CHANGELOG.md](app/CHANGELOG.md). See [Releasing](docs/08-dev-workflow.md#releasing).
- If you changed the chart, bump `version` in [helm-chart/Chart.yaml](helm-chart/Chart.yaml) and keep `image.tag` empty in [helm-chart/values.yaml](helm-chart/values.yaml) (it defaults to `appVersion`).
- `make check-version` (also run by `make chart-lint` and `make chart-test`) fails if the chart, the CHANGELOG or the docs disagree with `VERSION`.
- Update the [app/CHANGELOG.md](app/CHANGELOG.md) file.
- To understand how the project works, read the [docs/](docs/README.md).
- Commit the changes to the branch.
- Push files to repository remote with command:

```bash
git push --set-upstream origin BRANCH_NAME
```

- Create a Pull Request (PR) for the `main` branch of the repository. Watch this [tutorial](https://help.github.com/en/github/collaborating-with-issues-and-pull-requests/creating-a-pull-request-from-a-fork).
- Update the content with the suggestions of the reviewer (if necessary).
- After your pull request has been approved and merged, update your local clone:

```bash
git checkout main
git pull upstream main
```

- Clean up after your pull request is merged with command:

```bash
git branch -d BRANCH_NAME
```

- Then you can update the `main` branch in your forked repository.

```bash
git push origin main
```

- And push the deletion of the feature branch to your GitHub repository with command:

```bash
git push --delete origin BRANCH_NAME
```

- To keep your fork in sync with the original repository, use these commands:

```bash
git pull upstream main
git push origin main
```

Reference:

- https://blog.scottlowe.org/2015/01/27/using-fork-branch-git-workflow/

# About VSCode

Use a IDE (Integrated Development Environment) or text editor of your choice. By default, the use of VSCode is recommended.

VSCode (https://code.visualstudio.com), combined with the following plugins, helps the editing/review process, mainly allowing the preview of the content before the commit, analyzing the Markdown syntax and generating the automatic summary, as the section titles are created/changed.

- Markdown-lint: https://marketplace.visualstudio.com/items?itemName=DavidAnson.vscode-markdownlint
- Markdown-toc: https://marketplace.visualstudio.com/items?itemName=AlanWalk.markdown-toc
- Markdown-all-in-one: https://marketplace.visualstudio.com/items?itemName=yzhang.markdown-all-in-one

Additional plugins:

- Gitlens: https://marketplace.visualstudio.com/items?itemName=eamodio.gitlens
- Docker: https://marketplace.visualstudio.com/items?itemName=ms-azuretools.vscode-docker
- YAML: https://marketplace.visualstudio.com/items?itemName=redhat.vscode-yaml

Themes for VSCode:

- https://vscodethemes.com/
- https://code.visualstudio.com/docs/getstarted/themes
- https://dev.to/thegeoffstevens/50-vs-code-themes-for-2020-45cc