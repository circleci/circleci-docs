---
name: write-how-to
description: Write a new how-to page, or restructure an existing one, so the steps run in the order the reader does them. Use this skill when the user asks to write, draft, restructure, or fix the flow of a how-to or task-oriented guide, or starts a page from `template-how-to.adoc`. It builds an outline first and checks the outline before any prose is written. It does not apply to tutorials, concept pages, or reference pages.
---

# Write a how-to

This skill makes sure a how-to page works as a procedure before you write it. Most flow problems come from writing prose first and finding the order later, so you outline first and check the outline.

The general flow rules are in `docs/contributors/modules/templates/pages/template-how-to.adoc`, under "Carry out the task". Read them before you start. This skill adds the outline and the checks to run before you write the page.

## When to use this skill

Use it when the user:

- Asks for a new how-to or task-oriented guide.
- Asks to restructure a how-to, or says its steps are in the wrong order.
- Starts a page from `template-how-to.adoc`.

Do not use it for tutorials, concept pages, or reference pages. Use the matching template in `docs/contributors/modules/templates/pages/` instead.

## Step 1: Pin down the goal and the audience

Write one sentence that finishes "After this guide, the reader has ...". If you need "and" to finish it, the page has two goals. Split it, or move the second goal to its own section after the steps.

Then name the audience. Take the allowed `:page-audience:` values from `docs/contributors/modules/docs-style/pages/page-attributes.adoc`. The audience decides:

- What Prerequisites can assume. An admin page can assume access to the server and its settings. A developer page can't.
- Which tone to use. See "Match tone to the audience" in `AGENTS.md`.
- Which steps to include. If two audiences need different steps, use tabs or separate pages. Don't mix both procedures in one list.

Set `:page-audience:` to match. If none of the allowed values fits the page, say so to the user instead of inventing one.

Ask the user only if you can't tell the goal or the audience from the request or the source material.

### Plan the testing

If the procedure differs by provider, project type, plan, or Cloud and Server, list every variant before you outline. Say which variants you can test and which you can't. Test each variant you can before you write the page, because testing often changes the content. Record the untested variants in the PR description.

### Check the roles

Prerequisites name the role or access level a step needs, such as Organization Admin. Do not write "permission to..." or "access to...". If the docs don't state the role, find it in the roles and permissions pages or ask engineering. If you can't get an answer yet, tell the user and track the gap in a ticket. Don't write a placeholder into the page without telling them.

## Step 2: Draft the outline

Write the outline as a list before any prose. For each step, give:

- **Heading:** A verb and the outcome, such as "Create the trigger".
- **Outcome:** What the reader has when the step is done. A value, a created resource, or a passing check.
- **Needs:** Anything from an earlier step or from Prerequisites that the step uses.
- **Existing guide:** The page that already covers this step, if there is one. Search the repo for it before you outline. Link to that page instead of repeating its steps.

Add a final step that checks the result worked, such as a request that returns the new resource or a pipeline that runs.

Show the goal, the audience, and the outline to the user and wait for their go-ahead before you write the page. If the user already supplied a full draft, build the outline from the draft instead and compare.

## Step 3: Check the outline

Check the outline against these tests. Fix the outline, not the wording.

1. **Order:** Every item in a step's Needs is produced by an earlier step or listed in Prerequisites. A step that asks the reader to choose something must come after the step that shows the choices.
2. **One action:** Each step has one outcome. If a step has two, split it.
3. **Procedure and reference apart:** Lookup tables, field lists, and value glossaries sit after the steps, not between them. Management tasks such as update, list, and delete sit after the steps as well.
4. **Verify:** The last step proves the goal is met.
5. **Prerequisites:** Each one is something the reader must already have. A step that creates it belongs in the outline, not in Prerequisites.
6. **No duplicated procedures:** If another page already holds the steps, link to it. Put anything new you learned about that procedure into that page, in a separate PR if the change is large. If the guide needs changes to other pages, plan a stack of PRs now.
7. **Sections after the steps earn their place:** Keep a section only if a reader who finished the steps needs it. Put a fact in the step it belongs to. Don't add a section that says what you can't do, or that answers a question nobody asked. If a follow-up task matters, make it a numbered step that links to the relevant guide.
8. **Placeholders:** Don't define each `<value>` in a list. Say to replace the values in angle brackets, and link to the page that explains how to find them, such as `how-to-find-ids.adoc`.
9. **One wording for advice:** State a recommendation once, in the step where it matters. Use "we recommend" on every page. Don't mix in "must" or "never" unless the product enforces it.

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
5. Check for what the factory-bot review flags most:
   - Link text in title case.
   - Advice repeated across steps.
   - Any change that weakens existing guidance. Name it in the PR description.

## When restructuring an existing page

Only rearrange. Do not trim or reword details unless the user asks. Build the outline from the current page, fix the order in the outline, then move the sections to match. Report which sections moved and why.
