---
title: "Flutter State Management: StatefulWidget, InheritedWidget, and Beyond"
date: 2026-01-18
description: "How built-in Flutter state management works with StatefulWidget and InheritedWidget, what InheritedTheme adds, and which packages to consider next."
tags:
  - flutter
  - dart
  - codeblocks
  - mermaid
categories:
  - Tutorials
mermaid: true
featuredImage: puppy-cover.jpg
featuredImageAlt: "A golden retriever puppy sitting on grass in warm sunlight"
---

This page is AI-generated fake content for theme demonstration purposes.

State is simply the data your app needs to remember: a counter value, the
items in a shopping cart, or whether the user is signed in. Flutter widgets are
immutable descriptions of the UI, so when state changes, Flutter rebuilds the
parts of the widget tree that depend on it.

<!--more-->

You do not need a third-party package to get started. Flutter ships with two
useful building blocks, and understanding them makes every state management
library easier to learn.

## Local state with StatefulWidget

When a piece of state is only needed by one widget and its descendants, a
`StatefulWidget` is usually enough. The widget itself is immutable; its
companion `State` object holds the mutable fields and calls `setState` when
they change.

```dart
class Counter extends StatefulWidget {
  const Counter({super.key});

  @override
  State<Counter> createState() => _CounterState();
}

class _CounterState extends State<Counter> {
  int _count = 0;

  void _increment() {
    setState(() {
      _count++;
    });
  }

  @override
  Widget build(BuildContext context) {
    return Column(
      mainAxisSize: MainAxisSize.min,
      children: [
        Text('Count: $_count'),
        ElevatedButton(
          onPressed: _increment,
          child: const Text('Increment'),
        ),
      ],
    );
  }
}
```

Calling `setState` marks this `State` object dirty and schedules a rebuild; it
does not rebuild the whole app. Only this widget's `build` method runs again,
and Flutter skips unchanged children where it can. This makes `setState` a
great fit for ephemeral state such as an animation, a form field, or a toggle
inside one screen.

When two sibling widgets need the same state, lift it up to their closest
common ancestor. The ancestor owns the state and passes values and callbacks
down through constructors. That works well for one or two levels, but passing
the same data through every intermediate widget quickly gets noisy.

## Sharing state with InheritedWidget

`InheritedWidget` solves the "prop drilling" problem. Place it above a subtree,
and any descendant can look it up through its `BuildContext`. Descendants that
call `dependOnInheritedWidgetOfExactType` are registered as dependents: when the
inherited widget is rebuilt with new data, Flutter rebuilds them automatically.

Here is a small shopping cart that keeps its state in a `StatefulWidget` and
exposes it through an `InheritedWidget`:

```dart
class CartScope extends InheritedWidget {
  const CartScope({
    super.key,
    required this.items,
    required this.addItem,
    required super.child,
  });

  final List<String> items;
  final void Function(String item) addItem;

  static CartScope of(BuildContext context) {
    final scope = context.dependOnInheritedWidgetOfExactType<CartScope>();
    assert(scope != null, 'No CartScope found above this widget');
    return scope!;
  }

  @override
  bool updateShouldNotify(CartScope oldWidget) {
    return items != oldWidget.items;
  }
}
```

The parent widget owns the list and creates a new list on every change so that
`items != oldWidget.items` is true when the cart actually changes:

```dart
class CartPage extends StatefulWidget {
  const CartPage({super.key});

  @override
  State<CartPage> createState() => _CartPageState();
}

class _CartPageState extends State<CartPage> {
  List<String> _items = [];

  void _addItem(String item) {
    setState(() {
      _items = [..._items, item];
    });
  }

  @override
  Widget build(BuildContext context) {
    return CartScope(
      items: _items,
      addItem: _addItem,
      child: const Column(
        children: [
          AddToCartButton(),
          CartSummary(),
        ],
      ),
    );
  }
}

class CartSummary extends StatelessWidget {
  const CartSummary({super.key});

  @override
  Widget build(BuildContext context) {
    final cart = CartScope.of(context);
    return Text('Items in cart: ${cart.items.length}');
  }
}

class AddToCartButton extends StatelessWidget {
  const AddToCartButton({super.key});

  @override
  Widget build(BuildContext context) {
    final cart = CartScope.of(context);
    return ElevatedButton(
      onPressed: () => cart.addItem('Blueberries'),
      child: const Text('Add blueberries'),
    );
  }
}
```

