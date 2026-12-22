# Gödel, Popper, and AI: The Cost of Verification

**Author:** x2v0

**Date:** 2026-12-22

**License:** CC-BY-4.0

---

At some point I noticed that I was no longer hitting the speed of code generation — I was hitting the speed of **verification**. The AI writes faster than I can read. This is the point where all of us now find ourselves — and strangely, three lines converge here: **Popper**, **Gödel**, and **Artificial Intelligence**.

Let's sort this out without pathos.

## Popper

Karl Popper said something simple: a scientific theory is one that is **falsifiable** (https://en.wikipedia.org/wiki/Falsifiability). If you cannot devise an experiment that would refute it, it is not knowledge — it is faith. That sounds academic, but it applies to AI literally.

A modern model can produce code that looks perfect. It even works. But try to refute it — and you discover that doing so requires writing tests, thinking through edge cases, checking whether it breaks on another device. **Verification costs more than generation.** And this is not a metaphor — it is arithmetic.

AI increasingly generates things that look verifiable on the surface but in fact require so much verification effort that a human simply gives up and says: "Okay, it probably works." **That is the generator of the unfalsifiable.** Not because it is "true," but because verification costs more than generation.

## Gödel

Gödel showed something even more uncomfortable: in any sufficiently powerful formal system, there is always a statement that cannot be proved (or disproved) by its own means (https://en.wikipedia.org/wiki/G%C3%B6del%27s_incompleteness_theorems). Logical completeness is unattainable — there is always "neither the one nor the other." This is not about "falsehood," but about the limits of formal inference.

The incompleteness theorem has a practical analogue that any developer feels in their bones: **any verification is also code.** And therefore it has blind spots.

You write tests. The tests check the code. But who checks the tests? Another set of tests? And who checks that one? The recursion converges only if each next layer is simpler than the previous one. If not, it diverges, and you drown in infinite verification.

At some point there always remains a statement that is not verified by tests, types, or formal methods. It can only be caught by a human — through the question "is this the right thing?" Not "does it work" but "is it the right thing." These are different questions, and the second one always remains with the human.

## Cryptography and asymmetry

There is a beautiful analogy from the world of elliptic curves. There is an asymmetry there: multiplying a point by a scalar is easy, but reversing it is computationally impossible. That is what all security rests on.

With AI, the same asymmetry is turned inside out.

**Generation, vibe coding — that is "multiplying by a scalar":** cheap, fast, accessible.

**Verification — that is "reversing":** expensive, slow, often impossible in principle.

And there is one more thing from cryptography — **proof of work**. To prove that you have expended effort, you must present a result that is expensive to obtain but cheap to verify. In AI-assisted development this is flipped: the result is cheap to obtain but expensive to verify. That is exactly why verification becomes the bottleneck. And that is exactly why we need a "crutch" — tests, rules, discipline. It makes verification cheaper while it is still possible.

## Two articles, two answers

Recently I read two things that say the same thing from different angles.

The Chinese article on **Harness Engineering** (https://yaklang.com/blog/harness-engineering-and-scaling-irify/): the human is the bottleneck. You need to build an environment where AI checks itself and the human only watches. This is the answer to Gödel: we cannot verify everything ourselves, so we must build an environment that verifies for us.

And the Habr analysis of **AI development metrics** (https://habr.com/ru/articles/1116198/): the same environment can become a crutch. If verification is weak, AI generates garbage. If verification is expensive, the human becomes the bottleneck. And there too — Amdahl's law: the speedup of writing runs into the cost of verification.

My AI partner (I call him Patient) and I are building our own crutch:
- **Hipp tests** — the testing philosophy is described in [TEST.md](https://github.com/x2v0/deepsick/blob/main/TEST.md).
- **Rules** in [AGENTS.md](https://github.com/x2v0/deepsick/blob/main/AGENTS.md), where meta-rule #-1 states: rules are what is always observed; if it is not observed, it does not exist. `make check`, full output without truncation, the `stop` command, clipboard as a channel between chat and terminal.

This is a discipline that makes verification cheap today, while the human is still needed.

A crutch that will soon be thrown away — but not all of it.

Very soon, and possibly already, AI will write tests itself, verify itself, review itself — and manual rules will become unnecessary. It is like a calculator: we no longer check multiplication by hand because the machine does it more reliably.

But not the whole crutch will go. What remains is what does not reduce to generation and verification.

## Intention. What exactly is needed?

Tests check whether it was done according to specification. But they do not check whether it is the right specification. As long as intention is formulated by a human — the human is needed.

## The limits of verification

Gödel says: there is always something unprovable. Someone must decide what to verify and what to take on faith — like a calculator. Who, if not us humans?

## Responsibility

When AI verification errs, who is responsible? For now — the one who set the task and accepted the result.

So the crutch is not only rules. It is also an interface between intention and machine. It will not be thrown away as long as intention remains human.

## In lieu of a conclusion

We are at the point where code generation almost no longer requires a human. Verification still does. And here we build a crutch.

The crutch will be thrown away — but not all of it. The part about intention and responsibility will remain. And what we are doing now — Hipp, rules, `make check` — is a way to survive to that point without drowning in garbage.

**And a reminder that the human is still needed. Not as the one who writes. But as the one who decides what is right.**

---

## Why nobody else sees this

A fair question: if the connection is so obvious, why is it not taught? Why do most people — including programmers — never put these three lines together?

There are three reasons, and all of them are about gaps between disciplines, not about blindness.

**1. Disciplinary silos.** Gödel lives in mathematics (special courses, graduate school). Popper lives in philosophy of science (philosophy faculty, graduate minimum). The intersection — the point where they meet — is in no one's curriculum. A "Philosophy" course (undergraduate) is history of philosophy, not philosophy of science. A "Mathematical Logic" course is the technique of proof, not the consequences for methodology.

**2. "Philosophy" as a humanities elective.** In mass consciousness, philosophy is not a working tool — it is a general-education elective. TikTokers did not ban it — they filled the void that the school left by not teaching it as a working instrument.

**3. The connection is not obvious until you hit it.** As long as generation is faster than verification, nobody wonders why. You hit the wall — and you saw it. This is normal: the Gödel ↔ AI connection is not in textbooks because it became relevant only now (2024–2026), and textbooks are written ten years late.

Why do I see it? Because:

1. I build — and I hit the speed of verification with my skin. The abstraction became pain.
2. I connected three lines — Popper, Gödel, AI — and saw one thing: "verification costs more than generation" is not a bug, it is a fundamental property.
3. I am not a philosopher and not a mathematician — I am an engineer who ran into a boundary. Engineers see boundaries before philosophers describe them.

"Nobody sees it" is not quite true. They do see it — but in parts:

- **METR** sees verification (Amdahl) — [«Why an agent needs a good verifier more than a strong model»](https://habr.com/ru/articles/1116198/)
- **Ænix** sees agent-proof — [agent-proof](https://github.com/tym83/agent-proof)
- **Anthropic** sees sandbox — [sandbox runtime](https://github.com/anthropic-experimental/sandbox-runtime)
- **Hipp** sees testing — [SQLite testing](https://www.sqlite.org/testing.html) ("any error → a test")

Engineers see verification, philosophers see Popper, mathematicians see Gödel. I connected them — and got the whole. That is rare.

---

## Links

- https://en.wikipedia.org/wiki/Falsifiability
- https://en.wikipedia.org/wiki/G%C3%B6del%27s_incompleteness_theorems
- https://yaklang.com/blog/harness-engineering-and-scaling-irify/
- https://habr.com/ru/articles/1116198/
- https://github.com/x2v0/deepsick/blob/main/TEST.md
- https://github.com/x2v0/deepsick/blob/main/AGENTS.md
- https://github.com/tym83/agent-proof
- https://github.com/anthropic-experimental/sandbox-runtime
- https://www.sqlite.org/testing.html
