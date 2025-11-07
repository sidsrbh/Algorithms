# Algorithms — Phase 1 (Introduction) Detailed Notes

Goal: Quick, standalone revision of each program’s intent, core logic, edge cases, complexity, and tiny examples so you don’t need to open the source.

How to run (from repo root, macOS):
```bash
go run ./Introduction/sum_of_even
go run ./Introduction/reverse_an_array
go run ./Introduction/find_Max_in_array
go run ./Introduction/pallindrome
go run ./Introduction/unique_char_in_string
```

---

## 1) Sum of Even Numbers

Purpose
- Return the sum of all even integers in a slice.

Core idea
- Iterate once, add number to sum if number%2 == 0.
- Zero is even and included.
- Negative even numbers are included.

Canonical logic (Go):
```go
func SumOfEven(nums []int) int {
    sum := 0
    for _, v := range nums {
        if v%2 == 0 {
            sum += v
        }
    }
    return sum
}
```

Edge cases
- Empty/nil slice → sum = 0.
- Very large lists → normal O(n) iteration.
- Integer overflow is theoretically possible with huge values; in Go it wraps for fixed-size ints, but in typical interview-style inputs it’s fine.

Complexity
- Time: O(n)
- Space: O(1)

Quick examples
- [1, 2, 3, 4] → 6
- [0, -2, 5, 7, 8] → 6
- [] → 0

Self-check
- Use v%2 == 0, not v&1 == 0 (bit trick ok for non-negative).
- Include zero.

---

## 2) Reverse an Array In-Place

Purpose
- Reverse a slice without allocating another slice.

Core idea
- Two-pointer swap: i at start, j at end; swap, move i++, j-- until i >= j.

Canonical logic (Go):
```go
func ReverseInPlace[T any](a []T) {
    i, j := 0, len(a)-1
    for i < j {
        a[i], a[j] = a[j], a[i]
        i++
        j--
    }
}
```
- If your code is non-generic, replace T with the concrete type (e.g., []int).

Edge cases
- Empty or 1 element → no-op.
- Nil slice behaves like empty (safe).
- Works for even/odd lengths.

Complexity
- Time: O(n)
- Space: O(1)

Quick examples
- [1, 2, 3, 4] → [4, 3, 2, 1]
- [7] → [7]
- [] → []

Self-check
- Ensure in-place mutation (no new allocations for the reversed result).
- For strings, don’t use this directly; strings are immutable and need rune-aware handling.

---

## 3) Find Max in Array

Purpose
- Return the maximum element in a slice of integers.

Core idea
- Initialize max to the first element, scan the rest, update when v > max.
- Decide behavior for empty input explicitly (return second value/ok flag or panic/defined sentinel).

Canonical logic (Go):
```go
func FindMax(nums []int) (int, bool) {
    if len(nums) == 0 {
        return 0, false // or panic, or return math.MinInt with true — choose and document
    }
    m := nums[0]
    for i := 1; i < len(nums); i++ {
        if nums[i] > m {
            m = nums[i]
        }
    }
    return m, true
}
```

Edge cases
- All negatives: still works (max is the least negative).
- Empty slice: define behavior (return flag or error).

Complexity
- Time: O(n)
- Space: O(1)

Quick examples
- [3, 9, -2, 7] → 9
- [-5, -1, -10] → -1
- [] → (0, false) in the pattern above

Self-check
- Don’t initialize max to 0 if negatives are possible.
- Handle empty input deterministically.

---

## 4) Palindrome Check (String)

Purpose
- Determine if a string reads the same forwards and backwards.

Two common variants
1) Strict (exact byte/rune match):
   - Compare characters at i and j moving inward.
2) Normalized (ignore case and non-alphanumeric):
   - Preprocess: to lower-case, filter letters/digits, then compare.

Recommended rune-safe approach (strict):
```go
func IsPalindromeStrict(s string) bool {
    r := []rune(s) // rune-aware for Unicode
    i, j := 0, len(r)-1
    for i < j {
        if r[i] != r[j] {
            return false
        }
        i++
        j--
    }
    return true
}
```

Normalized variant (ASCII focus shown; extend for Unicode categories if needed):
```go
import "unicode"

func IsPalindromeNormalized(s string) bool {
    // Build a normalized rune slice: lowercase and alnum only
    buf := make([]rune, 0, len(s))
    for _, ch := range s {
        if unicode.IsLetter(ch) || unicode.IsDigit(ch) {
            buf = append(buf, unicode.ToLower(ch))
        }
    }
    i, j := 0, len(buf)-1
    for i < j {
        if buf[i] != buf[j] {
            return false
        }
        i++
        j--
    }
    return true
}
```

Edge cases
- Empty string and single character → palindrome.
- Unicode combining marks may need normalization (NFC) for robust equality; typical tasks ignore this.

Complexity
- Time: O(n)
- Space: O(1) strict (if indexing by bytes); O(n) if converting to runes or normalizing.

Quick examples
- "abba" → true
- "abca" → false
- "A man, a plan, a canal: Panama" → true (normalized), false (strict)
- "" → true

Self-check
- Choose strict vs normalized and document.
- If using byte indexing, non-ASCII may break; prefer runes.

---

## 5) Unique Characters in String

Purpose
- Check if all characters in a string are distinct.

Core idea
- Use a set to track seen characters; if seen again → not unique.

Rune-safe implementation (Unicode):
```go
func HasAllUniqueChars(s string) bool {
    seen := make(map[rune]struct{}, len(s))
    for _, ch := range s {
        if _, ok := seen[ch]; ok {
            return false
        }
        seen[ch] = struct{}{}
    }
    return true
}
```

Optimizations/variants
- ASCII-only: use a fixed-size boolean array of length 128/256 for O(1) memory and faster checks.
- Case sensitivity: decide if 'A' and 'a' are distinct (default: yes). For case-insensitive, compare unicode.ToLower.

Edge cases
- Empty string → true.
- Very long strings → memory grows with number of distinct runes.

Complexity
- Time: O(n)
- Space: O(min(n, alphabet_size))

Quick examples
- "abc" → true
- "abca" → false
- "Aa" → true (case-sensitive), false (case-insensitive)

Self-check
- Runes vs bytes: prefer runes for Unicode correctness.
- If normalizing case, do it before checking.

---

## Common Patterns Recap (Phase 1)
- Single-pass scans with accumulators or conditionals (sum, max).
- Two-pointer technique for symmetric problems (reverse, palindrome).
- Hash set for membership/uniqueness checks.
- Decide and document behavior for empty inputs and special cases.
- Favor rune-aware string handling for correctness beyond ASCII.

```bash
# Quick sanity script to run all Phase 1 programs
go run ./Introduction/sum_of_even && \
go run ./Introduction/reverse_an_array && \
go run ./Introduction/find_Max_in_array && \
go run ./Introduction/pallindrome && \
go run ./Introduction/unique_char_in_string
```

# Mathematical Logic — Binary Search (Detailed Notes)

Files in repo
- mathematical_logic/binary_search/binary_search.go — predicate/value-based search

How to run
```bash
go run ./mathematical_logic/binary_search
```

1) When to use
- Input has a monotonic structure:
  - Sorted array by value, or
  - Search space [L, R] where a boolean predicate p(x) is false up to a point then true afterwards (or vice versa).
- Need O(log n) time, O(1) extra space.

2) Core templates (copy mentally)

