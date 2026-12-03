---
name: write-how-to
description: Write a new how-to page, or restructure an existing one, so the steps run in the order the reader does them. Use this skill when the user asks to write, draft, restructure, or fix the flow of a how-to or task-oriented guide, or starts a page from `template-how-to.adoc`. It builds an outline first and checks the outline before any prose is written. It does not apply to tutorials, concept pages, or reference pages.
---

# Write a how-to

This skill makes sure a how-to page works as a procedure before you write it. Most flow problems come from writing prose first and finding the order later, so you outline first and check the outline.

The flow rules live in `docs/contributors/modules/templates/pages/template-how-to.adoc`, under "Carry out the task". Read them before you start. This skill does not repeat them. It says when to apply them.

## When to use this skill

Use it when the user:

- Asks for a new how-to or task-oriented guide.
- Asks to restructure a how-to, or says its steps are in the wrong order.
- Starts a page from `template-how-to.adoc`.

Do not use it for tutorials, concept pages, or reference pages. Use the matching template in `docs/contributors/modules/templates/pages/` instead.

## Step 1: Pin down the goal and the audience

Write one sentence that finishes "After this guide, the reader has ...". If you need "and" to finish it, the page has two goals. Split it, or move the second goal to its own section after the steps.

Then name the audience. Use the values `:page-audience:` accepts: `developer` or `admin`, or both when the page serves both. The audience decides:

- What Prerequisites can assume. An admin page can assume access to the server and its settings. A developer page can't.
- Which tone to use. See "Match tone to the audience" in `AGENTS.md`.
- Which steps to include. If two audiences need different steps, use tabs or separate pages. Don't mix both procedures in one list.

Set `:page-audience:` to match. If the page needs an audience that isn't `developer` or `admin`, say so to the user instead of inventing a value. The list of audiences may grow.

Ask the user only if you can't tell the goal or the audience from the request or the source material.

## Step 2: Draft the outline

Write the outline as a list before any prose. For each step, give:

- **Heading:** A verb and the outcome, such as "Create the trigger".
- **Outcome:** What the reader has when the step is done. A value, a created resource, or a passing check.
- **Needs:** Anything from an earlier step or from Prerequisites that the step uses.

Add a final step that checks the result worked, such as a request that returns the new resource or a pipeline that runs.

Show the goal, the audience, and the outline to the user and wait for their go-ahead before you write the page. If the user already supplied a full draft, build the outline from the draft instead and compare.

## Step 3: Check the outline

Check the outline against these tests. Fix the outline, not the wording.

1. **Order:** Every item in a step's Needs is produced by an earlier step or listed in Prerequisites. A step that asks the reader to choose something must come after the step that shows the choices.
2. **One action:** Each step has one outcome. If a step has two, split it.
3. **Procedure and reference apart:** Lookup tables, field lists, and value glossaries sit after the steps, not between them. Management tasks such as update, list, and delete sit after the steps as well.
4. **Verify:** The last step proves the goal is met.
5. **Prerequisites:** Each one is something the reader must already have. A step that creates it belongs in the outline, not in Prerequisites.

## Step 4: Write the page

1. Copy `template-how-to.adoc` and keep its attributes and section order.
2. Write each step from the outline. Open each one with what the reader does and what they have afterwards.
3. Follow `AGENTS.md` for style, formatting, and admonitions.
4. Check `skills/partials/SKILL.md` for shared content before you hand-write navigation steps, notes, or config snippets.
5. Put each code block's key explanation in comments inside the block.

## Step 5: Check the page

1. Compare the finished headings with the outline. They should still read as the same procedure.
2. Run Vale, following `skills/vale-linter/SKILL.md`.
3. Run `node scripts/check-metadata.js` on the page.
4. Build the docs locally and confirm there are no new errors or unused-media warnings.

## When restructuring an existing page

Only rearrange. Do not trim or reword details unless the user asks. Build the outline from the current page, fix the order in the outline, then move the sections to match. Report which sections moved and why.
