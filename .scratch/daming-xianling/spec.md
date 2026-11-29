Status: ready-for-agent

# 《大明县令》一日县政

正式需求在 RD《大明县令》（方案 A：一日县政）。本文件是构建用的 Scratch Work，不代替那份 RD。

## Problem Statement

玩家要在微信小游戏里当一天知县，按时辰把行动点花在早堂和中堂上，日结后把四维带到下一天。仓库里的微信工程还是空壳，作品墙上的超休闲页是另一款合并游戏，不能当作这个微信小游戏。没有正式 AppID、流量主和支付商户，所以这版必须在不登录、不看广告、不付钱的情况下玩完首日，并在关掉再打开后还在同一天。

## Solution

玩家打开微信小游戏，看到第几天、当前时辰、行动点、四维、家资和待办。首日必须按点卯、早堂比较、中堂放告、日结做完，不能跳。之后可以在早堂办公文和比较，在中堂放告并审唯一的「户婚纠葛」。行动点每天 8 点，每 30 分钟回复 1 点，离线也算，到 8 为止；用完只能等，或者敲过堂鼓进入下一段并日结。进度只存在本机。作品墙不再提供那款合并小游戏，也不再留「微信小游戏」分类。

## User Stories

1. As a player, I want to see which game-day I am on, so that I know this is 一日县政 and not a single endless board.
2. As a player, I want the day to start in the morning court, so that I begin with roll call, documents, and the grain comparison.
3. As a player, I want a drum that moves me from morning court to midday court, so that I can open the next hall without waiting for a real clock.
4. As a player, I want a second drum that moves me from midday court to settlement, so that I can close the day.
5. As a player, I want the drum to keep my unused 行动点, so that skipping ahead is not a way to refund actions.
6. As a player, I want roll call once each game-day for free, so that opening the yamen does not spend 行动点.
7. As a player, I want a second roll call the same day to do nothing, so that I cannot farm it.
8. As a new player, I want the first to-do to be roll call, so that I cannot start with a case or a settlement.
9. As a new player, I want comparison to be the to-do immediately after roll call, so that the first real court act is the grain comparison.
10. As a new player, I want filing complaints to be the to-do after comparison, so that I learn midday court before I can settle.
11. As a new player, I want settlement to be the to-do after filing, so that the first day ends on a deliberate close.
12. As a new player, I want document signing, the case, and settlement to be refused before their turn, so that the first day has one path.
13. As a new player, I want the case to stay locked until that first settlement, so that I am not asked to judge before I know the loop.
14. As a returning player, I want all morning and midday acts available after the first settlement, subject to phase and 行动点, so that later days are not a second tutorial.
15. As a player, I want each document to offer 准发, 驳回, and 请示, so that there is no single option that only improves everything.
16. As a player, I want 准发 on a grain document to raise 完粮 by 4, so that approving the petition helps the tax.
17. As a player, I want 驳回 to lower 积案 by 5 and 民心 by 3, so that refusing work clears cases and angers people.
18. As a player, I want 请示 to raise only 清誉 by 2, so that asking the prefecture is safe but not a gain on every score.
19. As a player, I want document signing to spend 1 行动点, so that paperwork is limited like other court work.
20. As a player, I want one grain-shortfall comparison with 严比, 宽限, and 差役督催, so that tax collection is a tradeoff.
21. As a player, I want 严比 to raise 完粮 by 16 and lower 民心 by 7, so that harsh collection is visible.
22. As a player, I want 宽限 to lower 完粮 by 8 and raise 民心 by 8, so that mercy reverses the harsh choice.
23. As a player, I want 差役督催 to raise 完粮 by 8 and lower 家资 by 5, so that sending runners costs the magistrate's own money.
24. As a player, I want comparison to spend 1 行动点.
25. As a player, I want filing complaints to add 3 slips and raise 积案 by 3, so that accepting plaints creates backlog.
26. As a player, I want filing to spend 1 行动点.
27. As a player, I want the only case to be 户婚纠葛, so that this version does not pretend to have a case library.
28. As a player, I want 判离 to raise 清誉 by 6, lower 民心 by 4, and lower 积案 by 1.
29. As a player, I want 判和 to raise 民心 by 6, lower 清誉 by 3, and lower 积案 by 1.
30. As a player, I want 拒贿严断 to raise 清誉 by 8, lower 民心 by 2, and lower 积案 by 1.
31. As a player, I want every case verdict to lower 积案 even when the slip box is already empty, and to lower the slip box only down to zero.
32. As a player, I want the case to spend 2 行动点, so that a trial costs more than filing.
33. As a player, I want no option on any event to raise 民心, 完粮, 积案, and 清誉 together.
34. As a player, I want each of the four scores to stay between 0 and 100 after every act.
35. As a player, I want a new game to start at day 1, morning court, 8 行动点, all four scores at 60, 家资 100, and an empty slip box.
36. As a player, I want settlement to keep the four scores, add one to the day, return to morning court, set 行动点 back to 8, and clear today's roll call.
37. As a player, I want settlement to restart the regen clock, so that the new day does not immediately gain points from the previous day's wait.
38. As a player, I want court buttons to do nothing when they cost more 行动点 than I have.
39. As a player, I want the drum and settlement to remain available at 0 行动点, once the phase and the first-day gate allow them.
40. As a player, I want no rewarded-ad control anywhere in this loop, so that a missing ad account does not block play.
41. As a player, I want 1 行动点 back after 30 minutes, including while the game is closed, and never above 8.
42. As a player, I want two intervals to add 2 points, and a partial interval to add none.
43. As a player, I want the real-world clock to refill 行动点 only, so that a calendar day does not by itself start the next game-day.
44. As a player, I want the to-do during a free day to point at a document in the morning and, at midday, at the case when slips remain and otherwise at filing.
45. As a player, I want the to-do in the settlement phase to point at settlement.
46. As a player, I want the hall to show only morning court, midday court, and settlement, so that late court, night study, the accounts office, and the evaluation board are not fake doors.
47. As a player, I want the game to remember day, phase, 行动点, regen time, four scores, 家资, slips, today's roll call, and the four tutorial flags on this device.
48. As a player, I want to quit and reopen onto that same save, apart from regen that accrued while I was away.
49. As a player, I want a missing, unreadable, or unknown-version save to start a new game instead of a blank screen.
50. As a player, I want out-of-range 行动点 and scores in a save to be clamped when read.
51. As a player, I want to play this in WeChat developer tools with a test AppID and not be asked to publish.
52. As a visitor on the product wall, I want the 微信小游戏 category and the Casual Game Page to be gone, so that the merge demo is not offered as this game.
53. As a visitor, I want every other wall category to keep working after that removal.
54. As a player, I want court copy to read as a historical pastime, so that it does not promise real-world promotion or wealth.

