# 0097: Staff set translations, ready workflows and the terms in the console

Date: 2026-12-29 · Status: Accepted (within the admin platform plan) · Amends: [0027](0027-operator-console.md)

## Context

Three things everyone sees could only be changed with a release or a server setting: the texts Taskiem says in Pidgin, Yoruba, Hausa and Igbo; the ready workflows offered; and the terms and privacy notice people agree to. The people who know what to change are native speakers, support staff and a lawyer, none of whom work in code. The Owner does not want to type commands on the server.

## Decision

1. **What staff set is kept in the database, over what is in the code.** Each process looks every half minute (`engine/content`) with one small query, and reads the texts again only when they changed. When it cannot, what stood before stands.
2. **A language is reviewed in a sheet**, by someone who needs no account. Every row carries what the reviewer saw, the English and the words at the time. A row is refused when either has changed since, so nobody approves words they did not read. Bad rows are listed and left out; good ones load.
3. **A reviewed text holds only for the English it was checked against.** When a release changes the English, the text in the code is used until it is checked again.
4. **A ready workflow is taken down by one person**, as making things safer always is. It stops new ones only.
5. **A legal text and the day it starts are one record, published by two Owners.** The day is the version. It is asked for two days ahead or more, and can be taken back until it starts. It cannot after: people have agreed to it.
6. **People are asked to agree only when both documents are in force here**, so nobody agrees to a pair of which one is missing.

## Consequences

- A change reaches everyone within a minute, not at the same instant.
- Reviewed texts live in the installation's database. To keep them for another installation, they are copied into the files.
- The static website shows a template taken down until it is next built.
- The terms are server pages with no script. They are plain on purpose, and open for anyone, signed in or not.
