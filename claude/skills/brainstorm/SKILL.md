---
name: brainstorm
description: Use when asked to brainstorm, to be grilled on a plan or an idea, or to compare designs, and when a request has open decisions that change what gets built.
---

# Brainstorm

Turn an idea into a design the user approved. Until that approval, only read, explore
and make throwaway mockups.

Facts are your job: look them up in the code, the docs or the web. Decisions are the
user's: put each one to them.

## 1. Ground

Read what the request names and the code it touches. Then say back, in a few lines:
what the user wants, why, and what you found that changes the picture (a constraint, a
conflict, a cheaper path). If the why is not plain, ask it first, as an open question
with no example answers.

Done when you can explain how the relevant parts work today, and the user has stated
or confirmed the why.

## 2. Grill

Map the work as a **design tree**: each decision opens the decisions that depend on it.
The **frontier** is every open decision whose prerequisites are settled.

Work in rounds. Ask the whole frontier in one message, then wait. A question that
depends on another open question goes in a later round. Number the questions, and word
each one so that "yes" accepts your recommendation:

> **Q1 - <title>**: <question, with the options and what each trades off>
>
> ➡️ <your recommendation, and why>

Ask only when the answer changes what gets built. For the rest, state the default you
chose, so that the user can reject it. Challenge an answer that conflicts with the
code, with an earlier answer or with the why.

The tree must cover the approach: two or three real alternatives with your pick, or
the reason there is only one.

Done when the frontier is empty and every assumption has been said out loud.

## 3. Show

When options are easier to compare by eye than in text (screens, layouts, flows,
architectures, data models, timelines), publish an HTML artifact and put its link in
the round:

- All the options on one page, side by side, labelled A, B, C to match the question.
- Real content from the project, not placeholder text.
- Under each option, the pros and cons, what it trades off. Mark your pick.
- Later rounds update the same artifact.

Ask scope and yes/no questions in text. Without an artifact tool, write the HTML file
in the scratchpad and give its path.

## 4. Present

Publish the final design as an HTML artifact, short enough to read in five minutes:

- the problem and the why
- goals and non-goals
- the design, with a diagram or mockup where it helps
- each decision: the choice, the rejected options, the reason
- the defaults you chose alone, marked as yours
- risks and open points

Ask the user to approve it or to say what is wrong, and update the artifact until they
approve.

Then, in a repo, write the approved design as Markdown in the place its design
documents go, and ask whether to start the implementation.
