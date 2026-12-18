import java.util.*;

class Solver {
    static final long LIMIT = 10000000000L;
    static final int ROOT = 99999;
    static int[] factor = new int[ROOT + 1];
    static ArrayList<Integer> primes = new ArrayList<>();

    static long take(long value, int p, int exponent, TreeMap<Integer, Integer> pending) {
        long budget = (LIMIT - 1) / value;
        long power = 1;
        for (int i = 0; i < exponent; ++i) power *= p;
        if (power > budget) return 0;

        TreeMap<Integer, Integer> need = new TreeMap<>(pending);
        need.remove(p);
        for (int t = p - 1; t > 1; t /= factor[t]) {
            int q = factor[t];
            if (need.merge(q, 1, Integer::sum) == 3) need.remove(q);
        }
        long total = 0, step = 1L * p * p * p;
        while (true) {
            total += search(value * power, p, need);
            if (power > budget / step) break;
            power *= step;
        }
        return total;
    }

    static long search(long value, int ceiling, TreeMap<Integer, Integer> pending) {
        int forced = pending.isEmpty() ? 1 : pending.lastKey();
        long total = forced == 1 && value > 1 ? value : 0;
        if (forced > 1) {
            total += take(value, forced, pending.get(forced) == 1 ? 3 : 1, pending);
        }
        // A larger optional prime must occur at least twice.
        for (int p : primes) {
            if (p >= ceiling || 1L * p * p > (LIMIT - 1) / value) break;
            if (p > forced) total += take(value, p, 2, pending);
        }
        return total;
    }

    static long solve() {
        for (int p = 2; p <= ROOT; ++p) {
            if (factor[p] != 0) continue;
            primes.add(p);
            for (int j = p; j <= ROOT; j += p) factor[j] = p;
        }
        return search(1, ROOT + 1, new TreeMap<>());
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
