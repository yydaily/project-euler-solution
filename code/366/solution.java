import java.util.HashMap;
import java.util.Map;
import java.util.TreeSet;

class Solver {
    static final long MOD = 100000000;
    static final TreeSet<Long> fib = new TreeSet<>();
    static final Map<Long, Long> memo = new HashMap<>();

    static long triangle(long m) {
        m %= 2 * MOD;  // Keep the factor of two until after division.
        return m * (m + 1) / 2 % MOD;
    }

    static long prefix(long n) {
        if (n < 3) return 0;
        if (memo.containsKey(n)) return memo.get(n);
        long f = fib.floor(n), t = n - f, h = (f - 1) / 2;
        // M(f+i) = i for 2*i < f, otherwise M(i).
        long total = prefix(f - 1) + triangle(Math.min(t, h));
        if (t > h) total += prefix(t) - prefix(h);
        long result = (total + MOD) % MOD;
        memo.put(n, result);
        return result;
    }

    public static void main(String[] args) {
        long limit = 1000000000000000000L;
        long a = 1, b = 2;
        while (a <= limit) {
            fib.add(a);
            long next = a + b;
            a = b;
            b = next;
        }
        System.out.println(prefix(limit));
    }
}
