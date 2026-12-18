import java.util.Arrays;
import java.util.Locale;

class Solver {
    static final long MOD = 10_000_000_000_000_000L;

    static boolean[] sieve(int n) {
        boolean[] prime = new boolean[n + 1];
        Arrays.fill(prime, 2, n + 1, true);
        for (int p = 2; p * p <= n; ++p) {
            if (!prime[p]) continue;
            for (int i = p * p; i <= n; i += p) prime[i] = false;
        }
        return prime;
    }

    static long solve(int limit) {
        boolean[] prime = sieve(limit - 1);
        int total = 0;
        for (int i = 2; i < limit; ++i) {
            if (prime[i]) total += i;
        }
        long[] ways = new long[total / 2 + 1];
        ways[0] = 1;
        int used = 0;
        for (int p = 2; p < limit; ++p) {
            if (!prime[p]) continue;
            int half = (used + p) / 2;
            // Restore the old coefficients needed beyond the previous midpoint.
            for (int s = used / 2 + 1; s <= half; ++s) {
                ways[s] = s <= used ? ways[used - s] : 0;
            }
            for (int s = half; s >= p; --s) {
                ways[s] += ways[s - p];
                if (ways[s] >= MOD) ways[s] -= MOD;
            }
            used += p;
        }
        prime = sieve(total);
        long answer = 0;
        for (int s = 2; s <= total; ++s) {
            if (prime[s]) answer = (answer + ways[Math.min(s, total - s)]) % MOD;
        }
        return answer;
    }

    public static void main(String[] args) {
        System.out.printf(Locale.ROOT, "%016d%n", solve(5000));
    }
}
