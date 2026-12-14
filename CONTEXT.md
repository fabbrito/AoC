# Advent of Code

A learning repo: Advent of Code puzzles solved in several languages, with an agent tutoring.

## Language

### Puzzle

**Year**: One Advent of Code event, a set of **Days**. _Avoid_: season, edition

**Day**: One puzzle of a **Year**, in two **Parts**; also the files that solve it in one language.
_Avoid_: problem, challenge

**Part**: Each of a **Day**'s two questions, both asked of the same **Input**. _Avoid_: star, level

**Input**: The data the site gives me for a **Day**, the same for every language. Never committed.
_Avoid_: puzzle, data file

**Example**: A sample from the puzzle text whose answer the text states; what a **Day**'s tests
check. _Avoid_: test input, sample

**Answer**: What a **Part** yields for the **Input**. _Avoid_: result, solution

**Solution**: The code I write that computes a **Day**'s **Answers**. _Avoid_: answer

### Repo

**Harness**: A language's code shared by every **Day**: it reads the **Input**, runs both **Parts**
and holds common helpers. _Avoid_: lib, utils, framework

**Template**: The starting files of a new **Day**. _Avoid_: stub, boilerplate

**Scaffold**: To create a **Day**'s files from the **Templates**. _Avoid_: generate, init

**Gate**: The checks a commit must pass. Tests are not part of it. _Avoid_: CI, pipeline

**Lane**: The **Gate**'s checks for one kind of file, such as shell or a language. _Avoid_: job,
step

### Tutoring

**Beat**: One of the four stages of working a **Day**: understand, model, write, refine. _Avoid_:
phase, step

**Ladder**: The scale of how much of a **Solution** a hint gives away.

**Rung**: One level of the **Ladder**, from a question up to working code. _Avoid_: level, hint
number

**Rehearsal**: Practice of an unfamiliar language construct on an example outside the puzzle.
_Avoid_: demo, spike

**Idiom pass**: The review of a passing **Solution** for idiom, part of the refine **Beat**.
_Avoid_: code review, cleanup

**Lesson**: The one language construct an **Idiom pass** aims to leave me with. _Avoid_: takeaway,
tip
