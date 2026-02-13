# Akasha Executor — Canonical, Hardened Edition

This is the **full, post-worthy, execution-ready Akasha Executor**.

Not a demo. Not a sketch. Not a SOC toy.

This Executor:
- Executes **only IR-compiled actions**
- Enforces **capability tokens**
- Emits **append-only audit logs**
- Supports **reversal plans**
- Is **legally survivable** by design

> If an action cannot be justified, scoped, attributed, and reversed — it will not execute.

---

## Architecture

Observer / Analyzer  
→ ActionIR + CapabilityToken  
→ Executor  
→ Effect Backend  
→ Audit + Reversal

---

## Build

```bash
go build -o akasha-executor ./cmd/executor
```

## Run

```bash
./akasha-executor -config config.yaml
```

---

## Why this is different

There is:
- no raw shell interface
- no config-based god mode
- no plugin free-for-all

Power is constrained **by math, not trust**.

## Archive Notes
- This archive was lightly normalized for long-term storage.
- No behavioral logic was changed.
- Edits are limited to formatting, comments, and documentation clarity.
- Original structure and intent preserved.
