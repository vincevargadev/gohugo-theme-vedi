---
title: "Maxwell's Equations in Plain Language"
date: 2026-07-19
description: "A tour of Maxwell's equations: what each one says, how they simplify when nothing is moving, and where the classical picture breaks down."
math: true
tags:
  - physics
  - math
  - latex
  - mathjax
---

This page is AI-generated fake content for theme demonstration purposes.

Maxwell's equations are four equations that describe how electric and magnetic
fields behave, how charges and currents create them, and how the two fields
affect each other. They are compact enough to fit on a T-shirt, yet they explain
everything from static cling to radio waves.

<!--more-->

The equations look intimidating in full, so it helps to read them one at a
time. Each one also has a familiar name from before Maxwell: Gauss's law,
Gauss's law for magnetism, Faraday's law of induction, and Ampère's law.
Maxwell's key contribution was a missing term in the last equation, and that
term makes the whole set fit together.

## The equations at a glance

In differential form, the version physicists usually write, the four equations
are:

\[
\begin{aligned}
\nabla \cdot \mathbf{E} &= \frac{\rho}{\varepsilon_0} \\[4pt]
\nabla \cdot \mathbf{B} &= 0 \\[4pt]
\nabla \times \mathbf{E} &= -\frac{\partial \mathbf{B}}{\partial t} \\[4pt]
\nabla \times \mathbf{B} &= \mu_0 \mathbf{J} + \mu_0 \varepsilon_0 \frac{\partial \mathbf{E}}{\partial t}
\end{aligned}
\]

Here \(\mathbf{E}\) is the electric field, \(\mathbf{B}\) is the magnetic field,
\(\rho\) is the electric charge density, and \(\mathbf{J}\) is the electric
current density. The constants \(\varepsilon_0\) and \(\mu_0\) are the vacuum
permittivity and permeability. The divergence \(\nabla \cdot\) measures how much
a field spreads out from a point, while the curl \(\nabla \times\) measures how
much it circulates around a point.

## One equation at a time

### Gauss's law: charges create electric fields

\[
\nabla \cdot \mathbf{E} = \frac{\rho}{\varepsilon_0}
\]

In plain language, electric charges are the sources and sinks of the electric
field. Positive charges push field lines out; negative charges pull them in.
The total amount of field leaving a closed surface tells you how much charge is
inside it. In integral form:

\[
\oint_{\partial V} \mathbf{E} \cdot d\mathbf{A} = \frac{Q_{\text{enc}}}{\varepsilon_0}
\]

In the static case, with all charges sitting still, this gives the familiar
electric field of point charges, which falls off as \(1/r^2\). That is Coulomb's
law, and for static charges it is equivalent to Gauss's law.

### Gauss's law for magnetism: there are no magnetic monopoles

\[
\nabla \cdot \mathbf{B} = 0
\]

Magnetic field lines never start or stop. They always form closed loops, so
the net magnetic flux through any closed surface is zero:

\[
\oint_{\partial V} \mathbf{B} \cdot d\mathbf{A} = 0
\]

Cut a magnet in half and you get two smaller magnets, each with a north and a
south pole, rather than an isolated north pole. Nothing changes in the static
case: as far as anyone has observed, magnetic monopoles simply do not exist.

### Faraday's law: changing magnetic fields make electric fields

\[
\nabla \times \mathbf{E} = -\frac{\partial \mathbf{B}}{\partial t}
\]

If the magnetic flux through a loop changes in time, an electric field
circulates around the loop. In a coil, that induced electric field drives a
current. The minus sign is Lenz's law: the induced field opposes the change
that created it. In integral form:

\[
\oint_{\partial S} \mathbf{E} \cdot d\mathbf{l}
= -\frac{d}{dt} \int_S \mathbf{B} \cdot d\mathbf{A}
\]

In the static case, the right-hand side is zero, so
\(\nabla \times \mathbf{E} = 0\). A static electric field is conservative: it
can be written as the gradient of a potential,
\(\mathbf{E} = -\nabla \phi\), which is why voltage is a useful idea in the
first place.

