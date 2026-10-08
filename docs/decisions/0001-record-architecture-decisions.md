# 0001. Record architecture decisions

- **Status:** Accepted
- **Date:** 2026-10-08
- **Phase:** 0

## Context

This is a solo learning project that I want to be able to explain in detail, months from now, in interviews. Reasons behind choices are easy to forget, and the code alone shows what I did but not why.

## Options considered

1. **No written record:** rely on memory and commit messages. Nothing to maintain, but the reasoning gets lost.
2. **A private notes app:** flexible, but not next to the code and not visible to anyone reviewing the project.
3. **Architecture decision records in the repo:** short Markdown files, versioned with the code. This is the format many infrastructure teams use.

## Decision

Record significant decisions as numbered ADRs in `docs/decisions/`, using the template in `0000-template.md`.

## Consequences

Each meaningful choice takes a few extra minutes to write up. In return, the repo explains its own design, and the records double as interview preparation.