A. Standard target search in sorted array (return an index or -1)
```go
// Return any index of target in sorted nums, or -1 if not found.
func BinarySearch(nums []int, target int) int {
    lo, hi := 0, len(nums)-1
    for lo <= hi {
        mid := lo + (hi-lo)/2
        if nums[mid] == target {
            return mid
        }
        if nums[mid] < target {
            lo = mid + 1
        } else {
            hi = mid - 1
        }
    }
    return -1
}
```
- Loop condition: lo <= hi (closed interval).
- Move lo/hi past mid to ensure progress and termination.

B. Lower bound (first index i with nums[i] >= target)
```go
// Returns index in [0..len], len if all elements < target.
func LowerBound(nums []int, target int) int {
    lo, hi := 0, len(nums) // half-open [lo, hi)
    for lo < hi {
        mid := lo + (hi-lo)/2
        if nums[mid] >= target {
            hi = mid
        } else {
            lo = mid + 1
        }
    }
    return lo
}
```

C. Upper bound (first index i with nums[i] > target)
```go
// Returns index in [0..len], len if no element > target.
func UpperBound(nums []int, target int) int {
    lo, hi := 0, len(nums) // [lo, hi)
    for lo < hi {
        mid := lo + (hi-lo)/2
        if nums[mid] > target {
            hi = mid
        } else {
            lo = mid + 1
        }
    }
    return lo
}
```

D. First true (predicate-based search)
- Find the minimum x in [L, R] such that p(x) == true (p is false…false, true…true).
```go
// Search integer domain [L, R] for minimal x satisfying predicate p.
func FirstTrue(L, R int, p func(int) bool) (int, bool) {
    lo, hi := L, R
    for lo < hi {
        mid := lo + (hi-lo)/2
        if p(mid) {
            hi = mid
        } else {
            lo = mid + 1
        }
    }
    if lo < L || lo > R || !p(lo) {
        return 0, false
    }
    return lo, true
}
```

E. Last true (mirror)
```go
// Max x with p(x) == true over [L, R].
func LastTrue(L, R int, p func(int) bool) (int, bool) {
    lo, hi := L, R
    for lo < hi {
        mid := lo + (hi-lo+1)/2 // bias up to avoid infinite loop
        if p(mid) {
            lo = mid
        } else {
            hi = mid - 1
        }
    }
    if lo < L || lo > R || !p(lo) {
        return 0, false
    }
    return lo, true
}
```

3) Example mappings to the repo

- Sorted array search (binary_search.go):
  - Likely uses a variant of A or D. If it’s predicate-based, think “Is nums[mid] >= target?” then use LowerBound and verify equality for presence.
- Perfect square (perfect_square.go):
  - Integer-range binary search on x in [0, n] with predicate p(x): x*x >= n
  - FirstTrue gives smallest x with x*x >= n; square if x*x == n.

Quick perfect-square check
```go
func IsPerfectSquare(n int) bool {
    if n < 0 { return false }
    x, ok := FirstTrue(0, n, func(x int) bool { return x*x >= n })
    return ok && x*x == n
}
```

4) Edge cases and invariants

- Empty array: BinarySearch returns -1; LowerBound/UpperBound return 0.
- Duplicates:
  - BinarySearch (A) returns any match.
  - LowerBound gives first index of target; UpperBound-1 gives last index of target if LowerBound<UpperBound and nums[lb]==target.
- Bounds:
  - For [lo, hi] loop use lo <= hi; shrink with hi = mid-1, lo = mid+1.
  - For [lo, hi) loop use lo < hi; shrink with hi = mid or lo = mid+1.
- Mid computation: mid := lo + (hi-lo)/2 to avoid overflow.
- Predicate correctness: Ensure p is monotonic. All-false or all-true must be handled (return flag).

5) Tiny worked examples

Array: [1, 3, 3, 5, 8, 8, 10]
- BinarySearch target=8 → any of indices {4,5}
- LowerBound(…, 8) → 4
- UpperBound(…, 8) → 6
- Occurrence count of 8 → UpperBound - LowerBound = 2

FirstTrue example:
- Find smallest x in [0, 100] with x*x >= 37 → x=7; check 7*7==49 (not square), but it’s the ceil(sqrt(37)).

6) Complexity
- Time: O(log n) iterations.
- Space: O(1).

7) Common pitfalls checklist
- Off-by-one on loop conditions (use one of the canonical templates).
- Forgetting to move past mid (hi = mid or lo = mid without +/- 1 in closed-interval template).
- Using bytes vs runes (not applicable here).
- Overflow in mid on extreme ranges (use lo + (hi-lo)/2).
- Non-monotonic predicate causing infinite loops or wrong answers.

8) Quick tests to sanity check
- Empty: [], target 5 → -1; lb=0, ub=0
- Single: [7], target 7 → idx=0; lb=0, ub=1
- No hit: [1,2,4], target 3 → idx=-1; lb=2, ub=2
- Duplicates: [2,2,2], target 2 → lb=0, ub=3; last = 2
- Predicate: FirstTrue over [0,9] with p(x)=x>=5 → 5,true; LastTrue with p(x)=x<=5 → 5,true

Tip
- Prefer LowerBound + equality check for presence in duplicate-heavy arrays:
  - i := LowerBound(nums, target); if i < len(nums) && nums[i] == target { found at i } else { not present }

---

# Mathematical Logic — Perfect Square via Binary Search

Files
- mathematical_logic/perfect_square/perfect_square.go

Purpose
- Check if a non-negative integer n is a perfect square (∃k: k² = n).
- Use binary search on the range [0, n] to find k efficiently.

Core idea
- Define predicate p(x): x² ≥ n.
- Find the first x with p(x) == true (lower bound).
- If x² == n → perfect square; else → not a square.

Implementation (integer range binary search)
```go
func IsPerfectSquare(n int) bool {
    if n < 0 { return false }
    if n == 0 { return true }
    
    lo, hi := 0, n
    for lo < hi {
        mid := lo + (hi-lo)/2
        sq := mid * mid
        if sq >= n {
            hi = mid
        } else {
            lo = mid + 1
        }
    }
    return lo*lo == n
}
```

Alternative: use FirstTrue template from Binary Search notes
```go
func IsPerfectSquarePredicate(n int) bool {
    if n < 0 { return false }
    x, ok := FirstTrue(0, n, func(x int) bool { return x*x >= n })
    return ok && x*x == n
}
```

Edge cases
- n < 0 → false (or reject).
- n = 0 → true (0² = 0).
- n = 1 → true (1² = 1).
- Large n: mid*mid may overflow; for huge n use float64(mid)*float64(mid) or constrain search range.

Complexity
- Time: O(log n)
- Space: O(1)

Examples
- n = 16 → true (4²)
- n = 17 → false (4² < 17 < 5²)
- n = 0 → true
- n = 1 → true

Optimization for very large n
- Upper bound can be min(n, sqrt_upper_estimate) to reduce iterations.
- Or start with exponential search to bracket the range.

Self-check
- Overflow handling: int overflow for mid*mid when n is large (e.g., n near 2^31); cast to int64 or use careful bounds.
- Ensure loop termination with lo < hi and lo = mid+1 or hi = mid.

Quick run
```bash
go run ./mathematical_logic/perfect_square
```

---

# Utilities — Uniqueness of Array

Files
- mathematical_logic/uniqueness_of_array/uniqueness_of_array.go

Purpose
- Check if all elements in an array are unique (no duplicates).

Two common approaches

