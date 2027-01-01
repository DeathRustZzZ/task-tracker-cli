# Graph Report - task-tracker-cli  (2027-01-01)

## Corpus Check
- 19 files · ~15,185 words
- Verdict: corpus is large enough that graph structure adds value.

## Summary
- 99 nodes · 105 edges · 15 communities (11 shown, 4 thin omitted)
- Extraction: 88% EXTRACTED · 12% INFERRED · 0% AMBIGUOUS · INFERRED: 13 edges (avg confidence: 0.81)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `809c664f`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- Project Knowledge Graph
- /graphify
- Task
- github.com/DeathRustZzZ/task-tracker-cli
- What You Must Do When Invoked
- graphify reference: extra exports and benchmark
- graphify reference: query, path, explain
- graphify reference: commit hook and native CLAUDE.md integration
- graphify reference: add a URL and watch a folder
- graphify reference: incremental update and cluster-only
- run
- graphify reference: GitHub clone and cross-repo merge
- graphify reference: transcribe video and audio
- extraction-spec.md
- TestTaskPersistence

## God Nodes (most connected - your core abstractions)
1. `What You Must Do When Invoked` - 12 edges
2. `/graphify` - 11 edges
3. `Task` - 8 edges
4. `graphify reference: extra exports and benchmark` - 8 edges
5. `NewTask()` - 7 edges
6. `run()` - 6 edges
7. `SaveTasks()` - 5 edges
8. `TestTaskStorageRoundTrip()` - 5 edges
9. `graphify reference: query, path, explain` - 5 edges
10. `LoadTasks()` - 4 edges

## Surprising Connections (you probably didn't know these)
- `run()` --calls--> `NewTask()`  [INFERRED]
  main.go → internal/task/task.go
- `TestTaskPersistence()` --calls--> `run()`  [INFERRED]
  main_test.go → main.go
- `run()` --calls--> `LoadTasks()`  [INFERRED]
  main.go → internal/storage/storage.go
- `run()` --calls--> `SaveTasks()`  [INFERRED]
  main.go → internal/storage/storage.go
- `Project Knowledge Graph` --conceptually_related_to--> `Task Tracker CLI`  [INFERRED]
  AGENTS.md → README.md

## Import Cycles
- None detected.

## Communities (15 total, 4 thin omitted)

### Community 0 - "Project Knowledge Graph"
Cohesion: 0.22
Nodes (9): Graphify, Graphify Incremental Update, Project Knowledge Graph, Structural Lookup, Go Standard Library, Local JSON Storage, roadmap.sh Task Tracker Challenge, Task Management (+1 more)

### Community 1 - "/graphify"
Cohesion: 0.18
Nodes (10): For /graphify add and --watch, For /graphify query, For the commit hook and native CLAUDE.md integration, For --update and --cluster-only, /graphify, Graphify Cloud (hosted), Honesty Rules, Interpreter guard for subcommands (+2 more)

### Community 2 - "Task"
Cohesion: 0.27
Nodes (10): FindTaskIndex(), NewTask(), T, TestFindTaskIndex(), TestNewTask(), TestNewTaskUniqueIDs(), Status, Task (+2 more)

### Community 4 - "What You Must Do When Invoked"
Cohesion: 0.13
Nodes (15): Part A - Structural extraction for code files, Part B - Semantic extraction (parallel subagents), Part C - Merge AST + semantic into final extraction, Step 0 - GitHub repos and multi-path merge (only if a URL or several paths), Step 1 - Ensure graphify is installed, Step 2.5 - Video and audio (only if video files detected), Step 2 - Detect files, Step 3 - Extract entities and relationships (+7 more)

### Community 5 - "graphify reference: extra exports and benchmark"
Cohesion: 0.22
Nodes (8): graphify reference: extra exports and benchmark, Step 6b - Wiki (only if --wiki flag), Step 7 - Neo4j export (only if --neo4j or --neo4j-push flag), Step 7a - FalkorDB export (only if --falkordb or --falkordb-push flag), Step 7b - SVG export (only if --svg flag), Step 7c - GraphML export (only if --graphml flag), Step 7d - MCP server (only if --mcp flag), Step 8 - Token reduction benchmark (only if total_words > 5000)

### Community 6 - "graphify reference: query, path, explain"
Cohesion: 0.33
Nodes (5): For /graphify explain, For /graphify path, graphify reference: query, path, explain, Step 0 — Constrained query expansion (REQUIRED before traversal), Step 1 — Traversal

### Community 7 - "graphify reference: commit hook and native CLAUDE.md integration"
Cohesion: 0.40
Nodes (4): For git commit hook, For native CLAUDE.md integration, graphify reference: commit hook and native CLAUDE.md integration, Source-read freshness

### Community 8 - "graphify reference: add a URL and watch a folder"
Cohesion: 0.50
Nodes (3): For /graphify add, For --watch, graphify reference: add a URL and watch a folder

### Community 9 - "graphify reference: incremental update and cluster-only"
Cohesion: 0.50
Nodes (3): For --cluster-only, For --update (incremental re-extraction), graphify reference: incremental update and cluster-only

### Community 10 - "run"
Cohesion: 0.29
Nodes (8): go_pkg_fmt, LoadTasks(), SaveTasks(), T, TestSaveTasksReplaceFailure(), TestTaskStorageRoundTrip(), main(), run()

### Community 14 - "TestTaskPersistence"
Cohesion: 0.67
Nodes (3): T, TestCLI(), TestTaskPersistence()

## Knowledge Gaps
- **48 isolated node(s):** `github.com/DeathRustZzZ/task-tracker-cli`, `Usage`, `What graphify is for`, `Step 0 - GitHub repos and multi-path merge (only if a URL or several paths)`, `Step 1 - Ensure graphify is installed` (+43 more)
  These have ≤1 connection - possible missing edges or undocumented components.
- **4 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `What You Must Do When Invoked` connect `What You Must Do When Invoked` to `/graphify`?**
  _High betweenness centrality (0.050) - this node is a cross-community bridge._
- **Why does `/graphify` connect `/graphify` to `What You Must Do When Invoked`?**
  _High betweenness centrality (0.041) - this node is a cross-community bridge._
- **Why does `run()` connect `run` to `Task`, `TestTaskPersistence`?**
  _High betweenness centrality (0.028) - this node is a cross-community bridge._
- **Are the 5 inferred relationships involving `NewTask()` (e.g. with `TestSaveTasksReplaceFailure()` and `TestTaskStorageRoundTrip()`) actually correct?**
  _`NewTask()` has 5 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/DeathRustZzZ/task-tracker-cli`, `Usage`, `What graphify is for` to the rest of the system?**
  _48 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `What You Must Do When Invoked` be split into smaller, more focused modules?**
  _Cohesion score 0.13333333333333333 - nodes in this community are weakly interconnected._