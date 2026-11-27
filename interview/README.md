# FooBar Challenge (TypeScript)

TypeScript solution for printing numbers `1` to `100` in reverse order with prime filtering and rule-based text replacement, structured with the **Open/Closed Principle (OCP)**.

## Rules

- Build a list of numbers from `1` to `100` and iterate in reverse (`100` down to `1`).
- Skip prime numbers (including `2`, `3`, `5`, `7`, …, `97`; `1` is not prime).
- Replace numbers divisible by both `3` and `5` with `"FooBar"`.
- Replace numbers divisible by `3` with `"Foo"`.
- Replace numbers divisible by `5` with `"Bar"`.
- Print the output horizontally on a single line.

## Project Structure

- `formatter.ts` — Interfaces and rule contracts (`ExcludeRule`, `ReplacementRule`, `NumberReplacementResult`, `NumberFormatter`).
- `formatter_impl.ts` — `NumberFormatterImpl`, closed for modification and open for extension via injected exclusion and replacement rules.
- `rules.ts` — Domain predicates and replacement rules (`isPrime`, `divisibleBy3and5`, `divisibleBy5`, `divisibleBy3`).
- `mini-test.ts` — Entrypoint that builds `100..1`, registers the rules, and prints the formatted output.

## Run

Requires Node.js with native TypeScript execution (tested on Node `v24.20.0`):

```bash
node interview/mini-test.ts
```

Or from inside `interview/`:

```bash
node mini-test.ts
```

## Output

```text
Bar, Foo, 98, Foo, Bar, 94, Foo, 92, 91, FooBar, 88, Foo, 86, Bar, Foo, 82, Foo, Bar, Foo, 77, 76, FooBar, 74, Foo, Bar, Foo, 68, Foo, Bar, 64, Foo, 62, FooBar, 58, Foo, 56, Bar, Foo, 52, Foo, Bar, 49, Foo, 46, FooBar, 44, Foo, Bar, Foo, 38, Foo, Bar, 34, Foo, 32, FooBar, 28, Foo, 26, Bar, Foo, 22, Foo, Bar, Foo, 16, FooBar, 14, Foo, Bar, Foo, 8, Foo, 4, 1
```

