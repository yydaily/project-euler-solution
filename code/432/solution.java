class Solver {
    public static void main(String[] args) {
        long n = 100000000000L, mod = 1000000000;
        int k = 510510, limit = 5000000;
        int[] small = new int[limit + 1];
        int[] prefix = new int[k + 1];
        boolean[] composite = new boolean[limit + 1];
        for (int i = 1; i <= limit; i++) small[i] = i;
        for (int i = 1; i <= k; i++) prefix[i] = 1;
        for (int p = 2; p <= limit; p++) {
            if (composite[p]) continue;
            if (p <= limit / p)
                for (int j = p * p; j <= limit; j += p) composite[j] = true;
            if (k % p == 0) {
                for (int j = p; j <= k; j += p) prefix[j] = 0;
            } else {
                for (int j = p; j <= limit; j += p) small[j] -= small[j] / p;
            }
        }
        for (int j = 1; j <= k; j++) prefix[j] += prefix[j - 1];
        for (int j = 1; j <= limit; j++) small[j] = (int) ((small[j] + small[j - 1]) % mod);

        int last = (int) (n / (limit + 1));
        int[] large = new int[last + 1];
        for (int i = last; i >= 1; i--) {
            // Starting at i = 1, only coprime multipliers d lead to i*d.
            if (prefix[i] == prefix[i - 1]) continue;
            long x = n / i;
            long value = (x % (2 * mod)) * ((x + 1) % (2 * mod)) / 2 % mod;
            long previous = 1;
            for (long d = 2, end; d <= x; d = end + 1) {
                long q = x / d;
                end = x / q;
                long count = end / k * prefix[k] + prefix[(int) (end % k)];
                if (count == previous) continue;
                long sub = q <= limit ? small[(int) q] : large[(int) (n / q)];
                value -= (count - previous) % mod * sub % mod;
                previous = count;
            }
            large[i] = (int) ((value % mod + mod) % mod);
        }
        System.out.println(large[1] * (long) prefix[k] % mod);
    }
}
