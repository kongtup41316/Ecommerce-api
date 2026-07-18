# Commit Convention

This project follows [Conventional Commits](https://www.conventionalcommits.org/).

## Format

```
<type>(<optional scope>): <short description>
```

Example:

```
feat(product): add pagination to product list endpoint
fix(auth): correct token expiry check
```

## Types

| Type       | Use when...                                                              |
|------------|---------------------------------------------------------------------------|
| `feat`     | Adding a new feature                                                     |
| `fix`      | Fixing a bug                                                             |
| `refactor` | Changing code without changing behavior (no new feature, no bug fix)     |
| `docs`     | Documentation only changes                                               |
| `test`     | Adding or fixing tests                                                   |
| `chore`    | Maintenance work (dependencies, config, tooling, build scripts)          |
| `style`    | Formatting only (whitespace, semicolons, etc.), no code logic change     |
| `perf`     | Performance improvements                                                 |

## Rules

- Use the imperative mood in the description ("add", not "added" or "adds").
- Keep the short description under ~72 characters.
- Scope is optional but helpful for larger changes (e.g. `feat(product): ...`).
- Add a longer body below the summary line if the change needs more explanation.
