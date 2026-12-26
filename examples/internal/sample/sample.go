// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package sample is what the examples' scripted engines answer: one invented
// source, the claim it supports and an article that rests on that claim. A
// person wrote the article; no model did.
package sample

// Source is the whole of the invented source.
const Source = "Router-S used 5x fewer FLOPs than the dense baseline."

// Claim is an extraction answer whose quote is in Source.
const Claim = "CLAIM: Router-S used 5x fewer FLOPs\n" +
	"SOURCE_QUOTE: \"used 5x fewer FLOPs\"\nTYPE: result\nSTRENGTH: demonstrated\n---"

// Article keeps to Source, and to every rule a draft must pass.
const Article = `# Router-S Cuts Compute Against a Dense Baseline

**One reported result carries this article, and the source gives little else.**

<aside class="post-lead"><p><strong>TL;DR.</strong> Router-S used 5x fewer FLOPs than the dense baseline. The source does not say how accurate either model was.</p></aside>

> **Executive Summary**
>
> - Router-S used 5x fewer FLOPs than the dense baseline.
> - No accuracy, dataset or hardware is given beside that figure.
> - Treat it as a reason to read further, not as a reason to switch.

## What the source reports

The source compares two models. One is called Router-S, and the other is a dense baseline. Its only finding is about arithmetic: Router-S used 5x fewer FLOPs.

A FLOP is a floating-point operation, the basic unit of work in a neural network. Counting them gives an estimate of effort that does not depend on the machine. Two teams with different hardware can therefore compare their counts directly.

The word dense describes the reference model. In such a network every parameter takes part in every prediction. A router, by contrast, usually sends each input through some parts of a model and skips the others. The name suggests that Router-S belongs to this second family, although the source never explains its design.

## What the figure means

Fewer operations can mean a smaller bill and a quicker answer. Neither follows automatically. Memory traffic, batch size and software all affect how long a prediction takes, and an operation count sees none of them.

A ratio also hides its two ends. We learn how the models compare, but not how much work either one does. A small saving on a huge model may matter more than a large saving on a tiny one.

The comparison depends on the baseline as well. A carefully tuned reference makes a gain more convincing, while a weak one flatters whatever stands beside it. Nothing here tells us which kind was chosen.

## What is missing

Accuracy is the first gap. A model can do less work simply by doing a worse job, so a compute figure needs a quality figure next to it. This source offers none.

The second gap is the task. Readers cannot tell whether the models handled text, images or something else. Results from one setting often fail to carry over to another.

Training is the third. Savings while answering questions are different from savings while learning, and the wording leaves both readings open. Repeated runs would also show whether the gap is stable, yet no spread is given.

## How to use it

Start with the original paper, if there is one, and look for its evaluation table. Check that both models were tested on the same data. Then find out whether anyone else has repeated the comparison.

Teams with a compute problem could run a small trial of their own. Pick a task you already measure, keep the reference model fixed, and record speed along with quality. An afternoon of testing will say more about your workload than any published ratio.

Until then, quote the result with its limits attached. Say what was compared, say what was counted, and say that accuracy was not reported. A reader who knows the gaps can judge the claim fairly.

## Why this article is short

Everything above rests on a single sentence. The claim was matched word for word against the source before any writing began, and a claim without such a match would have been dropped.

That check has a limit of its own. It shows where a statement came from, not whether the statement is true. Someone still has to read the source, weigh the evidence and decide what it is worth.
`
