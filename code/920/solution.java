import java.util.*;
class Solver {
    static final int[] primes = {2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43, 47, 53};
    static final int[] powers = new int[16];
    static final Map<Integer, Long> best = new HashMap<>();

    static long minimum(int count, int k, long limit) {
        int extra = count;
        int[] need = new int[16];
        for (int i = 0; k > 1; ++i) {
            while (k % primes[i] == 0) {
                k /= primes[i];
                ++need[i];
                if (need[i] == 1) --extra;
            }
        }
        if (extra < 0) return 0;
        for (int i = 0; extra > 0; ++i) {
            if (need[i] == 0) {
                need[i] = 1;
                --extra;
            }
        }

        // Assign the smallest sufficient exponent to each prime, largest prime first.
        int used = 0;
        long x = 1;
        for (int i = 15; i >= 0; --i) {
            if (need[i] == 0) continue;
            int j = count - 1;
            while (j >= 0 && ((used & (1 << j)) != 0 || powers[j] < need[i])) --j;
            if (j < 0) return 0;
            used |= 1 << j;
            for (int e = 0; e < powers[j]; ++e) {
                if (x > limit / primes[i]) return 0;
                x *= primes[i];
            }
        }
        return x;
    }

    static void visit(int depth, int cap, long bound, int k, long limit) {
        Long current = best.get(k);
        long upper = current == null ? limit : current - 1;
        if (bound <= upper) {
            long x = minimum(depth, k, upper);
            if (x > 0) best.put(k, x);
        }

        // Children have different divisor counts, so keep the original limit.

        for (int e = 1; e <= cap && bound <= limit / primes[depth]; ++e) {
            bound *= primes[depth];
            powers[depth] = e;
            visit(depth + 1, e, bound, k * (e + 1), limit);
        }
    }

    static long solve(long limit) {
        best.clear();
        visit(0, 53, 1, 1, limit);
        long total = 0;
        for (long value : best.values()) total += value;
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000000000000L));
    }
}