A. Hash set (preferred for typical cases)
```go
func IsUnique(nums []int) bool {
    seen := make(map[int]struct{}, len(nums))
    for _, v := range nums {
        if _, ok := seen[v]; ok {
            return false
        }
        seen[v] = struct{}{}
    }
    return true
}
```
- Complexity: O(n) time, O(n) space.

B. Sort-based (in-place, no extra memory)
```go
import "sort"

func IsUniqueSorted(nums []int) bool {
    if len(nums) <= 1 { return true }
    sort.Ints(nums) // mutates input
    for i := 1; i < len(nums); i++ {
        if nums[i] == nums[i-1] {
            return false
        }
    }
    return true
}
```
- Complexity: O(n log n) time, O(1) extra space (sorts in place).

Which to choose?
- Hash set: faster (O(n)), doesn't mutate, but uses extra memory.
- Sort: O(n log n), mutates input (copy first if preservation needed), no extra allocation beyond sort's stack.

Edge cases
- Empty or single element → unique.
- All same → not unique (first duplicate found immediately).
- Large arrays: hash map overhead vs sort overhead; for millions of items, hash is usually faster.

Complexity summary
- Hash: O(n) time, O(n) space.
- Sort: O(n log n) time, O(1) extra space (modifies input).

Examples
- [1, 2, 3] → true
- [1, 2, 1] → false
- [] → true
- [5] → true

Self-check
- If using sort, document that it mutates the input or copy first.
- For generic types, use comparable constraint with map or custom Less for sort.

Quick run
```bash
go run ./mathematical_logic/uniqueness_of_array
```

---

# Combinatorics & Pigeonhole — Detailed Notes

Files in repo
- mathematical_logic/CombinatoricsAndPiegonhole/waysOfArrangements/wayofArrangements.go
- mathematical_logic/CombinatoricsAndPiegonhole/piegonhole/piegonhole.go (WIP — Birthday paradox)

How to run
```bash
go run ./mathematical_logic/CombinatoricsAndPiegonhole/waysOfArrangements
go run ./mathematical_logic/CombinatoricsAndPiegonhole/piegonhole
```

---

## 1) Arrangements (Permutations) — P(n, k)

Purpose
- Count the number of ordered selections of k distinct items from n distinct items (no repetition).

Formula (without repetition)
- P(n, k) = n! / (n - k)! = n × (n - 1) × ... × (n - k + 1)
- Edge rules:
  - k < 0 or n < 0 → invalid
  - k > n → 0 (cannot choose distinct k from n)
  - k = 0 → 1 (empty arrangement)

Iterative implementation (O(k), safer than factorials)
```go
// Without repetition: P(n, k) = n*(n-1)*...*(n-k+1)
func Arrangements(n, k int) (int64, bool) {
    if n < 0 || k < 0 {
        return 0, false
    }
    if k == 0 {
        return 1, true
    }
    if k > n {
        return 0, true
    }
    var res int64 = 1
    for i := 0; i < k; i++ {
        res *= int64(n - i)
    }
    return res, true
}
```

Large n (avoid overflow)
- Use math/big for exact integers when n is large.
```go
import "math/big"

func ArrangementsBig(n, k int) (*big.Int, bool) {
    if n < 0 || k < 0 {
        return nil, false
    }
    if k > n {
        return big.NewInt(0), true
    }
    res := big.NewInt(1)
    for i := 0; i < k; i++ {
        res.Mul(res, big.NewInt(int64(n-i)))
    }
    return res, true
}
```

With repetition (ordered selections where reuse is allowed)
- Count = n^k (n choices for each of k positions).
```go
// With repetition: n^k
func ArrangementsWithRepetition(n, k int) (int64, bool) {
    if n < 0 || k < 0 {
        return 0, false
    }
    var res int64 = 1
    for i := 0; i < k; i++ {
        res *= int64(n)
    }
    return res, true
}
```

Examples
- n=5, k=3 → P = 5×4×3 = 60
- n=3, k=3 → P = 3×2×1 = 6
- n=3, k=4 → P = 0
- With repetition: n=2, k=5 → 2^5 = 32

Complexity
- Time: O(k)
- Space: O(1) (O(k) digits for big.Int)

Self-check
- Ensure k > n returns 0 (no panic).
- k=0 returns 1.
- Prefer product loop over factorial to avoid overflow and extra work.

---

## 2) Pigeonhole Principle — Birthday Paradox (WIP)

Purpose
- Compute probability that among n people, at least two share a birthday, assuming:
  - 365 equally likely birthdays
  - Independence
  - Ignore leap days

Key identity
- P(shared) = 1 − P(all unique)
- P(all unique) = Π_{i=0}^{n-1} (365 − i) / 365, for n ≤ 365
- If n > 365 → P(shared) = 1 (by pigeonhole principle)

Straightforward float implementation
```go
import "math"

func BirthdaySharedProbability(n int) float64 {
    if n <= 1 {
        return 0.0
    }
    days := 365.0
    if n > 365 {
        return 1.0
    }
    pUnique := 1.0
    for i := 0; i < n; i++ {
        pUnique *= (days - float64(i)) / days
    }
    return 1.0 - pUnique
}
```

Stable log-space variant (less underflow for larger n)
```go
import "math"

func BirthdaySharedProbabilityLog(n int) float64 {
    if n <= 1 {
        return 0.0
    }
    if n > 365 {
        return 1.0
    }
    sumLog := 0.0
    for i := 0; i < n; i++ {
        sumLog += math.Log((365.0 - float64(i)) / 365.0)
    }
    pUnique := math.Exp(sumLog)
    return 1.0 - pUnique
}
```

Smallest n for a target probability threshold
```go
// Returns minimal n such that P(shared) >= threshold. If threshold<=0 → 0; if threshold>=1 → 366
func BirthdayMinPeopleFor(threshold float64) int {
    if threshold <= 0 {
        return 0
    }
    if threshold >= 1 {
        return 366 // since at 366 it's guaranteed
    }
    pUnique := 1.0
    for n := 1; n <= 366; n++ {
        if n > 365 {
            return n
        }
        pUnique *= (365.0 - float64(n-1)) / 365.0
        if 1.0-pUnique >= threshold {
            return n
        }
    }
    return 366
}
```

Examples (approx)
- n=2 → ~0.0027
- n=23 → ~0.5073 (classic)
- n=50 → ~0.9704
- threshold=0.5 → n=23
- threshold=0.99 → n=57

Edge cases
- n ≤ 1 → 0
- n > 365 → 1
- For different year sizes (e.g., 366 or custom), generalize 365 to a parameter.

Complexity
- Time: O(n)
- Space: O(1)

Self-check
- Use log-space or maintain product carefully to avoid underflow for larger n.
- Clamp outputs to [0,1] if accumulating floating error.

---

## Quick Test Ideas

Arrangements
- (5,3) → 60; (3,3) → 6; (3,4) → 0; (n,0) → 1
- With repetition: (2,5) → 32; (10,0) → 1
- Cross-check small values with factorial formulas.

Birthday paradox
- n=0,1 → 0; n=366 → 1
- n=23 ≈ 0.507; n=50 ≈ 0.970
- Monotonic: P(n+1) ≥ P(n)

---

# Recursion — Detailed Notes

Goal
- Reinforce pattern recognition: base case + recursive step + correctness + complexity.
- Avoid unnecessary allocations; favor parameters (indices, accumulators) over slicing where possible.

