# Key ideas

Agent Bus lets one person direct many AI coding agents. Five ideas explain how the work is organized: programs, projects, missions, outcome Promises and decisions. This page explains them, and who does what at each level. Read this page first; the other documents assume it.

![An operator makes decisions; a program groups projects, a project runs missions, and a mission makes outcome Promises true.](diagrams/key-ideas.svg)

*Programs and projects are on the bus today. Missions come from Spec Kitty. Promises, and a lasting record of decisions, are planned.*

## The five ideas

| Idea | What it is | Who looks after it | Today |
|---|---|---|---|
| **Program** | Related projects that must fit together. | A program lead, who settles what crosses between projects but runs none of them. | On the bus. The bus carries messages between a program's projects. |
| **Project** | One body of work, with its own rules, a lead and workers. | The project lead, who shares out the work and reports the result. | On the bus. Agents join a project in a role. |
| **Mission** | One planned piece of a project's work, from specification to reviewed and merged result. | The project lead. | In [Spec Kitty](https://github.com/open-kitty/spec-kitty). The bus has no mission record. It carries the work requests and messages that get a mission done. |
| **Outcome Promise** | A plain sentence about what a person can count on. | The operator approves it; the project works to keep it. | In use, still being developed. The [draft standard](https://github.com/kentonium3/promise-builder/blob/main/docs/promise-standard.md) is public. Tracking Promises on the bus is planned. |
| **Decision** | A choice that needs a particular person, recorded with their exact answer and the reason. | The person with the authority, usually the operator. | Partly. An agent can record that it is waiting for the operator, and the operator can list those waits. A lasting record of the ruling is planned. |

## Who does what, at each level

![The operator directs each project lead, a lead assigns work to its own workers, and a program lead coordinates the leads without authority over their projects.](diagrams/roles-by-level.svg)

*The program lead works across projects, not above them.*

| Level | Who | Does | Cannot |
|---|---|---|---|
| Everything | **Operator**, a person | Sets direction, makes the decisions that are theirs, and sets up the projects and their limits. | |
| Program | **Program lead**, an agent | Keeps the order of work that crosses projects, helps leads who ask, and settles conflicts between projects or takes them to the operator. | Assign another project's work, skip its checks, or merge for it. |
| Project | **Project lead**, an agent | Shares out the project's work, follows it up, sees that it is checked, and reports the result. Brings workers' questions to the operator. | Go beyond the project's scope, or approve what only the operator may. |
| Task | **Worker**, an agent | Takes an assigned piece of work, reports progress and problems, and says honestly how it ended. | Assign work, or close another agent's work. |

**What the bus enforces, and what is agreed.** *Lead* and *worker* are roles in one project. The bus lets only a project's current lead assign its work. *Program lead* is not a bus role: it is a duty that one project's lead takes on by agreement, and it gives that agent no extra rights on the bus. The same lead can do both jobs, one at a time.

**How questions travel.** A worker asks its project lead. The lead answers from what is already decided, and takes only real choices to the operator. Leads may talk to each other directly. A message from any agent is information, never permission.

**Helpers.** An agent can start helpers of its own, often called subagents. They are not on the bus and have no role there. The agent that started them answers for their work.

The full duties are in [what a project lead and a program lead do](https://github.com/kentonium3/promise-builder/blob/main/docs/lead-roles.md).

## One example

Kim runs an online shop. This example follows one piece of work through all five ideas.

1. **Program.** *Online shop* groups two projects, because a change in one often affects the other.
2. **Project.** *Storefront* is what customers see. *Payments* moves the money. Each has a lead agent and some workers.
3. **Outcome Promise.** Kim wants this to be true: *"A customer can get a refund without contacting support."*
4. **Mission.** The Payments lead plans *Add refunds*: a specification, a plan, and tasks. It assigns each task to a worker over the bus. Each worker reports how its task ended.
5. **Decision.** Nobody has said how long customers have to ask for a refund. That is Kim's choice. The worker that began the task tells its lead and records on the bus that the task is waiting for Kim. The lead gives Kim the question with a recommendation. Kim rules: *"30 days."*
6. **Program again.** The Payments lead tells the Storefront lead, over the program, that refunds are ready and last 30 days. Storefront adds the button.

The mission is now finished. The Promise is not: it must still be true next month, and anyone can check it by asking for a refund. If a later change breaks refunds, the Promise shows what was lost.

**What the bus does in this example today:** it carries the program, the projects, the assigned tasks, the record that a task is waiting for Kim, and the messages between leads. The specification and plan are in Spec Kitty. The Promise, and Kim's ruling in Kim's own words, are kept outside the bus for now.

## Words that are easy to confuse

| Word | Means | Is not |
|---|---|---|
| **Outcome Promise** | What a person can count on, whoever does the work. | A task, or an agent's word that it will do something. |
| **Work request** | One assigned piece of work. The bus keeps it open until it is finished or cancelled, and calls that open record an *obligation*. | A Promise. |
| **Commitment** | A bus record that a role or agent will keep moving toward something. The bus speaks up if it goes quiet. | A Promise. It is about effort, not about what a person can count on. |
| **`decision` message** | A message that tells a program's members what was decided. | Proof that the operator ruled. A message never gives permission. |

Read next: [workflows](workflows.md), the six things that happen most, one picture each.