## Implementation Decisions

- The playable product is a WeChat Minigame on the existing Cocos Creator 3.3.2 project. Do not add a second engine or a second minigame tree.
- One pure reducer is the only gameplay module. It accepts the current save, one player action, and the current time, and returns the next save. The hall UI calls it. The wall cleanup does not.
- Actions are roll call, sign document, compare grain, file complaints, judge the marriage case, sound the drum, and settle. The document and comparison and verdict choices are part of the action, not hidden UI state.
- Regen is applied from the save's last regen timestamp to the time argument before the action is priced. Settlement sets 行动点 to 8 and sets that timestamp to now, instead of adding a regen on top.
- The first-day gate is four flags on the save: roll call, comparison, filing, settlement. The next required act is the first flag that is still false. After settlement has been done once, the flags no longer block later days. Roll call still happens once per game-day.
- Morning acts are refused outside morning court. Midday acts are refused outside midday court. The case is also refused until the first settlement flag is true. The drum is the only way to change phase, and it never refunds 行动点.
- Starting numbers and every delta are the tables in the RD. They live in one configuration the reducer reads, so the UI does not repeat them. A new save uses those starting numbers.
- Scores clamp to 0–100. Slip count never goes below 0. 积案 still changes when the slip box is empty. 家资 may go down and is not clamped to the four scores.
- The save is one local JSON document, version 1, under a single key for this game. There is no account and no HTTP API. A bad document or a version other than 1 is discarded for a new save. Out-of-range numbers are clamped on read.
- The hall shows day, phase, 行动点, the four scores, 家资, slip count, the current to-do, and the legal actions. It has three tabs only: morning, midday, settlement. It builds its controls in code on the existing entry scene.
- Removing the Casual Game Page means deleting that page, its route, and the whole product-wall category whose only item was that page. Other categories stay.
- This spec does not add WeChat login, rewarded ads, a monthly card, late court, night study, the livelihood board, or the evaluation ranking.

## Testing Decisions

- A good test calls the reducer or the save reader with a save, an action, and a time, and asserts the save that comes back. It does not assert how the UI is built, and it does not need Cocos or WeChat running.
- Test the external behavior from the user stories: first-day order, each delta, the ban on raising all four scores at once, clamping, drum not refunding, zero 行动点, regen including a partial interval and the cap, settlement resetting the day, the case lock, and a corrupt save becoming a new game.
- There is no prior minigame test suite. Follow the repo's existing pure TypeScript tests that run without a browser. Do not add component tests for the hall or the wall.
- The wall removal and a full first day inside WeChat developer tools stay manual checks. They are not part of this seam.

## Out of Scope

- WeChat login, cloud save, rewarded video, a monthly card, Midas, and any Fake IAP from the old merge page.
- Late court, night study, the livelihood indicators, the weekly evaluation board, extra cases, clerks, costumes, and publishing.
- A second copy of the loop on the product wall.
- Retention, ad-impression, and tutorial-completion targets from the source proposal.
- Delivery Gate evidence. Passing these tests does not by itself mean All Passed.

## Further Notes

- The source proposal's full P0 includes login and ads. This slice dropped them because acceptance is a test AppID in developer tools, not a store submission.
- Game-days advance only on settlement. The phone's local clock is only the regen clock.
- Glossary terms for this work are WeChat Minigame, Casual Game Page, 一日县政, 行动点, and 四维.
