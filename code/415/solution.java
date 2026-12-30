class Solver {
    static final long MOD = 100000000;

    static long power(long x, long n) {
        long result = 1;
        for (; n != 0; n >>= 1) {
            if ((n & 1) != 0) result = result * x % MOD;
            x = x * x % MOD;
        }
        return result;
    }

    static long sums(long n, int j) {
        long r = n % (6 * MOD);
        if (j == 0) return r % MOD;
        if (j == 1) return r * (r + 1) / 2 % MOD;
        return r * (r + 1) % (6 * MOD) * (2 * r + 1) % (6 * MOD) / 6;
    }

    static long weighted(long n, int j) {
        long p = power(2, n), x = n % MOD;
        long value = p - 1;
        if (j == 1) value = (x - 1) * p + 1;
        if (j == 2) value = (x * x - 2 * x + 3) % MOD * p - 3;
        return (value - sums(n, j)) % MOD;
    }

    static long solve(long n) {
        int bound = (int)Math.min(n, 6000000);
        int cutoff = (int)(n / (bound + 1));
        int[] h = new int[bound + 1];
        int p = 1;
        for (int i = 1; i <= bound; ++i) {
            h[i] = p - 1;
            p = (int)(2 * p % MOD);
        }
        // Invert the divisor sum one prime at a time, in descending order.
        boolean[] composite = new boolean[bound + 1];
        for (int d = 2; d <= bound / 2; ++d) {
            if (composite[d]) continue;
            for (int i = bound / d; i >= 1; --i) {
                h[i*d] = (int)((h[i*d] - h[i]) % MOD);
                if (i > 1) composite[i*d] = true;
            }
        }
        long side = (n + 1) % MOD;
        long answer = power(power(2, n + 1), n + 1) - 1 - side * side;
        answer -= 2 * side * ((side * weighted(n, 0) - weighted(n, 1)) % MOD);
        int[] small = new int[bound + 1];
        long[] large = new long[cutoff + 1];
        for (int j = 0; j < 3; ++j) {
            for (int i = 1; i <= bound; ++i) {
                if (j > 0) h[i] = (int)((long)h[i] * i % MOD);
                small[i] = (int)((small[i-1] + h[i]) % MOD);
            }
            for (int k = cutoff; k > 0; --k) {
                long x = n / k, sum = weighted(x, j);
                long root = (long)Math.sqrt(x), atRoot = sums(root, j);
                // Pair the two sides of i*d <= x, sharing one quotient per index.
                for (long i = 1; i <= root; ++i) {
                    long q = x / i;
                    if (i > 1) {
                        long prefix = k*i <= cutoff ? large[(int)(k*i)] : small[(int)q];
                        long coeff = j == 0 ? 1 : (j == 1 ? i : i*i % MOD);
                        sum -= coeff * prefix;
                    }
                    sum = (sum - h[(int)i] * (sums(q, j) - atRoot)) % MOD;
                }
                large[k] = sum;
            }
            long previous = 0;
            for (long l = 1; l <= n; ) {
                long q = n / l, r = n / q;
                long current = r <= bound ? small[(int)r] : large[(int)q];
                long a = side * (q % MOD) % MOD, b = sums(q, 1);
                long factor = j == 0 ? a * a : (j == 1 ? -2 * a * b : b * b);
                answer = (answer - 2 * (factor % MOD) * (current - previous)) % MOD;
                previous = current;
                l = r + 1;
            }
        }
        return (answer + MOD) % MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000000L));
    }
}