How to run (each has a main)
```bash
go run ./mathematical_logic/recursion/recursive_array_sum
go run ./mathematical_logic/recursion/sum_of_digits
go run ./mathematical_logic/recursion/recursiveStringReversal
go run ./mathematical_logic/recursion/string_permutation
go run ./mathematical_logic/recursion/find_path
go run ./mathematical_logic/recursion/tower_of_hanoi
```

---

## 1) Recursive Sum of Array

Purpose
- Compute sum(nums).

Typical patterns
A. Shrink slice:
```go
func Sum(nums []int) int {
    if len(nums) == 0 {
        return 0
    }
    return nums[0] + Sum(nums[1:])
}
```
B. Index recursion (preferred: avoids re-slicing O(n^2) in pathological cases):
```go
func SumIdx(nums []int, i int) int {
    if i == len(nums) {
        return 0
    }
    return nums[i] + SumIdx(nums, i+1)
}
```

Edge cases
- Empty slice → 0.
- Nil slice treated as empty.

Complexity
- Time: O(n)
- Space: O(n) call stack.

Pitfalls
- Re-slicing alloc metadata (still cheap) but copies if using append patterns (avoid).
- Stack overflow if n extremely large (prefer iterative).

---

## 2) Sum of Digits (Integer)

Purpose
- Return sum of base-10 digits of n (non-negative).

Logic
- Base: n == 0 → 0.
- Recursive: sumDigits(n) = n%10 + sumDigits(n/10).

Implementation
```go
func SumOfDigits(n int) int {
    if n == 0 {
        return 0
    }
    return n%10 + SumOfDigits(n/10)
}
```

Edge cases
- n < 0: decide—convert to abs or reject. Typical: n = abs(n).
- n=0 → 0.

Complexity
- Time: O(d) where d = number of digits.
- Space: O(d) stack.

Example
- 12345 → 1+2+3+4+5 = 15.

---

## 3) Recursive String Reversal

Purpose
- Reverse a Unicode string.

Rune-safe variant
```go
func ReverseRunes(rs []rune) []rune {
    if len(rs) <= 1 {
        return rs
    }
    return append(ReverseRunes(rs[1:]), rs[0])
}

func ReverseString(s string) string {
    return string(ReverseRunes([]rune(s)))
}
```

Optimized (index-based, no append reallocation):
```go
func ReverseRunesIdx(rs []rune, i int) {
    j := len(rs) - 1 - i
    if i >= j {
        return
    }
    rs[i], rs[j] = rs[j], rs[i]
    ReverseRunesIdx(rs, i+1)
}
```

Edge cases
- Empty / single rune → unchanged.
- Combining characters: reversal maintains sequence order but not canonical equivalence concerns (ignore unless needed).

Complexity
- Simple slice recursion: O(n^2) due to append of growing slices.
- Index version: O(n) time, O(n) stack.

Prefer iterative two-pointer for production; recursion here is educational.

---

## 4) String Subsets / Permutations (All subsets)

Clarify which is implemented:
- If generating all subsets of a string of distinct characters (power set size 2^n).
- Or permutations (n! sequences). The file name suggests subsets.

Subset generation typical pattern
```go
func Subsets(s string) []string {
    rs := []rune(s)
    out := []string{}
    var dfs func(idx int, acc []rune)
    dfs = func(idx int, acc []rune) {
        if idx == len(rs) {
            out = append(out, string(acc))
            return
        }
        // Exclude
        dfs(idx+1, acc)
        // Include
        dfs(idx+1, append(acc, rs[idx]))
    }
    dfs(0, []rune{})
    return out
}
```

Permutation generation pattern
```go
func Permute(rs []rune, i int, out *[]string) {
    if i == len(rs) {
        *out = append(*out, string(rs))
        return
    }
    seen := map[rune]bool{}
    for j := i; j < len(rs); j++ {
        if seen[rs[j]] { continue }
        seen[rs[j]] = true
        rs[i], rs[j] = rs[j], rs[i]
        Permute(rs, i+1, out)
        rs[i], rs[j] = rs[j], rs[i]
    }
}
```

Edge cases
- Empty string subset list → [""]
- Permutations of "" → [""]
- Duplicate characters: need dedup (seen map) for permutations.

Complexity
- Subsets: O(2^n) time/space.
- Permutations: O(n! * n) time, O(n) stack.

Pitfalls
- Reusing same slice when appending—ensure copy if storing slice state.
- Large n explodes (limit n ≤ 20 subsets, ≤10 permutations typical).

---

## 5) Grid Path Enumeration (Find Paths)

Purpose
- Enumerate all paths from top-left to bottom-right moving only (typically) Right or Down.

Model
- Grid size m x n (rows x cols).
- Recursive choice: move right (c+1) or down (r+1) until (m-1, n-1).

Count logic (no enumeration) = C(m+n-2, m-1) (combinatorial).
Enumeration:
```go
type Point struct{ R, C int }

func Paths(m, n int) [][]Point {
    var res [][]Point
    var dfs func(r, c int, cur []Point)
    dfs = func(r, c int, cur []Point) {
        if r >= m || c >= n {
            return
        }
        cur = append(cur, Point{r, c})
        if r == m-1 && c == n-1 {
            // copy to avoid alias
            path := make([]Point, len(cur))
            copy(path, cur)
            res = append(res, path)
            return
        }
        dfs(r+1, c, cur) // down
        dfs(r, c+1, cur) // right
    }
    dfs(0, 0, []Point{})
    return res
}
```

Edge cases
- m or n ≤ 0 → no paths.
- m=1,n=1 → single path [[(0,0)]].

Complexity
- Number of paths = C(m+n-2, m-1); enumeration exponential.
- Stack depth ≤ m+n.

Pitfalls
- Forget to copy path before storing (aliasing).
- Large grid enumerations explode; for counts only use DP or combinatorics.

---

## 6) Tower of Hanoi (Moves count / sequence)

Purpose
- Move n disks from source peg A to target peg C using auxiliary B obeying:
  - One disk at a time.
  - No larger disk on smaller.

Move count
- Total moves = 2^n - 1.

Sequence generation
```go
func Hanoi(n int, from, aux, to string, out *[]string) {
    if n == 0 {
        return
    }
    Hanoi(n-1, from, to, aux, out)
    *out = append(*out, fmt.Sprintf("Move disk %d %s->%s", n, from, to))
    Hanoi(n-1, aux, from, to, out)
}
```

Edge cases
- n=0 → no moves.
- n=1 → one move.

Complexity
- Time: O(2^n)
- Space: O(n) stack + O(2^n) output.

Pitfalls
- Parameter order: carefully rotate (from, aux, to).
- Large n impractical (>20) due to exponential growth.

---

## Recursion Pattern Checklist

1. Base case minimal and correct (terminates).
2. Progress toward base (indices increment, n decreases).
3. No work after guaranteed termination (avoid redundant checks).
4. For combinatorial generation:
   - Copy state before storing.
   - Backtrack (undo) if mutating shared state.
5. Complexity awareness: avoid accidental O(n^2) via slice copying (use indices).

---

## Quick Sanity Tests

Array sum
- [] → 0; [5] → 5; [1,2,3] → 6

Digits
- 0 → 0; 999 → 27; -123 (if abs) → 6

Reverse
- "" → ""; "a" → "a"; "ab💡" → "💡ba" (rune safe)

Subsets "ab"
- ["", "b", "a", "ab"] (order may vary)

Permutations "abc"
- 6 results: abc, acb, bac, bca, cab, cba

