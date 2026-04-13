# Merge Sort

Merge sort is a **divide and conquer** sorting algorithm. It works by recursively splitting a collection in half until
each piece contains a single element, then repeatedly merging those pieces back together in sorted order. A single
element is trivially sorted. The insight of merge sort is that merging two already-sorted halves is a straightforward
linear operation.

## How it works

Given an unsorted collection, merge sort does the following:

1. **Divide** — split the collection down the middle into two halves
2. **Recurse** — apply the same process to each half until every piece is a single element
3. **Merge** — combine two sorted halves into one sorted collection by comparing their elements from left to right,
   always picking the smaller of the two front elements

Steps 1 and 2 unwind the collection into its smallest parts. Step 3 is where the sorting actually happens i.e. each
merge
produces a larger sorted collection, until the final merge produces the fully sorted result.

## Example

```
[38, 27, 43, 12]

        divide
       /       \
 [38, 27]    [43, 12]

   divide       divide
   /    \       /    \
 [38]  [27]  [43]  [12]

   merge         merge
   /    \       /    \
 [27, 38]      [12, 43]

          merge
       /         \
  [12, 27, 38, 43]
```

## Complexity

|           | Best       | Average    | Worst      |
|-----------|------------|------------|------------|
| **Time**  | O(n log n) | O(n log n) | O(n log n) |
| **Space** | O(n)       | O(n)       | O(n)       |

Merge sort is one of the few sorting algorithms that guarantees O(n log n) time in all cases. There is no pathological
input that can degrade its performance the way an already-sorted array can degrade quicksort.

The space cost is O(n) because merging requires a separate buffer to hold the merged result. This is the primary
tradeoff relative to in-place algorithms like quicksort.

## Stability

Merge sort is a **stable** sort i.e. elements that compare as equal retain their original order in the output.

## When to use it

- When guaranteed worst-case performance matters more than average-case speed
- When sorting linked lists, where merge sort is particularly efficient since it requires no random access
- When a stable sort is required