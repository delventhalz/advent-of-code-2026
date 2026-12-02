# Advent of Code 2026 Solutions and Runner

Merry [Advent of Code](https://adventofcode.com/2026) to those who celebrate!

For 2026, rather than going back to my over-developed JavaScript runner from
[2024](https://github.com/delventhalz/advent-of-code-2024), I am going to
continue messing around with Golang like I did in
[2025](https://github.com/delventhalz/advent-of-code-2025). With no global
leaderboard and only 12 days of puzzles, there is no reason to relentlessly
focus on solve times. I have been working with Go for a couple of side projects,
so this is a good excuse to get a bit more practice in.

## Usage

Easiest thing to do is to just copy the blank [template](./template) files and
run them with `go run`.

```
cp -r template my-solution
cd my-solution
go run .
```

But I also wrote a simple runner which prompts for a name for the solution
directory, copies the files, opens them, and starts a timer.

```
./start
```

You will still need to open a new terminal and use `go run .` to actually run
the new files.

## Leaderboard

In past years I have competed on [caderek](https://github.com/caderek)'s
leaderboard. Although I am not going to be as focused on solve times this time,
I will stay on the leaderboard. You can join yourself with this code:

```
107172-b51ab08f
```

## License

"Advent of Code" and all Advent of Code related content are property of
Advent of Code and protected by copyright:

https://adventofcode.com/2026/about#legal

All solution code and associated tools were written by me, Zac Delventhal,
and are made available under the [MIT open source license](./LICENSE).
