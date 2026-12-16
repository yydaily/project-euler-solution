import java.util.ArrayList;
import java.util.List;

class Solver {
    private final List<Integer> primes = new ArrayList<>();
    private final List<Integer> candidates = new ArrayList<>();
    private final long[] factors;
    private int best;

    private static int scale(int p) {
        int factor = 10;
        while (factor <= p) {
            factor *= 10;
        }
        return factor;
    }

    private Solver(int bound) {
        best = bound;
        factors = new long[bound];
        // Every member is below bound. Cover the square root of every concatenation.
        int limit = (int) Math.sqrt((long) bound * scale(bound - 1));
        boolean[] composite = new boolean[limit + 1];
        for (int p = 2; p <= limit; p++) {
            if (composite[p]) {
                continue;
            }
            primes.add(p);
            if (p < bound && p != 2 && p != 5) {
                candidates.add(p);
                factors[p] = scale(p);
            }
            if (p <= limit / p) {
                for (int m = p * p; m <= limit; m += p) {
                    composite[m] = true;
                }
            }
        }
    }

    private boolean compatible(int a, int b) {
        if ((a + b) % 3 == 0) {
            return false;
        }
        long ab = a * factors[b] + b;
        long ba = b * factors[a] + a;
        // Both have the same digit count, so each exceeds sqrt(max(ab, ba)).
        // At bound 30000 each is below 3e9 and their product fits in 64 bits.
        long product = ab * ba;
        for (int p : primes) {
            if ((long) p * p > Math.max(ab, ba)) {
                break;
            }
            if (product % p == 0) {
                return false;
            }
        }
        return true;
    }

    private void search(List<Integer> options, int need, int total) {
        if (options.size() < need) {
            return;
        }
        if (need == 1) {
            best = Math.min(best, total + options.get(0));
            return;
        }

        for (int i = 0; i <= options.size() - need; i++) {
            int p = options.get(i);
            if (total + need * p >= best) {
                break;
            }
            // Any later q needs room for p and another need - 2 primes above p.
            int cutoff = best - total - (need - 1) * p;
            List<Integer> remaining = new ArrayList<>();
            for (int j = i + 1; j < options.size(); j++) {
                int q = options.get(j);
                if (q >= cutoff) {
                    break;
                }
                if (compatible(p, q)) {
                    remaining.add(q);
                }
            }
            search(remaining, need - 1, total + p);
        }
    }

    static int minimumSum(int size, int bound) {
        Solver solver = new Solver(bound);
        solver.search(solver.candidates, size, 0);
        if (solver.best == bound) {
            throw new IllegalStateException("No set found below the sum bound");
        }
        return solver.best;
    }

    public static void main(String[] args) {
        System.out.println(minimumSum(5, 30_000));
    }
}
