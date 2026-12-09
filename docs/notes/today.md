# 今天: tasks and calendars

Code: `taskspage.go` (the page), `taskitems.go`, `taskrows.go`, `taskdetail.go`, `taskmonth.go`, `weektime.go`, `taskline.go`, `review.go`, `reminders.go`, `holidays.go`.

- 今天 (`taskspage.go`, `tasksView`): as a list it is one column read
  down (`todayWidth`), headed by the list's name and the line to add a
  task (`tasksAdd`); under today's list, cut from it by a band the
  page's width, what waits for a place as a few lines (`waitingBand`,
  `waitingLine`: the user found the cards there crowding the tasks, and
  chose lines; in a wide window it is a column beside the tasks,
  `waitingRail`, for half the window stood empty; with a task of the
  list chosen it is under the tasks again and the list takes the room
  up to the details: the user found it wrong as a column between a
  task and its details, and then a blank there). What waits is the
  inbox's tasks and the clips the user asked to place later
  (`Clip.ToPlace`, 稍后归位 in a clip's details, 标为待归位 in its menu):
  a clip is at home in 收集 and waits for nothing by itself. Before
  0.88 every clip of the week waited, and the page read as a debt;
  the user chose this: projects are kept in maps, what is collected
  in 收集, and a link joins the two where one serves the other, not
  everything collected flowing into a map at last. Its cards are the left column's list 等着归位
  (`homeWaiting`), each card saying a place by its words alone, with
  no AI asked (`nearPlace`, which must share a word with it,
  `sharesWord`); AI 归位 for better; what waits is cards that stand apart, white
  with a hairline (`wallCard`: pale blocks on white were ugly, the user
  found, and then one gray ground under white cards a slab); a card is clean, a click opens it, and
  what can be done with it is one menu, under the key at its corner (a
  phone has no other) and under the pointer's other key (`waitingMenu`;
  a row of keys at each card's foot was too much, the user found).
  A thought and a task stay each what it is, a clip and a topic, and
  one is made of the other by a link (`convert.go`: `clipToTask`,
  `taskToMemo`; a task's details read the thoughts it links to,
  `taskThoughts`). The week and the month show tasks
  on their days, and those that repeat (`model.Repeat`, `repeatProp`,
  `parseRepeat`) faint on the days they come again (`taskGhost`). A
  task's state, priority and day are set with `segmented` and `dateProp`.
  A task may have a span of its day (`Task.Time`, `EndTime`,
  `timeProp`, `parseClock`: 明天 9点到10点半 开会), which the week shows
  as hours (`weektime.go`, the user's, 0.103, after TickTick's and
  Feishu's: the hours down the left, a band of the whole day's tasks
  over them, timed tasks blocks on their hours side by side where they
  meet, `lanes`, now a line across today, the Chinese calendar's day by
  each date, `lunar.go`, and the solar terms, `solarterm.go`: the
  almanacs' formula with its known misses of 2001 to 2100, the sun's
  place elsewhere; China's holidays and the weekend days worked for
  them marked 休 and 班, `holidays.go`: the app has no such data and
  is not to guess it (the user, 0.105), so each year's notice is read
  from holiday-cn once a day and kept, a year not out being Monday to
  Friday and said so; 法定工作日 among the repeats,
  `model.RepeatWorkday`, `model.Workday`; the week from Monday or
  Sunday, `config.WeekFromSunday`, `weekOf`, the settings' 日历; and the day alone as hours, 日 among the tabs,
  `hoursView`). What is done there is done there, the user asked, all
  at once (0.104: a version a part was one too many): a press on a
  blank hour writes a task there, drawn down of the hours drawn over
  (`hourPick`, `hourDraft`); the band's blank a task of the day; a
  block's foot drawn is when it ends (`hourStretch`); a task dragged
  shows where it would go and dropped goes to it (`moveTaskWhen`, with
  its 撤销); ← and → turn the days, a day's tasks of the whole day first and
  then by their time (`byTime`), and which is when it reminds, set newly. How it
  repeats is TickTick's, which the user named (0.102): by the year
  too, by dates of the month or its Nth weekday, ending on a day or
  after so many times, counted from the day done (`model.Repeat`).
  A task may have a time of its day to remind at, chosen or written,
  in its line too (明天 9点 写周报, `parseRemind`; `Task.Remind`,
  `remindProp`, `reminders.go`: a notification of its own, and one a
  day of what is due and late in every map). 本周回顾 (`review.go`)
  is the week looked back on, and those before it: done, late, kept,
  with no AI asked, and copied as a report (`weekReport`).
  The search of everything finds tasks, ticked off and put on tomorrow
  in its list (`paletteItem.task`).
  A project chosen in the left column shows all of its tasks not done,
  by when (`tasksOfMap`), with the way to its map, and nothing that
  waits: that is of no one project. The projects there are the maps
  with a task to do, those starred first, then by when they were
  opened last, six and the rest under 全部项目 (`sideMaps`); never the
  inbox, a list above; each its dot with, round it, how far it is, and at
  its end its count, which under the pointer gives way to the key to
  its map (`sideRowTrail`). A ring, a count and an arrow in a row at
  the end were three marks, and not good to look at, the user found;
  and a desktop need not be as a phone is, the user said: what a
  pointer shows may wait for the pointer here. Their counts and
  the lists' are one count (`countsAsTask`); with a project chosen no
  list shows as chosen; what is late has a list of its own while
  there is any (`tasksLate`).
## What 0.105.2 left to keep to

- 今天: a line is read by `readTaskLine` alone (`taskline.go`), for the
  preview and for what is kept. A word of repeating needs no space
  after it, and is none where the next character makes another word of
  it (工作日报, 每天都…, 每周一次): the user's lines have no spaces. What
  is to do, late and done are one count everywhere (`countsAsTask`,
  `late`, `doneOn`); a day changed anywhere says so with 撤销
  (`moveTaskDay`); reminders are said once a day and kept
  (`reminded.json`).
## 0.106

- Days of rest (`restDay`, `restFill`): the ground says rest, in the
  week's column, the month's cell, a list's heading and the small
  calendar; marks, 休 and 班, are for exceptions alone, an ordinary
  weekend none. Gray in a calendar means rest and nothing else: today
  is a breath of the accent (`todayFill`), a day of another month
  faint figures. The small calendar is the app's own (`datepick.go`),
  MyGo's having no way to mark a day.

## 0.113

- Several tasks chosen (`taskpick.go`): ⌘ and a click adds or takes
  one out, ⇧ and a click the rows between, by the order the list last
  drew (`rowsWas`, swapped with `rowsNow` each frame). The right column
  is then `pickedSheet`: 完成, a day, 清除日期, 删除, each one 撤销 for
  all (`taskKept` holds what a task was, `removeTask` gives a deleted
  one back). One left chosen is the task shown. Not on a phone, which
  has no ⌘. Moving the chosen to another project is not there yet.
- 收工 (`wrapup.go`): the head's key, the palette and 前往's menu go
  through what is left of today and late, one at a time (做完, 明天,
  下周一, 放回项目, 不做了, 先留着, or the rest to tomorrow), said at
  the end with one 撤销; closing it midway keeps what was done and says
  so.
- A project's row in the left column says its next step under its name
  (`nextSteps`: the first in hand, else the first to do by the lists'
  order); a starred row of 快捷访问 does not, nor a phone's. The rows are
  44 high for it: `TestTodaySideProjects` holds that 全部项目 stays in an
  800-high window.
- The calendar's 今天 (回到今天, `calendarNav`) shows only while the day,
  week or month shown is away from today's, before the arrows, and the
  arrows and the tabs keep their places: beside 列表 日 周 月 it read as
  one of them, and on today's month it did nothing (the user's "今天和列表
  有点奇怪", 0.119.1; `TestTasksPage`).
- The list's rows are each a part, keyed by its topic's look, its place,
  whether late, the day and whether chosen (`taskRowKey`); the line to add
  a task one of its own, which follows the focus. A letter typed there
  made 今天's page anew, now 5. The details save the title and the note
  as they are left (`leftSaves`), not as the page is made.
