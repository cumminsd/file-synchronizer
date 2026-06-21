# Project Plan

This folder contains the living plan for the File Synchronizer project. Each document covers a specific area and can be updated independently as the project evolves.

## Documents

| File                               | Purpose                                        |
| ---------------------------------- | ---------------------------------------------- |
| [overview.md](overview.md)         | Project goals, scope, and non-goals            |
| [architecture.md](architecture.md) | System architecture and component diagrams     |
| [features.md](features.md)         | Feature specifications and acceptance criteria |
| [data-model.md](data-model.md)     | SQLite schema and data flow                    |
| [ui-design.md](ui-design.md)       | UI structure and screen flows                  |
| [testing.md](testing.md)           | Testing strategy (unit / integration / performance) and coverage policy |
| [ci-cd.md](ci-cd.md)               | CI/CD, cross-platform build, release, and code-signing plan |
| [phases.md](phases.md)             | Implementation phases and milestones           |
| [decisions.md](decisions.md) | Architecture decision record — *why* the key design choices were made (historical; main docs are authoritative for *what*) |

## How to Use This Plan

- Update individual files as decisions change — no need to touch everything at once.
- Use the `phases.md` file to track what is complete, in-progress, or planned.
- Architecture diagrams are written in [Mermaid](https://mermaid.js.org/) and render natively in GitHub and most modern editors.