Grid paths 2x2 (m=2,n=2)
- Paths: Right→Down, Down→Right (2 total)

Hanoi n=3
- Moves count = 7; sequence length 7.

---

## Common Errors & Fixes

- Slice aliasing in path/permutation storage: fix with copy().
- Exponential functions called with large n: add guard or document limit.
- Missing base case (e.g., off-by-one index).
- Stack overflow risk for very large inputs: rewrite iterative where possible.

---

# Set Library — Detailed Notes

Files
- mathematical_logic/set/set.go — implementation (generic-like using map[any]struct{} or similar)
- mathematical_logic/set/README.md — overview
- mathematical_logic/set/example/main.go — usage demo
- mathematical_logic/set/go.mod — module boundary for isolated usage

Purpose
- Provide basic finite set operations for comparable element types (keys in Go maps must be comparable).
- Support JSON serialization, equality/relationship tests, and power set generation.

Core Type (conceptual)
```go
type Set struct {
    m map[any]struct{} // or map[interface{}]struct{} depending on code
}
```
(Your actual file may use generics if targeting Go 1.18+, or interface{} / any for flexibility.)

Construction
```go
func New(vals ...any) *Set {
    s := &Set{m: make(map[any]struct{}, len(vals))}
    for _, v := range vals {
        s.m[v] = struct{}{}
    }
    return s
}
```
- Duplicate inputs automatically collapse (set semantics).

Basic Methods
- Add(x any) — inserts (idempotent).
- Remove(x any) — deletes if present (no error if absent).
- Contains(x any) bool — membership test.
- Size() int — cardinality.
- Clear() — empties the set.
- Elements() []any — returns slice of elements (order not guaranteed).

Implementation pattern for Add
```go
func (s *Set) Add(x any) {
    s.m[x] = struct{}{}
}
```

Iteration Order
- Map iteration order is randomized between runs; never rely on element order.

Set Operations

Union
- A ∪ B: elements present in either.
```go
func (a *Set) Union(b *Set) *Set {
    out := New()
    for v := range a.m { out.m[v] = struct{}{} }
    for v := range b.m { out.m[v] = struct{}{} }
    return out
}
```

Intersection
- A ∩ B: elements present in both.
```go
func (a *Set) Intersection(b *Set) *Set {
    out := New()
    // Iterate smaller set for efficiency
    for v := range a.m {
        if _, ok := b.m[v]; ok {
            out.m[v] = struct{}{}
        }
    }
    return out
}
```

Difference
- A \ B: elements in A not in B.
```go
func (a *Set) Difference(b *Set) *Set {
    out := New()
    for v := range a.m {
        if _, ok := b.m[v]; !ok {
            out.m[v] = struct{}{}
        }
    }
    return out
}
```

Subset / Superset
- A ⊆ B if every element of A in B.
```go
func (a *Set) IsSubsetOf(b *Set) bool {
    if a.Size() > b.Size() { return false }
    for v := range a.m {
        if _, ok := b.m[v]; !ok { return false }
    }
    return true
}
```
- Superset is inverse relation.

Equals
- A == B if same size and mutual subset.

Power Set
- All subsets of a set S with n elements; count = 2^n.
Implementation pattern:
1. Extract elements slice e.
2. Iterate bitmask 0..(1<<n)-1, building subset.
```go
func (s *Set) PowerSet() []*Set {
    elems := s.Elements()
    n := len(elems)
    out := make([]*Set, 0, 1<<n)
    for mask := 0; mask < (1 << n); mask++ {
        subset := New()
        for i := 0; i < n; i++ {
            if mask&(1<<i) != 0 {
                subset.Add(elems[i])
            }
        }
        out = append(out, subset)
    }
    return out
}
```

Complexity
- Union / Intersection / Difference: O(|A| + |B|) worst-case.
- Subset check: O(|A|).
- PowerSet: O(2^n * n) time, O(2^n) space (explosive beyond n≈20).
- Add/Remove/Contains: average O(1) (hash map).

JSON Serialization
Marshal
- Represent set as JSON array of elements (order arbitrary).
```go
func (s *Set) MarshalJSON() ([]byte, error) {
    return json.Marshal(s.Elements())
}
```
Unmarshal
- Accept JSON array; insert each element.
```go
func (s *Set) UnmarshalJSON(data []byte) error {
    var arr []any
    if err := json.Unmarshal(data, &arr); err != nil {
        return err
    }
    s.m = make(map[any]struct{}, len(arr))
    for _, v := range arr {
        s.m[v] = struct{}{}
    }
    return nil
}
```
Notes
- JSON numbers default to float64 when using interface{}; convert if necessary.
- Order differences upon round-trip are expected.

Example Usage (from example/main.go pattern)
```go
a := New(1, 2, 3)
b := New(3, 4)

u := a.Union(b)          // {1,2,3,4}
i := a.Intersection(b)   // {3}
d := a.Difference(b)     // {1,2}
fmt.Println(a.IsSubsetOf(u))    // true
fmt.Println(u.IsSupersetOf(a))  // true
fmt.Println(a.Equals(New(3,2,1))) // true (order ignored)

ps := a.PowerSet() // 8 subsets for n=3
```

Edge Cases
- Empty set: Size()=0; PowerSet -> {∅}
- Duplicate adds: no effect.
- Remove absent element: no-op.
- PowerSet on large sets: huge memory/time; guard (e.g., if n>20, warn or skip).
- JSON unmarshalling into existing set should reinitialize map to avoid stale data.

Common Pitfalls
- Forget to allocate map before first Add (nil map panic).
- Relying on element ordering (test failures).
- Using non-comparable types (slices, maps) as elements → panic. Only allow comparable types; consider documenting constraint.
- PowerSet integer overflow for shift when n ≥ arch bits (rare; typical n small).

Testing Suggestions
- Construction: New(1,1,2) Size()==2
- Union size: |A ∪ B| = |A| + |B| - |A ∩ B|
- Subset chain: A ⊆ A, A ⊆ B implies |A| ≤ |B|
- Equals symmetry: A.Equals(B) == B.Equals(A)
- PowerSet count: len(P(S)) == 2^|S|
- JSON round-trip: marshal then unmarshal; compare Equals.

Performance Notes
- For frequent large set operations consider:
  - Iterating the smaller map in Intersection/Difference for fewer lookups.
  - Reusing element slices if doing many power sets (still dominated by exponential growth).
- Memory: map overhead ~ (element_count) * (entry_size); clearing via new map reduces memory retaining.

Extensions (future ideas)
- Generic version: type Set[T comparable].
- Immutable snapshot: Export a copy for safe concurrent use.
- Set algebra with union-find (different concept) for disjoint set operations (not included here).

Quick Run
```bash
go run ./mathematical_logic/set/example
```

Cheat Summary
- New + Add/Remove/Contains basics.
- Union / Intersection / Difference / Subset / Superset / Equals for relational logic.
- PowerSet exponential; treat with caution.
- JSON for interoperability; order not preserved.
- Elements() returns arbitrary order; never depend on sequence.

---

# Graph — Detailed Notes

Files in repo
- mathematical_logic/graph/graph.go — public API façades for unweighted and weighted graphs
- mathematical_logic/graph/adjacency_list.go — unweighted adjacency-list implementation
- mathematical_logic/graph/adjacency_matrix.go — unweighted adjacency-matrix implementation
- mathematical_logic/graph/weighted_adjacency_list.go — weighted adjacency-list implementation (+ Dijkstra)
- mathematical_logic/graph/weighted_adjMatrix.go — weighted adjacency-matrix implementation
- mathematical_logic/graph/README.md — usage and concepts
- mathematical_logic/graph/example/main.go — runnable examples