### Ampère–Maxwell law: currents and changing electric fields make magnetic fields

\[
\nabla \times \mathbf{B} = \mu_0 \mathbf{J} + \mu_0 \varepsilon_0 \frac{\partial \mathbf{E}}{\partial t}
\]

A steady current in a wire creates a magnetic field that circles the wire. The
strength of that circulation is proportional to the current passing through the
loop:

\[
\oint_{\partial S} \mathbf{B} \cdot d\mathbf{l}
= \mu_0 I_{\text{enc}} + \mu_0 \varepsilon_0 \frac{d}{dt} \int_S \mathbf{E} \cdot d\mathbf{A}
\]

The second term is Maxwell's addition: a changing electric field also creates a
magnetic field, even when there is no current at all. It is called the
displacement current. In the static case, with steady currents and no changing
electric field, that term vanishes and the equation reduces to Ampère's law,
\(\oint \mathbf{B} \cdot d\mathbf{l} = \mu_0 I_{\text{enc}}\): the magnetic field
summed around a wire tells you the current enclosed by the loop.

## The static case at a glance

| Law | What it says | When nothing changes in time |
| --- | --- | --- |
| Gauss's law | Charges create electric fields. | Electric fields point away from positive charges and toward negative ones. |
| Gauss's law for magnetism | There are no magnetic monopoles. | Magnetic field lines still form closed loops. |
| Faraday's law | A changing magnetic field induces a circulating electric field. | The electrostatic field is curl-free and described by a potential. |
| Ampère–Maxwell law | Currents and changing electric fields create magnetic fields. | Ampère's law holds for steady currents; the displacement term vanishes. |

## What Maxwell added

Maxwell did more than write four known laws side by side. By adding the
displacement current, he made the equations consistent with charge conservation
and, more dramatically, made them predict waves. A changing magnetic field
creates an electric field, and a changing electric field creates a magnetic
field, so the two can keep each other going through empty space.

Those waves travel at a speed fixed by the constants in the equations:

\[
c = \frac{1}{\sqrt{\mu_0 \varepsilon_0}}
\approx 3.00 \times 10^8\ \mathrm{m/s}
\]

That was already the measured speed of light. The conclusion was hard to avoid:
light itself is an electromagnetic wave. Heinrich Hertz produced and detected
radio waves in the lab in 1887, confirming the prediction. Maxwell's equations
are also Lorentz invariant, and that property was an important clue on the road
to Einstein's special relativity.

## Where Maxwell's equations stop

Maxwell's equations are a *classical* theory. They treat fields as smooth and
continuous, and they work extraordinarily well at everyday scales, but they are
not the last word:

- **Quantum effects:** At atomic and subatomic scales, electromagnetism is
  described by quantum electrodynamics (QED), where light comes in photons and
  the electromagnetic field is quantized. Maxwell's equations reappear as the
  classical limit when quantum effects can be ignored.
- **Extremely strong fields:** Near the Schwinger limit, roughly
  \(1.3 \times 10^{18}\ \mathrm{V/m}\), the vacuum itself begins to polarize and
  can produce electron–positron pairs. The linear vacuum equations are no
  longer enough; QED predicts corrections such as light-by-light scattering.
- **Gravity:** Maxwell's equations live in flat spacetime. Around black holes
  or in cosmology, they must be written in curved spacetime, and at the Planck
  scale a quantum theory of gravity is needed.
- **Materials:** Inside matter, fields polarize and magnetize the material.
  Maxwell's equations still apply, but they need additional constitutive
  relations to describe how a particular material responds.
- **Other forces:** Electromagnetism is only one of the fundamental
  interactions. At high energies it merges with the weak force into the
  electroweak interaction, while the strong force has its own theory.

> Maxwell's equations are a rare piece of physics: four compact statements that
> hold across everyday scales, predict light as an electromagnetic wave, and
> remain remarkably accurate until you push into the quantum world.