A few details are worth remembering:

- `InheritedWidget` is immutable. The mutable state still lives in the parent
  `State`, and the inherited widget is rebuilt with a fresh snapshot.
- `updateShouldNotify` controls when dependents rebuild. Returning `true` too
  often causes unnecessary rebuilds; returning `false` when data changed leaves
  the UI stale.
- If only part of a large model changes, `InheritedModel` lets dependents
  subscribe to specific aspects instead of the whole thing.
- If the shared value is a `ChangeNotifier` or `ValueNotifier`,
  `InheritedNotifier` listens for you and rebuilds dependents when the notifier
  fires.

## What InheritedTheme adds on top

`InheritedTheme` is a specialized `InheritedWidget` for visual properties such
as colors, typography, and other `ThemeData`. The `Theme` widget you already
use is built on it: `Theme.of(context)` looks up the nearest theme, and widgets
that read it rebuild when the theme changes.

What makes `InheritedTheme` more than just another inherited value is that it
knows how to be captured and re-applied somewhere else in the widget tree. A
dialog, menu, or new route is often built in one context but displayed in an
overlay that is not a descendant of that context. `InheritedTheme.wrap` returns
a copy of the theme with a new child, and `InheritedTheme.capture` or
`captureAll` collects the inherited themes from a context so they can wrap
widgets shown elsewhere. That is why a dialog opened from a dark-themed part of
your app can still look dark even though the overlay itself sits outside that
subtree.

```dart
class Brand extends StatelessWidget {
  const Brand({super.key, required this.child});

  final Widget child;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final brandTheme = theme.copyWith(
      colorScheme: theme.colorScheme.copyWith(
        primary: Colors.deepPurple,
      ),
    );

    return Theme(
      data: brandTheme,
      child: child,
    );
  }
}
```

So `InheritedWidget` answers "how do descendants read shared data and rebuild
when it changes?", while `InheritedTheme` answers "how do we carry visual
styling to descendants, including routes and overlays that live in a different
context?" Many third-party state management packages build on the same idea: an
inherited widget that exposes shared state to a subtree.

## Choosing an approach

There is no single right answer for every app. A useful first question is how
far the state needs to travel:

```mermaid
flowchart TD
    Q{Where is the state needed?} -->|Only this widget| A[StatefulWidget and setState]
    Q -->|A small widget subtree| B[InheritedWidget or InheritedNotifier]
    Q -->|Visual styling for a subtree| C[Theme and InheritedTheme]
    Q -->|Shared across many screens| D[Provider or Riverpod]
    Q -->|Events and explicit transitions| E[Bloc]
    Q -->|One predictable global store| F[Redux]
```

When the built-in tools start to feel repetitive, these packages are worth
knowing:

- **Provider** wraps `InheritedWidget` and `ChangeNotifier` in a small,
  readable API. It is a natural next step after raw `InheritedWidget`.
- **Riverpod** offers providers and notifiers that are independent of the
  widget tree, which makes dependencies easier to test and avoids some
  `BuildContext` pitfalls.
- **Bloc** separates events from states. That makes complex flows and explicit
  transitions easy to trace, at the cost of more boilerplate.
- **Redux** keeps all state in one store and updates it through reducers. It is
  familiar to many React developers and works well for apps that want strict,
  predictable state changes.
- **get_it** is a service locator and dependency injection container rather
  than a state management library. It is often paired with a `ChangeNotifier`
  or `ValueNotifier`, but it does not decide how UI updates on its own.

The Flutter team maintains a
{{< link src="https://docs.flutter.dev/data-and-backend/state-mgmt/options" class="external" target="_blank" rel="noopener noreferrer" >}}guide to state management approaches{{< /link >}}
that compares these options and links to more resources. Start with the
built-in widgets, and move to a package when the boilerplate becomes a real
cost. The best state management setup is the simplest one your team can keep
clear as the app grows.
