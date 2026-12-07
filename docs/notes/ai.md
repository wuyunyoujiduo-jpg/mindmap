# The AI assistant

Code: `ai.go` (the conversation and what is sent), `aipanel.go`, `aiedits.go`, `aiactions.go`, `libchat.go`, `aiprojects.go`, `deepseek.go`, `chats.go`.

## What 0.105.2 left to keep to

- AI: each question brings the map, and the one before keeps a line in
  its place (`dropSnapshot`); a stream ends by ninety seconds of silence,
  not by a time (`watchIdle`).
- 0.112.1, the AI and all the projects (`aiprojects.go`, the user's
  "先做第2条" of a reading from the app's aims, the user saying it is
  mainly for their own use): the AI found other maps by a word and read
  one (`search_maps`, `read_map`) and had nothing to say which projects
  were stuck by. `list_projects` is every map with its tasks counted,
  `list_tasks` the tasks of all of them, answered by the app as the
  library's tools are; asked on 今天 or 项目 a question brings the
  projects (`aiOnProjects`, `projectsSnapshot`; it brought what 收集
  holds), in a conversation of its own (`chatKey`). The figures are the
  pages' (`taskItems`, `countsAsTask`, `late`, `doneAt`), never counted
  another way; a map's last change is its topics' (`Node.Changed`), its
  file's being the sync's. It proposes no edit there: a map is changed
  with the map open.

At 0.113 a topic's menu asks the AI of it (`askAboutTopic`): the scope
is the topic's subtree (`scopeSubtree`), the header names the topic, the
field takes the keys at once (`ai.focus`, used once), and the empty
state's 试着问 are of the topic (`topicAsks`).
