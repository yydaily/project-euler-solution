class Solver {
    static final long MOD = 101 * 101 * 101 * 101;

    static long power(long base, long n) {
        long result = 1;
        for (; n > 0; n /= 2) {
            if (n % 2 == 1) result = result * base % MOD;
            base = base * base % MOD;
        }
        return result;
    }

    static long solve(int g, long limit, long n) {
        int bound = (int) (limit / g);
        int bits = 0;
        for (int x = bound; x > 0; x /= 2) ++bits;
        long[] powers = new long[bits + 1], weight = new long[bits];
        for (int e = 0; e <= bits; ++e) powers[e] = power(e, n);
        for (int e = 1; e < bits; ++e) {
            weight[e] = (powers[e + 1] - 2 * powers[e] + powers[e - 1] + 2 * MOD) % MOD;
        }

        int[] factor = new int[bound + 1];
        long[] ways = new long[bound + 1];
        ways[1] = 1;
        long total = (limit - g + 1) % MOD;
        for (int k = 2; k <= bound; ++k) {
            if (factor[k] == 0) {
                for (int j = k; j <= bound; j += k) factor[j] = k;
            }
            int p = factor[k], rest = k / p, e = 1;
            while (rest % p == 0) {
                rest /= p;
                ++e;
            }
            ways[k] = ways[rest] * weight[e] % MOD;
            long choices = (limit / k - g + 1) % MOD;
            total = (total + ways[k] * choices) % MOD;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000, 1000000000000L, 1000000000000000000L));
    }
}
