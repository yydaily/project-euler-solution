import java.util.ArrayList;
import java.util.Arrays;

class Solver {
    static long multiply(long a, long b, long mod) {
        if (mod <= 5000000) return a * b % mod;
        // Only the final 16-digit suffix needs overflow-safe multiplication.
        long result = 0;
        while (b > 0) {
            if ((b & 1) != 0) result = (result + a) % mod;
            a = 2 * a % mod;
            b >>= 1;
        }
        return result;
    }

    static long fib(int n, long mod) {
        long a = 0, b = 1;
        int bit = 1;
        while (bit <= n / 2) bit *= 2;
        for (; bit != 0; bit >>= 1) {
            long c = multiply(a, (2 * b - a + mod) % mod, mod);
            long d = (multiply(a, a, mod) + multiply(b, b, mod)) % mod;
            a = (n & bit) == 0 ? c : d;
            b = (n & bit) == 0 ? d : (c + d) % mod;
        }
        return a;
    }

    static int rank(int p) {
        if (p == 5) return 5;
        int r = (p % 5 == 1 || p % 5 == 4) ? p - 1 : p + 1;
        int rest = r;
        for (int q = 2; q * q <= rest; q += (q == 2 ? 1 : 2)) {
            if (rest % q != 0) continue;
            while (rest % q == 0) rest /= q;
            while (r % q == 0 && fib(r / q, p) == 0) r /= q;
        }
        if (rest > 1 && fib(r / rest, p) == 0) r /= rest;
        return r;
    }

    static int findIndex(int target) {
        int limit = 160000000, cap = limit / 32;
        boolean[] composite = new boolean[cap + 1];
        var steps = new ArrayList<Integer>();
        for (int p = 2; p <= cap; ++p) {
            if (composite[p]) continue;
            if (p <= cap / p)
                for (int j = p * p; j <= cap; j += p) composite[j] = true;
            long step = (long)p * rank(p);
            if (step <= limit) steps.add((int) step);
        }
        // Each segment represents [start, start+size), with offsets from zero.
        final int block = 2_000_000;
        boolean[] excluded = new boolean[block];
        for (int start = 1; start <= limit; start += block) {
            int size = Math.min(block, limit + 1 - start);
            Arrays.fill(excluded, false);
            for (int step : steps) {
                int first = (step - start % step) % step;
                for (int i = first; i < size; i += step) excluded[i] = true;
            }
            for (int i = 0; i < size; ++i)
                if (!excluded[i] && --target == 0) return start + i;
        }
        throw new IllegalArgumentException("Increase the index bound");
    }

    public static void main(String[] args) {
        int n = findIndex(100000000);
        double root = Math.sqrt(5);
        double x = n * Math.log10((1 + root) / 2) - Math.log10(root);
        System.out.printf(java.util.Locale.ROOT, "%016d,%.1fe%d%n",
                          fib(n, 10000000000000000L), Math.pow(10, x - (int)x), (int)x);
    }
}
