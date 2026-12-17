# 0004 · Keep project automation in version control

Accepted 2026-12-17. PLAN §13.3 question 6.

Use the current [custom agent fields](https://developers.openai.com/codex/subagents/)
name, description and developer_instructions in .codex/agents/*.toml. The sketch's
instructions field is obsolete. In .codex/config.toml limit concurrent agent
threads to two. Scope restrictions in prose guide reviewers. They are not OS
permissions. The parent controls sandboxing and approval policy.

Each [project procedure](https://developers.openai.com/codex/skills/) lives under
.agents/skills with a SKILL.md containing YAML name and description, followed by
Markdown instructions. This avoids global configuration and keeps reviews reproducible.
The autonomous preamble wins over older approval instructions in the supplied plan.
Test the metadata on changes and recheck upstream schemas before runtime upgrades.
