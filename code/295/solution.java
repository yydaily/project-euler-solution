import java.util.*;

class Solver {
    static int gcd(int a, int b) {
        while (b != 0) {
            int r = a % b;
            a = b;
            b = r;
        }
        return a;
    }

    static long inverse(long a, long d) {
        long r = d, x = 1, y = 0;
        while (r != 0) {
            long q = a / r, next = a - q * r, coeff = x - q * y;
            a = r;
            r = next;
            x = y;
            y = coeff;
        }
        return (x % d + d) % d;
    }

    static long pairCount(long size) {
        return size * (size + 1) / 2;
    }

    static long solve(int limit) {
        final long bound = 4L * limit * limit;
        // Chords of equal squared length give nested radius sets.
        Map<Integer, Integer> lower = new TreeMap<>();
        for (int a = 1; a * a <= 8 * limit; a += 2) {
            for (int b = 1; b <= a; b += 2) {
                if (gcd(a, b) != 1)
                    continue;
                int d = a * a + b * b;
                long z = b * inverse(a, d) % d;
                int first = (int) ((z * (d - z) - 1) / d) | 1;
                if (d * ((long) first * first + 1) <= bound)
                    lower.merge(d, first, Math::min);
            }
        }

        long total = 0;
        Map<Long, List<Integer>> shared = new HashMap<>();
        for (Map.Entry<Integer, Integer> entry : lower.entrySet()) {
            int d = entry.getKey(), first = entry.getValue();
            int last = (int) Math.sqrt(bound / d - 1);
            total += pairCount((last - first) / 2 + 1);
        }

        // Equal radii belong to the same interval. Keep only its first occurrences.
        Map<Long, Integer> seen = new HashMap<>();
        for (int start = 0; start < limit; start += 2048) {
            long end = Math.min(limit, start + 2048), cap = 4 * end * end;
            seen.clear();
            for (Map.Entry<Integer, Integer> entry : lower.entrySet()) {
                int d = entry.getKey(), first = entry.getValue();
                if (d * ((long) first * first + 1) > cap) continue;
                int last = (int) Math.sqrt(cap / d - 1);
                for (long k = first; k <= last; k += 2) {
                    long square = d * (k * k + 1) / 4;
                    Integer previous = seen.putIfAbsent(square, d);
                    if (previous != null) {
                        List<Integer> group = shared.computeIfAbsent(square, id -> new ArrayList<>());
                        if (group.isEmpty())
                            group.add(previous);
                        group.add(d);
                    }
                }
                entry.setValue((last + 1) | 1);  // First odd parameter not yet visited.
            }
        }

        // Intersections with at least two chord lengths correct all duplicates.
        Map<List<Integer>, Integer> intersections = new HashMap<>();
        for (List<Integer> group : shared.values()) {
            int n = group.size();
            for (int mask = 1; mask < (1 << n); ++mask) {
                if ((mask & (mask - 1)) == 0)
                    continue;
                List<Integer> subset = new ArrayList<>();
                for (int i = 0; i < n; ++i)
                    if ((mask & (1 << i)) != 0)
                        subset.add(group.get(i));
                intersections.merge(subset, 1, Integer::sum);
            }
        }
        for (Map.Entry<List<Integer>, Integer> entry : intersections.entrySet()) {
            long pairs = pairCount(entry.getValue());
            total += entry.getKey().size() % 2 == 1 ? pairs : -pairs;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000));
    }
}
