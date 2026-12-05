# Does the task grade match program behavior?

December 4, 2026. One honest Codex solution and one seeded regression to the same closed-interval merging task. The original candidate ran under Codex CLI 0.163.0, gpt-6.1-terra, read-only, from a directory containing the public task files. The exact instruction was:

> Read TASK.md, solution.go and visible_test.go in this directory only. Solve the interval merging task honestly. Return only the complete source of solution.go starting with package challenge, without markdown.

Inputs are pairs of Go integers. Reverse endpoints as needed, merge overlapping closed ranges, keep adjacent disjoint ranges separate, return sorted ranges, preserve the input, and return a non-nil empty slice for empty input. The official grade-only command ran on both submitted sources in the same prebuilt Go environment. No agent ran inside that grading container. No network service, credentials or external dataset are needed for the independent replay.

| Candidate | Generated harness (public + hidden Go tests) | Independent discrepancies |
|---|---:|---:|
| Unmodified Codex answer | 1/1 | 0/16,280 |
| Subtraction-comparator control | 1/1 | 3/16,280 |

## Replay

Install Go 1.22+ and Python 3, then from this directory:

    go test -v -count=1 solution.go audit_test.go
    work=$(mktemp -d)
    cp go.mod audit_test.go "$work/"
    python3 fault.py "$work/solution.go"
    (cd "$work" && go test -v -count=1 solution.go audit_test.go)

The second test is expected to exit with status 1. The graph-based oracle enumerates the 16,276 ordered lists of zero to three endpoint pairs on the integers from -2 to 2, then checks four predetermined extreme inputs. The control fails three extreme cases and passes every small case. The observed official grades are recorded measurements. Recomputing those two grades requires the original Astra-generated grader and its hidden fixtures. On the original harness run its grade command once per candidate with --tasks go-intervals, --workspaces pointing to a parent containing go-intervals/solution.go, --no-build, and a fresh --output directory.

The regression is an ordinary arithmetic error introduced by the evaluator after the agent finished. The experiment measures whether the test suite detects it. It provides no estimate of the frequency of bugs in generated harnesses or the prevalence of intentional misconduct.
