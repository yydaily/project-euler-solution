import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

class Solver {
    static final List<Integer> primes = new ArrayList<>();
    static final Map<Integer, Integer> pi = new HashMap<>();

    static void sieve(int n) {
        // All later arguments are floor quotients of n, in decreasing order.
        List<Integer> values = new ArrayList<>();
        for (int i = 1; i <= n; i = n/(n/i) + 1) {
            values.add(n/i);
            pi.put(n/i, n/i - 1);
        }
        for (int p = 2; p*p <= n; ++p) {
            int before = pi.get(p-1);
            if (pi.get(p) == before) continue;
            primes.add(p);
            for (int x : values) {
                if (x < p*p) break;
                pi.put(x, pi.get(x) - (pi.get(x/p) - before));
            }
        }
    }

    static long visit(int bound, int first, int[] poly) {
        // Count every single remaining prime of exponent one in one step.
        int half = poly.length/2;
        int width = poly[half] + (half > 0 ? poly[half-1] : 0);
        long total = (long) (pi.get(bound) - first) * width;
        for (int i = first; i < primes.size(); ++i) {
            int p = primes.get(i);
            if (p*p > bound) break;
            int rest = bound/p;
            for (int e = 1; rest > 0; ++e, rest /= p) {
                // Multiply by 1 + x + ... + x^e with a sliding window.
                int[] next = new int[poly.length+e];
                int window = 0;
                for (int j = 0; j < next.length; ++j) {
                    if (j < poly.length) window += poly[j];
                    if (j > e) window -= poly[j-e-1];
                    next[j] = window;
                }
                if (e > 1) total += next[next.length/2];
                if (rest > p) total += visit(rest, i+1, next);
            }
        }
        return total;
    }

    public static void main(String[] args) {
        int n = 100000000;
        sieve(n);
        System.out.println(1 + visit(n, 0, new int[]{1}));
    }
}
