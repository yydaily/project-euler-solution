import java.util.ArrayList;
import java.util.HashMap;

class Solver {
    static long gcd(long a, long b) {
        while (b != 0) {
            long r = a%b;
            a = b;
            b = r;
        }
        return a;
    }

    static long count(long n, ArrayList<Integer> divisors) {
        var coeff = new HashMap<Long, Long>();
        coeff.put(1L, 1L);
        for (int d : divisors) {
            var change = new HashMap<Long, Long>();
            for (var entry : coeff.entrySet()) {
                long k = entry.getKey(), m = k/gcd(k, d)*d;
                if (m <= n) change.merge(m, -entry.getValue(), Long::sum);
            }
            change.forEach((m, c) -> {
                if (coeff.merge(m, c, Long::sum) == 0) coeff.remove(m);
            });
        }
        long result = 0;
        for (var entry : coeff.entrySet())
            result += entry.getValue()*(n/entry.getKey());
        return result;
    }

    static long solve(int rows, long n) {
        var cache = new HashMap<ArrayList<Integer>, Long>();
        long total = 0;
        for (int i = 1; i <= rows; i++) {
            // Only the last row containing each product counts it.
            boolean[] used = new boolean[rows+1];
            for (int j = i+1; j <= rows; j++) used[j/(int)gcd(i, j)] = true;
            var keep = new ArrayList<Integer>();
            for (int d = 2; d <= rows; d++) {
                if (!used[d]) continue;
                keep.add(d);
                for (int k = d+d; k <= rows; k += d) used[k] = false;
            }
            total += cache.computeIfAbsent(keep, key -> count(n, key));
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(64, 10000000000000000L));
    }
}
