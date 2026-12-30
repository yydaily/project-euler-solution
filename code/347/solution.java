import java.util.BitSet;

class Solver {
    static long solve(int limit) {
        int bound = limit / 2;
        BitSet composite = new BitSet(bound + 1);
        for (int p = 2; p <= bound / p; ++p) {
            if (composite.get(p)) continue;
            for (int j = p * p; j <= bound; j += p) composite.set(j);
        }
        // Size both arrays by the exact number of primes in [2, bound].
        int count = Math.max(0, bound - 1 - composite.cardinality());
        int[] primes = new int[count];
        long[] prefix = new long[count + 1];
        for (int i = 0, p = 2; i < count; ++i, ++p) {
            p = composite.nextClearBit(p);
            primes[i] = p;
            prefix[i + 1] = prefix[i] + p;
        }

        long total = 0;
        int end = count, split = end;
        for (int i = 0; i < end; ++i) {
            int p = primes[i];
            if (p * p > limit) break;
            // Both upper bounds decrease as p increases.
            while (primes[end - 1] > limit / p) --end;
            while (split > i + 1 && primes[split - 1] > limit / (p * p)) --split;
            split = Math.max(split, i + 1);
            total += p * (prefix[end] - prefix[split]);
            for (int j = i + 1; j < split; ++j) {
                int q = primes[j];
                long x = 1L * p * q;
                while (x * q <= limit) x *= q;
                long best = x;
                while (x % q == 0) {
                    best = Math.max(best, x);
                    x *= p;
                    if (x > limit) x /= q;
                }
                total += best;
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000));
    }
}