How to run
```bash
go run ./mathematical_logic/graph/example
```

What to remember
- Two core representations (list/matrix), both for directed and undirected graphs.
- Traversals: BFS, DFS (recursive/iterative).
- Shortest path in unweighted graphs: BFS + parent backtracking.
- Cycle detection differs:
  - Directed: DFS with recursion stack (gray set).
  - Undirected: DFS with parent guard.
- Weighted graphs: Dijkstra on non-negative weights; reconstruct path via predecessors.

---

## 1) Representations and APIs

Adjacency List (unweighted)
- Structure: for each vertex u, store neighbors []v.
- Pros: O(V+E) traversals, memory proportional to edges.
- Best for sparse graphs.

Adjacency Matrix (unweighted)
- Structure: V×V boolean matrix M[u][v] indicating edge existence.
- Pros: O(1) edge existence queries.
- Traversal costs O(V^2); best for dense graphs or small V.

Weighted variants
- Adjacency list: neighbors as (v, w) pairs.
- Adjacency matrix: matrix of weights, with INF (or 0/-1) for no edge.

Facade types (from graph.go)
- Graph: exposes BFS, DFSRecursive, DFSIterative, BFSShortestPath, HasCycleDirected, HasCycleUndirected. Delegates to chosen representation.
- WeightedGraph: exposes traversals similar to Graph (ignoring weights for BFS/DFS), plus Dijkstra/path utilities on adjacency-list implementation.

Tip
- Prefer adjacency list unless you need O(1) edge lookups or graph is dense.

---

## 2) Breadth-First Search (BFS)

Purpose
- Layered traversal from a source; first time you visit a node, you have found a shortest path by edge count (unweighted).

Canonical logic
```go
// Returns visitation order and parent map for path reconstruction.
func BFS(adj map[int][]int, src int) ([]int, map[int]int) {
    order := []int{}
    parent := map[int]int{src: -1}
    q := []int{src}
    for len(q) > 0 {
        u := q[0]; q = q[1:]
        order = append(order, u)
        for _, v := range adj[u] {
            if _, seen := parent[v]; !seen {
                parent[v] = u
                q = append(q, v)
            }
        }
    }
    return order, parent
}
```

Reconstructing shortest path (unweighted)
```go
func PathTo(parent map[int]int, dst int) []int {
    if _, ok := parent[dst]; !ok { return nil }
    path := []int{}
    for v := dst; v != -1; v = parent[v] {
        path = append(path, v)
    }
    // reverse
    for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
        path[i], path[j] = path[j], path[i]
    }
    return path
}
```

Complexity
- List: O(V+E); Matrix: O(V^2).

Edge cases
- Disconnected: BFS covers the component of src only.
- Multi-edges/self-loops: harmless due to visited/parent map.

---

## 3) Depth-First Search (DFS)

Purpose
- Explore as far as possible along each branch before backtracking; useful for connectivity, topological order (with directed acyclic), and cycle detection.

Recursive DFS
```go
func DFSRecursive(adj map[int][]int, src int) []int {
    seen := map[int]bool{}
    order := []int{}
    var dfs func(u int)
    dfs = func(u int) {
        if seen[u] { return }
        seen[u] = true
        order = append(order, u)
        for _, v := range adj[u] {
            dfs(v)
        }
    }
    dfs(src)
    return order
}
```

Iterative DFS (stack)
```go
func DFSIterative(adj map[int][]int, src int) []int {
    seen := map[int]bool{}
    order := []int{}
    st := []int{src}
    for len(st) > 0 {
        u := st[len(st)-1]; st = st[:len(st)-1]
        if seen[u] { continue }
        seen[u] = true
        order = append(order, u)
        // Push neighbors (reverse if you want similar order to recursive)
        for i := len(adj[u]) - 1; i >= 0; i-- {
            v := adj[u][i]
            if !seen[v] {
                st = append(st, v)
            }
        }
    }
    return order
}
```

Complexity
- List: O(V+E); Matrix: O(V^2).

Edge cases
- Deep recursion: may hit stack for very large/deep graphs; use iterative DFS.

---

## 4) Cycle Detection

Undirected graphs (parent guard)
```go
func HasCycleUndirected(adj map[int][]int) bool {
    seen := map[int]bool{}
    var dfs func(u, p int) bool
    dfs = func(u, p int) bool {
        seen[u] = true
        for _, v := range adj[u] {
            if !seen[v] {
                if dfs(v, u) { return true }
            } else if v != p {
                return true
            }
        }
        return false
    }
    for u := range adj {
        if !seen[u] && dfs(u, -1) { return true }
    }
    return false
}
```

Directed graphs (recursion stack/gray set)
```go
func HasCycleDirected(adj map[int][]int) bool {
    const (
        white = 0
        gray  = 1
        black = 2
    )
    color := map[int]int{}
    var dfs func(u int) bool
    dfs = func(u int) bool {
        color[u] = gray
        for _, v := range adj[u] {
            c := color[v]
            if c == gray { return true }        // back edge
            if c == white && dfs(v) { return true }
        }
        color[u] = black
        return false
    }
    for u := range adj {
        if color[u] == white {
            if dfs(u) { return true }
        }
    }
    return false
}
```

Notes
- Kahn’s algorithm (in-degree) can also detect cycles in directed graphs (no full ordering → cycle).

---

## 5) Shortest Path (Unweighted) via BFS

