# Week 1 (Wed Oct 8 2026 – Sun Oct 11 2026, Phase 0)

**Hours this week:** 5

## What I built

- Project repo setup + local Go experiment repo that has code examples from [go.dev/tour](go.dev/tour)
- Set up Go on Windows and VS Code
- Sqrt exercise (Newton's method)
- Maps exercise (Word Count)
- Closures exercise (Fibonnaci numbers)
- Stringer exercise (IP address `String()` method)
- Errors exercise (`ErrNegativeSqrt` custom error for Sqrt)
- Readers exercise (infinite stream of `'A'`)
- Equivalent Binary Trees exercise (goroutines + channels)
- Web Crawler exercise: got the solution from Claude, have not written it myself yet

## What I learned

- Basics about Go, such as data types, variables, conditionals, loops, functions, closures, arguments, return types, pointers, arrays, slices, maps, structs, methods, switch, defer
- Interfaces: basics and specific commonly used ones like Stringers, Errors, Readers
- Concurrency basics: goroutines, channels, buffered channels, sync.Mutex

## What broke

- Nothing

## Still confused about

- Need more review via practical usage of Go in project building
- Concurrency: when to use channels vs. a mutex, and how to know when all goroutines are done (Web Crawler)

## Next session

- Write the Web Crawler exercise myself, without looking at the solution
- Start the URL health checker CLI
