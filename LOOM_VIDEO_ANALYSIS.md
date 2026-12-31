# Loom Video Analysis — historical AI Factory reference

> **Scope note:** this is a historical analysis of a separate self-hosted AI Factory demo. Its projects, costs, token counts and dashboard values are **not UOSA network telemetry** and are not used as current UOSA launch metrics. See [TECHNICAL_LAUNCH_PLAN.md](TECHNICAL_LAUNCH_PLAN.md) for the current technical status.

**URL:** https://www.loom.com/share/b1fe366dd64d4fab88bc29f8f92842be
**Title:** AI Task Factory
**Author:** Iurii Badalov (Rooter)
**Duration:** 10:18
**Recorded:** 2026-10-28, Windows (Windows Taskbar visible, `factory.internal.codestrong.io`)

---

## What the Video Shows

A working demo of a **self-hosted AI software factory** (v0.8.0) at `factory.internal.codestrong.io`. The narrator (Iurii) walks through the full system live, showing real projects, agents, and metrics; quoted narration is translated into English below.

### 1. Projects (9 visible in sidebar)
| Project | Purpose |
|---|---|
| Amazon SP API CLI | Communicate with Amazon via their API |
| eBay CLI | CLI tool for eBay account |
| Etsy CLI | CLI tool for Etsy account |
| Walmart CLI | CLI tool for Walmart |
| **Factory** | The factory itself — **self-modifying** ("The factory writes itself") |
| BOTC Training | — |
| Hermes Agent | — |
| Jaeger | — |
| Product Photo Generator | — |

### 2. Task Pipeline (per project)
Status flow: **Backlog → Triage → Todo → Plan → Implementation → Review → Approved/Rejected → Merge → Merged**

- Tasks have **prerequisites** (blocked by other tasks; factory respects dependency order)
- Each task has: code written, status, which agents worked on it, code changes for merge
- **Triage**: 3 LLM instances evaluate whether a new task should be done at all
- **Human status**: when the LLM can't proceed, it flags a task as `human` and asks questions via a modal — the user answers and the agent continues

### 3. Agents
- **PiAgent** — the agent runtime, runs as separate background processes for parallelism
- **8 agents** currently active (hardware limit; plans to scale to ~20)
- Typically only 2–3 run simultaneously (not enough parallel tasks to justify more)
- Each agent has: model assignment, token count, skill set, limits
- **Pause All** button — stops launching new agents, lets existing ones finish (used for upgrades)

### 4. Models & Providers
| Model | Used for | Notes |
|---|---|---|
| DeepSeek | Primary code writing | 1.7B tokens / 7 days = **$35** |
| Qwen | Planner agent | "Following your recommendation, I tried Qwen... I do not see a difference between Anthropic and Qwen" |
| Anthropic Claude Opus 5.5 | **Judge** (evaluation) | 200K max input tokens, $1–2 per evaluation |
| Anthropic Claude Sonnet 5.5 | Worker (seen in evaluation screenshot) | — |
| OpenRouter | Balance: **$60** remaining | Provider for some models |

**Key cost insight:** DeepSeek at $35 for 1.7B tokens vs Anthropic at $185 for 300M tokens. The narrator is shifting away from Anthropic for bulk work because it's expensive.

### 5. Merges & Builds (CI/CD)
- **Merges**: code changes auto-merged into the main git repo
- **Builds**: compile checks + test runs triggered on code changes (during writing AND on merge) to verify nothing is broken
- Integrations: **ForgeJoy** (GitHub-like VCS), **Woodpecker** (CI builds), CircleCine (unused)

### 6. Usage Dashboard
- **$250 spent in last 7 days** ($185 Anthropic, $35 DeepSeek, rest misc)
- Per-day breakdown chart
- Most expensive tasks tracked (one task cost ~$2 to fully complete)
- Token counts per agent

### 7. Evaluation System
- LLM-as-judge: after an agent run, Opus 5.5 scores the run (0–100) and gives feedback
- Example seen: **Score 78** — "Change recommended" — feedback: agent didn't read AGENTS.md, didn't verify 409/422 mapping. Cost: $0.25, 42,876 input tokens.
- Judge prompt: "Judging a run in Factory" — rubric-based, receives shared frame + task record
- **Not fully automated yet** — evaluations are selective (too expensive to run on every agent run)

### 8. Settings
- Per-agent: model, limits, skills, instructions
- **Versioning**: instructions saved with version history (rollback if something breaks)
- Instructions: extensive per-agent prompts; narrator asks LLM to improve them
- Providers: all 3 configured but not heavily tuned
- Integrations: ForgeJoy, Woodpecker, CircleCine, Webhooks from **Linear**

### 9. Task Backend
- **Linear** is the task store — webhooks push task updates to the factory
- "It is better to use existing infrastructure than to describe your own" (use existing infrastructure rather than build your own)

### 10. Chat
- Chat interface to communicate with the factory
- Shows active agent launches
- "Leave it running overnight, wake up — a lot has already been done" (leave it running overnight, wake up to completed work)

---

## Key Technical Takeaways

1. **Self-modifying system**: The Factory project is in its own project list — the factory writes its own code. This is the "self-improving loop."
2. **Pragmatic model routing**: Cheap models (DeepSeek, Qwen) for bulk code, expensive models (Opus) only for evaluation/judging. Cost-aware by design.
3. **Dependency-aware scheduling**: Tasks block each other; the factory respects topological order.
4. **Human-in-the-loop escalation**: `human` status + question modal when the LLM is stuck. Not fully autonomous — designed for supervised autonomy.
5. **CI/CD integrated**: Builds run on every change; merges are gated by build success.
6. **LLM-as-judge with cost control**: Evaluations are selective (expensive), not per-run. Score + feedback + suggested agent instruction changes.
7. **Use existing infra**: Linear for tasks, ForgeJoy for VCS, Woodpecker for CI — not building everything from scratch.
8. **Scale is modest but real**: 8 concurrent agents on consumer hardware, ~250K tokens/week, $250/week spend.

---

## Relevance to UOSA

| UOSA Concept | Factory Pattern |
|---|---|
| UOSA Agent (node) | PiAgent (background process, parallel) |
| UOSA Hub (orchestrator) | Factory control plane (task pipeline, scheduling) |
| Federated fine-tuning | Not present — Factory is for code, not ML |
| Data sovereignty | Self-hosted (`factory.internal.codestrong.io`) |
| Consumer hardware | 8 agents on local machine |
| Model routing | DeepSeek/Qwen for work, Opus for judge |

**Directly applicable patterns:**
- Task pipeline with status flow + prerequisites
- Agent lifecycle (launch, run, report, evaluate)
- CI/CD gating (build before merge)
- Human-in-the-loop escalation
- Cost-aware model routing
- Self-hosted control plane
- LLM-as-judge for quality (selective, not per-run)

**Not present in Factory (UOSA differentiator):**
- No ML model training/fine-tuning
- No federated learning
- No credit/token economy
- No multi-node network (single machine)
