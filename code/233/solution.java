import java.util.Arrays;

class Solver {
    static int[] primesOneModFour(int bound) {
        boolean[] composite = new boolean[bound + 1];
        for (int p = 2; p * p <= bound; ++p) {
            if (composite[p]) continue;
            for (int i = p * p; i <= bound; i += p) composite[i] = true;
        }
        int[] primes = new int[bound / 4];
        int count = 0;
        for (int i = 5; i <= bound; i += 4) {
            if (!composite[i]) primes[count++] = i;
        }
        return Arrays.copyOf(primes, count);
    }

    static long multiplyPower(long base, int p, int exponent, long limit) {
        for (int i = 0; i < exponent; ++i) {
            if (base > limit / p) return limit + 1;
            base *= p;
        }
        return base;
    }

    static long solve(long limit) {
        // The smallest core is 5^3 * 13^2 * 17.
        int[] primes = primesOneModFour((int) (limit / (125 * 169)));
        int bound = (int) (limit / (125 * 169 * 17));
        boolean[] excluded = new boolean[bound + 1];
        for (int p : primes) {
            if (p > bound) break;
            for (int i = p; i <= bound; i += p) excluded[i] = true;
        }
        long[] prefix = new long[bound + 1];
        for (int i = 1; i <= bound; ++i) {
            prefix[i] = prefix[i - 1] + (excluded[i] ? 0 : i);
        }

        long total = 0;
        for (int[] pair : new int[][]{{10, 2}, {7, 3}, {3, 2}}) {
            int a = pair[0], b = pair[1];
            for (int p : primes) {
                long power = multiplyPower(1, p, a, limit);
                if (power > limit) break;
                for (int q : primes) {
                    long base = multiplyPower(power, q, b, limit);
                    if (base > limit) break;
                    if (p == q) continue;
                    if (a != 3) {
                        total += base * prefix[(int) (limit / base)];
                        continue;
                    }
                    // Only the (3, 2, 1) pattern needs a third prime.
                    for (int r : primes) {
                        long core = base * r;
                        if (core > limit) break;
                        if (r != p && r != q) total += core * prefix[(int) (limit / core)];
                    }
                }
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(100_000_000_000L));
    }
}
