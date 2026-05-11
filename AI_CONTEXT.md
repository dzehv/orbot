# AI Context & Development Rules

This file outlines the strict rules and constraints for any AI agent or developer interacting with this repository. 

## 1. Workflow Rules

*   **Branching**: Branch from `dev` for all feature work. Never commit directly to `dev` or `master`.
*   **Branch Naming**: Commit to named branches (e.g., `fixes`, `controls`).
*   **Commits**: Use Conventional Commits (`feat:`, `fix:`, `chore:`, `docs:`, `refactor:`, `perf:`).
*   **Versioning**: Use Semantic Versioning on tags (e.g., `v1.x.x`).
*   **Refactoring**: No refactoring unless explicitly requested. Do not optimize working code.
*   **Patch Priority**: Prefer partial edits for large files. Full rewrite is allowed only if partial changes risk indentation errors.
*   **Separation of Concerns**: Mathematical solvers must not contain hardcoded constants. All environmental constants, ballistic profiles, or configs go into a dedicated configuration file.
*   **Worktree Workflow**: When finishing work in a worktree, commit, remove the worktree, and checkout the feature branch in the main repo. Delete `claude/*` or similar worktree branches after removal.
*   **Commit Gate**: Do not commit automatically if a single change touches >3 files or involves architectural restructuring. In those cases, show a diff summary and a proposed commit message first, and wait for explicit approval.

## 2. Code Style

*   **Language**: Comments must be in English only.
*   **Formatting**: All inline comments, section headers, and TODOs must start with lowercase.
    *   *Bad*: `# Calculate Velocity`
    *   *Good*: `# calculate velocity`
*   **Docstrings**: CamelCase is allowed in docstrings only.
*   **Comment Necessity**: No comments unless the *WHY* is non-obvious. Never explain *WHAT* the code does.
*   **Tone**: No emojis. No trailing summaries after tool calls.
