# MVP Design (Simple)

## Goal
Run a workflow made of steps, where each step is a **downloaded binary** that follows a **standard input/output contract**.

---

## 1) Block Contract (like “LSP messages”)
Each block is an executable that obeys:

- **stdin:** JSON input  
- **stdout:** JSON output  
- **stderr:** logs  
- **exit code:** `0` success, `!=0` failure

This makes any software “speak the same language”.

---

## 2) Registry (where blocks live)
A simple place to fetch blocks from (GitHub Releases):

- `manifest.json` (metadata + sha256)
- the binary for your OS/arch

Runtime must:
- download
- verify sha256
- cache locally

---

## 3) Workflow Spec (DAG)
A workflow is a list of steps with dependencies:

- `id`
- `block: name@version`
- `needs: [...]` (optional)
- `with: {...}` (inputs, can reference previous outputs)

Steps can reference prior outputs like:
- `${steps.fetch.output.body}`

---

## 4) Runtime (the orchestrator)
A small CLI/service that:

1. loads the workflow
2. resolves each `block@version` via the registry
3. downloads + verifies + caches binaries
4. runs steps in dependency order
5. saves outputs + logs for debugging / resume

---

## 5) Run Directory (debuggable by default)
For each run, persist everything:

- `runs/<run_id>/steps/<step_id>/input.json`
- `runs/<run_id>/steps/<step_id>/output.json`
- `runs/<run_id>/steps/<step_id>/stderr.log`
- `runs/<run_id>/steps/<step_id>/meta.json` (timings, exit code)

---

## 6) Minimal Reliability
From manifest (per block):

- `timeout_ms`
- `retryable`
- `max_retries`

Runtime behavior:
- retry only when `retryable: true`
- stop workflow if a required step fails

---

## 7) MVP Deliverable
Ship a CLI:

- `rebabel run workflow.yaml --inputs inputs.json`

Include 3 demo blocks:

- `http.get`
- `json.extract`
- `file.write`

That proves “download software → plug into workflow → deterministic execution”.