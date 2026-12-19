class Solver {
    static long triangle(long x) {
        x %= 2000000000;
        return x * (x + 1) / 2 % 1000000000;
    }

    public static void main(String[] args) {
        long n = 100000000000L, mod = 1000000000;
        int limit = 2000000;
        int[] small = new int[limit + 1];
        for (int i = 1; i <= limit; i++)
            for (int j = i; j <= limit; j += i) small[j] += i;
        long t = 0, previous = 0;
        for (int j = 1; j <= limit; j++) {
            t = (t + small[j]) % mod;
            long square = t * t % mod;
            small[j] = (int) ((square - previous + mod) % mod);
            previous = square;
        }

        // Invert the divisor sum in descending order for each prime.
        boolean[] composite = new boolean[limit + 1];
        for (int p = 2; p <= limit; p++) {
            if (composite[p]) continue;
            for (int k = limit / p; k > 0; k--) {
                if (k > 1) composite[p * k] = true;
                small[p * k] = (int) ((small[p * k] + mod - (long) p * small[k] % mod) % mod);
            }
        }
        for (int j = 1; j <= limit; j++) small[j] = (int) ((small[j] + small[j - 1]) % mod);

        int last = (int) (n / (limit + 1));
        int[] large = new int[last + 1];
        for (int i = last; i > 0; i--) {
            long x = n / i, root = (long) Math.sqrt(x);
            long tailBase = triangle(root), subtract = 0;
            t = 0;
            for (int d = 1; d <= root; d++) {
                long q = x / d;
                long tail = triangle(q) - tailBase;
                t += d * q + tail;
                subtract += tail * (small[d] - small[d - 1]) % mod;
                if (d > 1) {
                    long sub = q <= limit ? small[(int) q] : large[(int) (n / q)];
                    subtract += d * sub % mod;
                }
            }
            t %= mod;
            large[i] = (int) (((t * t - subtract) % mod + mod) % mod);
        }
        System.out.println(large[1]);
    }
}
