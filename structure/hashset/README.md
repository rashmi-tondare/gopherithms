# HashSet

A **set** is a collection of unique items where duplicates are not allowed. A **hash set** is a set that uses a hash
function internally to organize its items, allowing it to add, remove and look up items in constant time on average.

## How it works

A hash set maintains an array of **buckets**. When an item is added, a hash function maps it to an index in that array,
determining which bucket the item belongs to. Because the same item always produces the same hash, lookups and removals
can find the right bucket in a single step, there is no need to scan the entire collection.

## Collisions

Two different items can produce the same hash, which is called a **collision**. A hash set must handle this gracefully.
A common approach is **chaining** i.e. each bucket holds a list of items rather than a single one, so multiple items
that
hash to the same index can coexist in the same bucket without overwriting each other.

A well-chosen hash function distributes items evenly across buckets, keeping chains short and operations fast. In the
worst case, if all items collide into the same bucket, performance degrades to linear time, but this is rare in
practice.

## Complexity

| Operation | Average | Worst case |
|-----------|---------|------------|
| Add       | O(1)    | O(n)       |
| Remove    | O(1)    | O(n)       |
| Contains  | O(1)    | O(n)       |

## Common use cases

- Deduplication: efficiently track which items have already been seen
- Membership testing: quickly check if an item exists in a collection
- Set operations: union, intersection, and difference between collections