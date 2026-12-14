# AI Delivery

How this repo uses agents to move a requirement from documents to deploy-readiness, without treating chat self-report as proof.

## Language

**Delivery Gate**:
A machine-checkable stage in the seven-stage delivery sequence whose pass/fail comes only from the **Delivery CLI**. A passing stage continues into the next one. The first failure names the stage that caused it (`cause_stage`) and restarts there. A second consecutive failure of the same stage stops for a human to choose where to restart.
_Avoid_: Soft checkpoint, vibe check, UI green light

**Delivery CLI**:
The TypeScript evaluator under `scripts/delivery_workflow` that prints stage results, `next_action`, and `all_passed`.
_Avoid_: Gate UI, static preview, Go summarize-without-run

**RD**:
A formal requirement package under `doc/rd/`, including requirement, tech design, progress, and workflow evidence files.
_Avoid_: Ticket folder, scratch feature, GitHub issue

**Scratch Work**:
Disposable Agent construction artifacts under `.scratch/<feature>/` (spec, tickets, wayfinder maps) used during a build session.
_Avoid_: RD, formal requirement, source of delivery truth

**Skill**:
An on-demand procedure (`SKILL.md`) that tells an agent how to do one job; it does not by itself prove a **Delivery Gate**.
_Avoid_: Workflow engine, harness, gate

**Ask Matt**:
The router Skill that recommends which Matt engineering Skill or flow to use next.
_Avoid_: Delivery CLI, poteto-mode

**Poteto Mode**:
The pstack single-entry Skill that picks a playbook from a stated goal, completion bar, and required runtime evidence.
_Avoid_: Delivery CLI, Ask Matt

**All Passed**:
The **Delivery CLI** report that every **Delivery Gate** succeeded. The last gate means the development branch was pushed to the remote and merged into the default branch. It does not mean production was released.
_Avoid_: Shipped, released

**Main Agent**:
The single agent that drives one **RD** through the **Delivery Gates**. It runs the **Delivery CLI**, keeps `workflow-context.md`, and decides whether to go on or redo an earlier stage. It does not write the stage work itself.
_Avoid_: Orchestrator, coordinator

**Stage Agent**:
A fresh agent the **Main Agent** creates for one stage, given only that stage's files and rules. It returns a fixed-format result and never runs `next`.
_Avoid_: Subtask, worker

## WeChat minigame

**WeChat Minigame**:
A game that runs in the WeChat mini-game runtime (developer tools or the WeChat client), not a page on the product wall.
_Avoid_: Casual Game Page, wall demo, `/casual-game`

**Casual Game Page**:
The product-wall web demo of a 2048-style merge game; this RD removes it rather than treating it as a **WeChat Minigame**.
_Avoid_: WeChat Minigame

**Fake IAP**:
A locally stored unlock (for example skins or an ads-removed flag) that does not charge money and does not call WeChat pay.
_Avoid_: Midas, real IAP, WeChat pay

**一日县政**:
The **WeChat Minigame** loop in which the player is a Ming county magistrate and spends one game-day on timed court work. It is not a merge game.
_Avoid_: 2048, synthesis promotion, Casual Game Page

**行动点**:
The limited number of court actions available during one game-day of **一日县政**.
_Avoid_: stamina for combat, energy for a merge game

**四维**:
The four scores carried from one game-day to the next in **一日县政**: 民心, 完粮, 积案, and 清誉.
_Avoid_: combat power, merge score
