# openai-dots-free

Background task manifest and connector scheduler for **OpenAI Dots**—the always-on personal agent architecture powered by **GPT-6 Astra** and **GPT-6.2 Sol**, giving each Dot its own cloud container, browser instance, time budget, and **4,000+** app integrations.

<p align="center">
<img width="677" height="453" alt="images1" src="https://github.com/user-attachments/assets/0debc134-31cd-445f-9403-bf396ae4c4e6" />

<img width="1400" height="1050" alt="images2" src="https://github.com/user-attachments/assets/5af1a159-4c01-4fad-93e4-fa91cfe245b4" />

## Persistent Agent Controls

- **Isolated Cloud Runtime:** Each Dot executes asynchronously inside a dedicated container with persistent browser state.
- **Connector Mesh:** Bind Slack, Teams, GitHub, Jira, Notion, and 4,000+ SaaS endpoints via `configs/connectors.yaml`.
- **Time-Budget Guardrails:** Enforce per-job execution ceilings and checkpoint summaries with `cmd/dots-sched`.

<p align="center">
<img width="1024" height="746" alt="images3" src="https://github.com/user-attachments/assets/e310bc2d-23b9-4aa6-8b11-ebdab53bdb51" />
<img width="3819" height="2148" alt="images4" src="https://github.com/user-attachments/assets/f0c8e71e-a49c-4479-bc5c-0672586be3fd" />

<img width="400" height="225" alt="images5" src="https://github.com/user-attachments/assets/de897b46-da66-4595-a03d-3f2b9d0242a8" />

## Scheduler CLI (Go)

```bash
go run ./cmd/dots-sched --dot inbox-triage --budget-min 45 --engine gpt-6.2-sol
```

<p align="center">
 <img width="678" height="452" alt="images7" src="https://github.com/user-attachments/assets/e128f4b9-342d-41fb-92ce-1d4b2ab3d9f6" />

<img width="1733" height="907" alt="images9" src="https://github.com/user-attachments/assets/786dce2f-4108-41ae-a311-f3eda4d48402" />
<img width="1600" height="900" alt="images10" src="https://github.com/user-attachments/assets/e6d0d2a2-c025-4ece-9115-cf46a6297f63" />
