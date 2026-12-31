---
title: "Binary Search Trees in C++: Nice Until They Become a Linked List"
date: 2026-05-30
description: "A tiny unbalanced binary search tree in C++, and a look at how insertion order can turn logarithmic lookups into linear scans."
tags:
  - cpp
  - codeblocks
  - goat
  - diagrams
  - algorithms
  - callouts
---

This page is AI-generated fake content for theme demonstration purposes.

A binary search tree (BST) stores keys in order: every key in a node's left
subtree is smaller, and every key in its right subtree is larger. If the tree
stays roughly balanced, a lookup visits only a handful of nodes. If it does
not, a lookup can visit every node, and the tree is no better than a linked
list.

<!--more-->

The shape of a plain BST is decided entirely by the order in which keys
arrive. There is no rotation, no height tracking, and no rebalancing. That
makes the code short and pleasant to read, but it also makes the worst case
easy to trigger. Let's implement one in C++ and watch it happen.

## A minimal BST in C++

Each node owns its left and right children with `std::unique_ptr`, so there is
no manual `delete` to forget. Insertion compares the new key with the current
node and descends until it finds an empty slot.

```cpp
#include <iostream>
#include <memory>

struct Node {
    int key;
    std::unique_ptr<Node> left;
    std::unique_ptr<Node> right;

    explicit Node(int value) : key(value) {}
};

void insert(std::unique_ptr<Node>& node, int key) {
    if (!node) {
        node = std::make_unique<Node>(key);
        return;
    }

    if (key < node->key) {
        insert(node->left, key);
    } else if (key > node->key) {
        insert(node->right, key);
    }
    // Duplicate keys are ignored in this example.
}

const Node* find(const Node* node, int key) {
    while (node) {
        if (key == node->key) {
            return node;
        }
        node = key < node->key ? node->left.get() : node->right.get();
    }
    return nullptr;
}

int main() {
    std::unique_ptr<Node> root;

    for (int key : {8, 4, 12, 2, 6, 10, 14}) {
        insert(root, key);
    }

    std::cout << (find(root.get(), 6) ? "found 6" : "not found") << '\n';
}
```

Compile it with `g++ -std=c++17 bst.cpp -o bst` and run `./bst`. Lookup is a
simple loop: at each node, go left if the target is smaller, go right if it is
larger, and stop when the keys match. The cost is proportional to the height of
the tree.

## The balanced case

Insert the keys `8, 4, 12, 2, 6, 10, 14`. The first key becomes the root. Each
later key lands on the first empty spot that keeps the ordering rule true:

```goat
          8
        /   \
       /     \
      4       12
     / \     /  \
    2   6   10  14
```

The longest path from the root to a leaf has two edges, so we say the tree has
height 2. Searching for `14` visits three nodes: `8`, `12`, and `14`. Searching
for a missing key such as `7` also stops quickly. This is the logarithmic
behavior people expect from a binary search tree.

## The skewed case

Now keep the code exactly the same and insert `1, 2, 3, 4, 5, 6, 7` in order.
Every new key is larger than all the keys already in the tree, so every
insertion turns right. No left subtree ever appears. Drawn left to right, with
each node pointing at its right child, the result looks like this:

```goat
.---.       .---.       .---.       .---.       .---.       .---.       .---.
| 1 +------>| 2 +------>| 3 +------>| 4 +------>| 5 +------>| 6 +------>| 7 |
'---'       '---'       '---'       '---'       '---'       '---'       '---'
```

The tree is now a chain. Its height is 6, and searching for `7` compares
against every single key on the way down. The lookup is still correct, but it
is doing a linear scan with extra steps.

| Insertion order | Height (edges) | Nodes visited to find the largest key |
| :--- | ---: | :--- |
| `8, 4, 12, 2, 6, 10, 14` | 2 | 3 (`8` → `12` → `14`) |
| `1, 2, 3, 4, 5, 6, 7` | 6 | 7 (`1` → `2` → … → `7`) |

In the skewed case, a BST is actually worse than a simple linked list. Each
node still has two child pointers instead of one `next` pointer, so it uses
more memory. Lookups still have to follow one node at a time, but now they also
perform comparisons and branch on every step.

{{< callout caution >}}
Recursive insertion or traversal on a large skewed tree can exhaust the call
stack. If keys may arrive sorted, use a self-balancing tree or shuffle the input
before building a plain BST.
{{< /callout >}}

## Avoiding the trap

A plain BST is only as balanced as its insertion order. Sorted input is the
worst case, and reverse-sorted input is just as bad in the other direction.
Random input usually gives a reasonable shape, but "usually" is not a
guarantee, and an adversary can choose the order.

That is why practical ordered containers do not rely on a plain BST. Self-balancing
trees such as AVL trees, red-black trees, and treaps rotate nodes during
insertion and deletion to keep the height logarithmic. In C++, `std::map` and
`std::set` give you a balanced tree out of the box; `std::unordered_map` and
`std::unordered_set` use hash tables when you do not need keys to stay sorted.

If you already have all the keys in sorted order, you can also build a balanced
BST directly by picking the middle key as the root and recursing on the left
and right halves. The catch is that a tree built that way has to stay balanced
as new keys arrive.

> A binary search tree does not promise logarithmic time. It promises
> logarithmic time if its shape happens to cooperate.

Try changing the array in `main` and watching the diagram change. The code is
identical; only the insertion order, the shape of the tree, and the cost of
every lookup are different.
