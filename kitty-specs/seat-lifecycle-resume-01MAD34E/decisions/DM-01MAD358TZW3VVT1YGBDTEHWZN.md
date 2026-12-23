# Decision Moment `01MAD358TZW3VVT1YGBDTEHWZN`

- **Mission:** `seat-lifecycle-resume-01MAD34E`
- **Origin flow:** `specify`
- **Slot key:** `specify.resume.deliberate-retirement`
- **Input key:** `resume_deliberate_retirement`
- **Status:** `resolved`
- **Created:** `2026-12-21T20:02:19.615770+00:00`
- **Resolved:** `2026-12-21T20:02:32.271815+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

Can a session retired deliberately (session remove, credential revocation) resume, or only one retired by the stale-session rule?

## Options

- Only rule retirement resumes; deliberate retirement starts fresh
- Deliberate retirement may resume with operator approval
- Other

## Final answer

Only rule retirement resumes; deliberate retirement (session remove, credential revocation) starts fresh. Decided by the lead within Kent's ruling 1 on agent-bus#225, m-pcbkc4rpy7pgwptfolmr92mf4g, 2026-12-21.

## Rationale

_(none)_

## Change log

- `2026-12-21T20:02:19.615770+00:00` - opened
- `2026-12-21T20:02:32.271815+00:00` - resolved (final_answer="Only rule retirement resumes; deliberate retirement (session remove, credential revocation) starts fresh. Decided by the lead within Kent's ruling 1 on agent-bus#225, m-pcbkc4rpy7pgwptfolmr92mf4g, 2026-12-21.")