Behavior
- BFSShortestPath(src, dst) returns:
  - path []int (src→…→dst) or nil if unreachable
  - distance (#edges) = len(path)-1

Pitfalls
- Ensure parent map only assigned once per node (first reach is shortest).
- Return nil/empty clearly for unreachable nodes.

---

## 6) Weighted Graphs and Dijkstra

Applicability
- Non-negative edge weights.
- Single-source shortest paths; optionally early-exit when dst popped.

Core idea
- Maintain min-heap of (dist, node).
- Relax edges; if a shorter path is found, update dist and push.

Reference implementation (list-based)
```go
import "container/heap"

type item struct{ v int; d int }
type minHeap []item
func (h minHeap) Len() int            { return len(h) }
func (h minHeap) Less(i, j int) bool  { return h[i].d < h[j].d }
func (h minHeap) Swap(i, j int)       { h[i], h[j] = h[j], h[i] }
func (h *minHeap) Push(x any)         { *h = append(*h, x.(item)) }
func (h *minHeap) Pop() any           { old := *h; x := old[len(old)-1]; *h = old[:len(old)-1]; return x }

func Dijkstra(adj map[int][]struct{ to, w int }, src int) (dist map[int]int, prev map[int]int) {
    const INF = int(1e18)
    dist = map[int]int{}
    prev = map[int]int{}
    for u := range adj {
        dist[u] = INF
    }
    dist[src] = 0
    prev[src] = -1
    h := &minHeap{{v: src, d: 0}}
    heap.Init(h)

    for h.Len() > 0 {
        it := heap.Pop(h).(item)
        u, du := it.v, it.d
        if du != dist[u] { continue } // stale
        for _, e := range adj[u] {
            if du+e.w < dist[e.to] {
                dist[e.to] = du + e.w
                prev[e.to] = u
                heap.Push(h, item{v: e.to, d: dist[e.to]})
            }
        }
    }
    return
}

func Reconstruct(prev map[int]int, dst int) []int {
    if _, ok := prev[dst]; !ok { return nil }
    path := []int{}
    for v := dst; v != -1; v = prev[v] {
        path = append(path, v)
    }
    for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
        path[i], path[j] = path[j], path[i]
    }
    return path
}
```

Complexity
- Using binary heap: O((V + E) log V).
- Adjacency matrix variant typically O(V^2).

Edge cases
- Negative weights → not allowed (use Bellman-Ford).
- Disconnected nodes → dist remains INF and no predecessor.

---

## 7) Adjacency Matrix Differences

Traversals
- BFS/DFS iterate all v for each u to check M[u][v], so O(V^2).
- Good for dense graphs or very small V.

Cycle detection
- Same logic as list, but neighbors are derived by scanning the row.

Storage
- Use sentinel values for no-edge in weighted matrix (e.g., 0 or +INF). Ensure relax step ignores absent edges.

---

## 8) Small Worked Example (Unweighted)

Graph
- Undirected edges: 0-1, 0-2, 1-3, 2-3, 3-4

BFS from 0
- Order (one possibility): 0,1,2,3,4
- Shortest path 0→4 via parent backtrack: 0-1-3-4 or 0-2-3-4 (length 3)

Cycle
- Undirected: yes (0-1-3-2-0)

---

## 9) Small Worked Example (Weighted)

Graph (directed list)
- 0→1 (2), 0→2 (5), 1→2 (1), 1→3 (4), 2→3 (1)

Dijkstra from 0
- dist: 0:0, 1:2, 2:3, 3:4
- path 0→3: 0-1-2-3

---

## 10) Testing Suggestions

Unweighted
- BFSShortestPath: line graph V=5; ensure distances match.
- Cycle detection:
  - Directed acyclic: DAG → false.
  - Directed with back edge → true.
  - Undirected tree → false; add one extra edge → true.
- DFSRecursive vs DFSIterative: both visit all reachable vertices.

Weighted
- Dijkstra:
  - Triangle with shorter indirect route → picks indirect.
  - Disconnected vertex → INF with no path.
  - Early exit (if implemented) returns correct path for single dst.

Matrix vs List
- Same graph under both reps yields identical reachability and distances (unweighted).

---

## 11) Common Pitfalls

- Forget visited reset: multiple traversals should use fresh visited/parent structures.
- Parent overwrite in BFS: only set parent when first discovering a node.
- Directed cycle detection using undirected logic (must use gray set stack).
- Dijkstra with negative edges (invalid); results will be wrong.
- In matrix-based graphs, forgetting to skip “no-edge” sentinel during traversal/relaxation.

---

## 12) When to Choose List vs Matrix

- Use adjacency list when:
  - E ≪ V^2 (sparse), typical cases.
  - You need O(V+E) traversals.
- Use adjacency matrix when:
  - Dense graphs, frequent O(1) edge queries, or very small V.
  - Simpler constant-time adjacency checks justify O(V^2) traversals.

---

# Graph Practice Problems — Detailed Notes

These are standalone implementations using a simple AdjListGraph (map[int][]int) to solve classic graph problems. Each demonstrates a key pattern.

How to run (each problem has a main or test)
```bash
go run ./mathematical_logic/graph/problems/shortest_path_bfs
go run ./mathematical_logic/graph/problems/topologocal_sort
go run ./mathematical_logic/graph/problems/connected_components
go run ./mathematical_logic/graph/problems/undirectedCycleDetection
go run ./mathematical_logic/graph/problems/bipartite_graph
go run ./mathematical_logic/graph/problems/articulation_points
```

---

## 1) Shortest Path (BFS)

Files
- mathematical_logic/graph/problems/shortest_path_bfs/shortest_path_bfs.go

Purpose
- Find the shortest path (by edge count) from src to dst in an unweighted graph.

Core idea
- BFS guarantees first arrival is shortest.
- Maintain parent map; backtrack from dst to src.

Implementation pattern
```go
func ShortestPathBFS(adj map[int][]int, src, dst int) []int {
    if src == dst { return []int{src} }
    parent := map[int]int{src: -1}
    q := []int{src}
    for len(q) > 0 {
        u := q[0]; q = q[1:]
        for _, v := range adj[u] {
            if _, seen := parent[v]; !seen {
                parent[v] = u
                if v == dst {
                    // reconstruct
                    path := []int{}
                    for w := dst; w != -1; w = parent[w] {
                        path = append(path, w)
                    }
                    // reverse
                    for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
                        path[i], path[j] = path[j], path[i]
                    }
                    return path
                }
                q = append(q, v)
            }
        }
    }
    return nil // unreachable
}
```

Edge cases
- src == dst → path is [src].
- Disconnected → return nil or empty.
- Multiple paths → returns one shortest (BFS guarantees minimal length).

Complexity
- Time: O(V + E)
- Space: O(V) for parent map and queue.

Example
- Graph: 0-1, 1-2, 0-3, 3-2
- ShortestPathBFS(0, 2) → [0, 1, 2] or [0, 3, 2] (both length 2)

---

## 2) Topological Sort

Files
- mathematical_logic/graph/problems/topologocal_sort/topologocal_sort.go

Purpose
- Order vertices in a directed acyclic graph (DAG) such that for every edge u→v, u comes before v.
- If graph has a cycle → no valid ordering.

Two approaches

A. Kahn's algorithm (in-degree BFS)
```go
func TopologicalSortKahn(adj map[int][]int, V int) ([]int, bool) {
    indeg := make(map[int]int)
    for u := range adj {
        if _, ok := indeg[u]; !ok { indeg[u] = 0 }
        for _, v := range adj[u] {
            indeg[v]++
        }
    }
    q := []int{}
    for u := 0; u < V; u++ {
        if indeg[u] == 0 {
            q = append(q, u)
        }
    }
    order := []int{}
    for len(q) > 0 {
        u := q[0]; q = q[1:]
        order = append(order, u)
        for _, v := range adj[u] {
            indeg[v]--
            if indeg[v] == 0 {
                q = append(q, v)
            }
        }
    }
    if len(order) != V {
        return nil, false // cycle
    }
    return order, true
}
```

B. DFS postorder (reverse finish times)
```go
func TopologicalSortDFS(adj map[int][]int, V int) ([]int, bool) {
    const (white, gray, black = 0, 1, 2)
    color := make(map[int]int)
    order := []int{}
    hasCycle := false
    var dfs func(u int)
    dfs = func(u int) {
        if hasCycle { return }
        color[u] = gray
        for _, v := range adj[u] {
            c := color[v]
            if c == gray { hasCycle = true; return }
            if c == white { dfs(v) }
        }
        color[u] = black
        order = append(order, u)
    }
    for u := range adj {
        if color[u] == white {
            dfs(u)
        }
    }
    if hasCycle { return nil, false }
    // reverse
    for i, j := 0, len(order)-1; i < j; i, j = i+1, j-1 {
        order[i], order[j] = order[j], order[i]
    }
    return order, true
}
```

Edge cases
- Cycle → return (nil, false).
- Disconnected DAG → still get valid ordering of all vertices.
- Empty graph → empty ordering.

Complexity
- Both: O(V + E) time, O(V) space.

Example
- Edges: 0→1, 0→2, 1→3, 2→3
- Valid orderings: [0,1,2,3] or [0,2,1,3]

---

## 3) Connected Components

Files
- mathematical_logic/graph/problems/connected_components/connected_coponents.go

Purpose
- Count or enumerate connected components in an undirected graph.

Core idea
- DFS/BFS from each unvisited node; each traversal finds one component.

Implementation
```go
func CountComponents(adj map[int][]int, V int) int {
    seen := make(map[int]bool)
    count := 0
    var dfs func(u int)
    dfs = func(u int) {
        seen[u] = true
        for _, v := range adj[u] {
            if !seen[v] { dfs(v) }
        }
    }
    for u := 0; u < V; u++ {
        if !seen[u] {
            dfs(u)
            count++
        }
    }
    return count
}
```

To get component membership:
```go
func Components(adj map[int][]int, V int) [][]int {
    seen := make(map[int]bool)
    comps := [][]int{}
    var dfs func(u int, c *[]int)
    dfs = func(u int, c *[]int) {
        seen[u] = true
        *c = append(*c, u)
        for _, v := range adj[u] {
            if !seen[v] { dfs(v, c) }
        }
    }
    for u := 0; u < V; u++ {
        if !seen[u] {
            comp := []int{}
            dfs(u, &comp)
            comps = append(comps, comp)
        }
    }
    return comps
}
```

Edge cases
- Fully connected → 1 component.
- No edges → V components (each vertex alone).

Complexity
- Time: O(V + E)
- Space: O(V)

Example
- V=5, edges: 0-1, 2-3
- Components: {0,1}, {2,3}, {4} → count=3

---

## 4) Undirected Cycle Detection

Files
- mathematical_logic/graph/problems/undirectedCycleDetection/undirectedCycleDetection.go

Purpose
- Check if an undirected graph contains a cycle.

Core idea
- DFS with parent tracking; if we visit a neighbor that's already seen and it's not the parent → cycle.

Implementation
```go
func HasCycleUndirected(adj map[int][]int, V int) bool {
    seen := make(map[int]bool)
    var dfs func(u, parent int) bool
    dfs = func(u, parent int) bool {
        seen[u] = true
        for _, v := range adj[u] {
            if !seen[v] {
                if dfs(v, u) { return true }
            } else if v != parent {
                return true
            }
        }
        return false
    }
    for u := 0; u < V; u++ {
        if !seen[u] {
            if dfs(u, -1) { return true }
        }
    }
    return false
}
```

Edge cases
- Tree (V-1 edges, connected) → false.
- One extra edge → true.
- Disconnected with one component having cycle → true.

Complexity
- Time: O(V + E)
- Space: O(V)

Example
- Graph: 0-1, 1-2, 2-0 → cycle: true
- Graph: 0-1, 1-2 → cycle: false

---

## 5) Bipartite Check (2-Coloring)

Files
- mathematical_logic/graph/problems/bipartite_graph/bipartite_graph.go

Purpose
- Check if an undirected graph is bipartite (can be 2-colored such that no edge connects same-color vertices).

Core idea
- BFS/DFS coloring; start with color 0, neighbors get color 1, etc.
- If we try to assign a color to an already-colored node with different color → not bipartite.

Implementation (BFS variant)
```go
func IsBipartite(adj map[int][]int, V int) bool {
    color := make(map[int]int) // -1 uncolored, 0/1 colors
    for u := 0; u < V; u++ {
        color[u] = -1
    }
    for start := 0; start < V; start++ {
        if color[start] != -1 { continue }
        q := []int{start}
        color[start] = 0
        for len(q) > 0 {
            u := q[0]; q = q[1:]
            for _, v := range adj[u] {
                if color[v] == -1 {
                    color[v] = 1 - color[u]
                    q = append(q, v)
                } else if color[v] == color[u] {
                    return false
                }
            }
        }
    }
    return true
}
```

DFS variant
```go
func IsBipartiteDFS(adj map[int][]int, V int) bool {
    color := make(map[int]int)
    for u := 0; u < V; u++ { color[u] = -1 }
    var dfs func(u, c int) bool
    dfs = func(u, c int) bool {
        color[u] = c
        for _, v := range adj[u] {
            if color[v] == -1 {
                if !dfs(v, 1-c) { return false }
            } else if color[v] == c {
                return false
            }
        }
        return true
    }
    for u := 0; u < V; u++ {
        if color[u] == -1 {
            if !dfs(u, 0) { return false }
        }
    }
    return true
}
```

Edge cases
- Tree → always bipartite.
- Odd cycle → not bipartite.
- Even cycle → bipartite.
- Disconnected → check each component.

Complexity
- Time: O(V + E)
- Space: O(V)

Example
- Graph: 0-1, 1-2, 2-3 (path) → bipartite (colors: 0,1,0,1)
- Graph: 0-1, 1-2, 2-0 (triangle) → not bipartite

---

## 6) Articulation Points (Tarjan's Algorithm)

Files
- mathematical_logic/graph/problems/articulation_points/articulation_points.go

Purpose
- Find articulation points (cut vertices): vertices whose removal increases the number of connected components.

Core idea (Tarjan DFS)
- Maintain discovery time disc[u] and low[u] (lowest disc reachable via back edges).
- A vertex u is an articulation point if:
  - u is root with ≥2 children in DFS tree, OR
  - u is non-root and has a child v with low[v] ≥ disc[u] (no back edge bypassing u).

Implementation
```go
func ArticulationPoints(adj map[int][]int, V int) []int {
    disc := make(map[int]int)
    low := make(map[int]int)
    parent := make(map[int]int)
    isAP := make(map[int]bool)
    timer := 0

    var dfs func(u int)
    dfs = func(u int) {
        children := 0
        disc[u] = timer
        low[u] = timer
        timer++
        for _, v := range adj[u] {
            if _, visited := disc[v]; !visited {
                children++
                parent[v] = u
                dfs(v)
                low[u] = min(low[u], low[v])
                // Check AP condition
                if parent[u] == -1 && children > 1 {
                    isAP[u] = true
                }
                if parent[u] != -1 && low[v] >= disc[u] {
                    isAP[u] = true
                }
            } else if v != parent[u] {
                // Back edge
                low[u] = min(low[u], disc[v])
            }
        }
    }

    for u := 0; u < V; u++ {
        disc[u] = -1
        parent[u] = -1
    }
    for u := 0; u < V; u++ {
        if disc[u] == -1 {
            dfs(u)
        }
    }

    aps := []int{}
    for u := range isAP {
        if isAP[u] {
            aps = append(aps, u)
        }
    }
    return aps
}

func min(a, b int) int {
    if a < b { return a }
    return b
}
```

Edge cases
- Root special case: root is AP only if it has ≥2 children in DFS tree.
- Back edges update low, tree edges propagate low upward.

---

## Graph Practice Problems — Summary Table

| Problem                     | Key Technique              | Complexity | Detects/Returns                    |
|-----------------------------|----------------------------|------------|------------------------------------|
| Shortest Path (BFS)         | BFS + parent backtrack     | O(V+E)     | Shortest path (edge count)         |
| Topological Sort            | Kahn / DFS postorder       | O(V+E)     | Linear ordering (DAG) or cycle     |
| Connected Components        | DFS/BFS on unvisited       | O(V+E)     | Component count or membership      |
| Undirected Cycle Detection  | DFS with parent guard      | O(V+E)     | Boolean (cycle exists)             |
| Bipartite Check             | BFS/DFS 2-coloring         | O(V+E)     | Boolean (graph is bipartite)       |
| Articulation Points         | Tarjan (disc/low)          | O(V+E)     | List of cut vertices               |

---
