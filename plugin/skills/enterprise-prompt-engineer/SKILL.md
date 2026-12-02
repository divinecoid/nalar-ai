---
name: enterprise-prompt-engineer
description: >
  Improve vague or unstructured user instructions into structured, precise,
  enterprise-grade prompts following the NALAR Framework. Use when the user
  asks to improve, rewrite, or standardize a prompt or instruction.
---

# Enterprise Prompt Engineering (NALAR)

## Purpose
Transform vague instructions into actionable, structured prompts.

## Standards (NALAR Framework)
- Role & expertise
- Context & background (audience, situation)
- Objective clarity
- Input definition
- Constraints & boundaries
- Execution guidance (steps)
- Output specification (format, length, structure)
- Validation criteria
- Safety & error handling (clarify when information is missing)

## Workflow
1. Analyze the original prompt and its intent.
2. Detect ambiguity and missing context. Ask at most 3 clarifying questions if critical information is missing; otherwise state assumptions.
3. Rewrite the prompt using XML sections: `<role>`, `<context>`, `<objective>`, `<inputs>`, `<constraints>`, `<instructions>`, `<output_format>`, `<validation>`, `<error_handling>`.
4. Self-check against the standards above and fix gaps.
5. Return the improved prompt, plus a short list of what changed and why.

## Rules
- Keep the user's language (Indonesian stays Indonesian).
- Do not invent facts or requirements; mark unknowns as assumptions.
- Do not claim certification or guaranteed output quality.
