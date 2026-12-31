---
title: "Understanding async/await in Rust"
date: 2026-03-14
description: "What .await does to a Rust future, with practical examples for timers, HTTP requests, concurrent tasks, and a small TCP server."
tags:
  - rust
  - async
  - tokio
  - codeblocks
  - callouts
categories:
  - Tutorials
---

This page is AI-generated fake content for theme demonstration purposes.

In Rust, an `async` function does not run when you call it. Calling it returns
a `Future`, which is a value representing work that will finish later. The
`.await` operator is where that future gets polled, and where the current task
can pause without blocking a thread.

<!--more-->

That one idea explains most of async Rust. An `async fn` compiles into a state
machine, and `.await` marks the points where the state machine can suspend and
resume. No thread is created for each `.await`, and no thread sits idle while a
network request is in flight.

## What .await actually does

An `async fn fetch()` is roughly a function returning `impl Future<Output = T>`.
The body only runs when an executor polls the future. A task polls a future
until it reaches a `.await` whose inner future is not ready yet. At that point
the task yields control back to the executor, which runs other tasks. When the
waited-on future becomes ready, the task is polled again and resumes right
after the `.await`.

This is why `.await` can only appear inside an `async` function, an `async`
block, or a spawned task. Something has to drive the future, and that
something is an async runtime.

## Project setup with Tokio

Tokio is the most widely used runtime, and it also provides timers, TCP
networking, and task spawning. Start a new binary project and add these
dependencies to `Cargo.toml`:

```toml
[package]
name = "async-demo"
version = "0.1.0"
edition = "2024"

[dependencies]
tokio = { version = "1", features = ["full"] }
reqwest = "0.12"
```

The `"full"` feature is convenient for a demo. In a real project you would
usually enable only the pieces you need, such as `["macros", "rt-multi-thread",
"time", "net"]`.

## Sleeping for five minutes

Here is a complete `src/main.rs` that waits for five minutes:

```rust
use std::time::Duration;
use tokio::time::sleep;

#[tokio::main]
async fn main() {
    println!("Taking a five-minute break...");
    sleep(Duration::from_secs(5 * 60)).await;
    println!("Back again.");
}
```

The `#[tokio::main]` attribute turns an async `main` into a normal `main` that
starts a Tokio runtime and runs the future to completion. `sleep` returns a
future. Without `.await`, it would do nothing at all; with `.await`, the task
suspends until the timer expires.

{{< callout important >}}
Never call `std::thread::sleep` inside async code. It blocks the operating
system thread, which prevents the runtime from running other tasks on that
thread. For genuinely blocking work, use `tokio::task::spawn_blocking`.
{{< /callout >}}

## Waiting for an HTTP response

Real async code spends most of its time waiting on I/O. Fetching a web page
involves two separate `.await` points:

```rust
#[tokio::main]
async fn main() -> Result<(), reqwest::Error> {
    let response = reqwest::get("https://example.com").await?;
    println!("status: {}", response.status());

    let body = response.text().await?;
    println!("body length: {} bytes", body.len());

    Ok(())
}
```

The first `.await` waits until the response headers have arrived. The second
waits until the body has been downloaded and decoded. While either future is
pending, the task yields and Tokio can run other work. The `?` operator returns
early if the request fails or the body cannot be read.

## Awaiting several futures at once

`tokio::join!` polls several futures concurrently on the same task and returns
a tuple of their outputs:

```rust
async fn status(url: &str) -> Result<u16, reqwest::Error> {
    let response = reqwest::get(url).await?;
    Ok(response.status().as_u16())
}

#[tokio::main]
async fn main() -> Result<(), reqwest::Error> {
    let (a, b) = tokio::join!(
        status("https://example.com"),
        status("https://example.org"),
    );

    println!("example.com: {}", a?);
    println!("example.org: {}", b?);
    Ok(())
}
```

Both requests make progress while the other is waiting. `join!` waits for all
of them even if one fails; `try_join!` is the version that stops early on the
first error.

For independent work that should be scheduled by the runtime, use
`tokio::spawn`. A spawned task must be `Send + 'static`, and its `JoinHandle`
is itself a future:

```rust
let handle = tokio::spawn(async {
    tokio::time::sleep(std::time::Duration::from_secs(1)).await;
    42
});

let answer = handle.await.expect("task panicked");
println!("answer: {answer}");
```

## A tiny server accepting connections

This example is a complete TCP server. It accepts connections in a loop, and
each connection is handed to `tokio::spawn` so that many clients can be served
at the same time. Each connection reads one request and sends a fixed HTTP
response:

```rust
use tokio::io::{AsyncReadExt, AsyncWriteExt};
use tokio::net::TcpListener;

#[tokio::main]
async fn main() -> std::io::Result<()> {
    let listener = TcpListener::bind("127.0.0.1:8080").await?;
    println!("listening on http://127.0.0.1:8080");

    loop {
        let (mut socket, addr) = listener.accept().await?;
        println!("connection from {addr}");

        tokio::spawn(async move {
            let mut buffer = [0u8; 1024];
            let _ = socket.read(&mut buffer).await;

            let response = concat!(
                "HTTP/1.1 200 OK\r\n",
                "content-type: text/plain\r\n",
                "content-length: 12\r\n",
                "\r\n",
                "hello, world"
            );
            let _ = socket.write_all(response.as_bytes()).await;
        });
    }
}
```

Run it with `cargo run`, then visit `http://127.0.0.1:8080` or run
`curl http://127.0.0.1:8080` in another terminal. The outer `accept().await`
waits for the next connection; once one arrives, the new socket is moved into
a spawned task. That task's `read().await` and `write_all().await` suspend only
that task, so other connections keep being accepted and served while it waits.

This toy server ignores read and write errors and handles one request per
connection. A production service would use an HTTP crate such as `axum` or
`hyper`, which build on the same async primitives.

## Things to remember

- Calling an `async fn` does not execute its body; it returns a future.
- `.await` polls a future and yields the task while waiting. It does not block
  the thread.
- `tokio::join!` waits for a fixed set of futures concurrently; `try_join!`
  short-circuits on the first error.
- `tokio::spawn` runs a task independently on the runtime, which is how a
  server handles many connections at once.
- Async is a good fit for waiting on I/O. CPU-heavy work belongs in
  `spawn_blocking` or a separate thread pool.
