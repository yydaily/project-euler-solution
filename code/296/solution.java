class Solver {
    // Sum floor((a*i + b) / m) for 0 <= i < n.
    static long floorSum(int n, int m, int a, int b) {
        long total = 0;
        while (true) {
            total += 1L * n * (n - 1) / 2 * (a / m) + 1L * n * (b / m);
            a %= m;
            b %= m;
            int y = a * n + b;
            if (y < m) return total;
            n = y / m;
            b = y % m;
            int tmp = a;
            a = m;
            m = tmp;
        }
    }

    static long solve(int limit) {
        if (limit < 6) return 0;
        int bound = limit / 3;
        int[] mu = new int[bound + 1];
        mu[1] = 1;
        for (int d = 1; d <= bound; ++d)
            for (int i = 2 * d; i <= bound; i += d)
                mu[i] -= mu[d];

        for (int d = 1; d <= bound; ++d) mu[d] += mu[d - 1];

        long total = 0;
        for (int t = 2; t <= bound; ++t) {
            int cap = limit / t;
            for (int g = 2; 3 * g <= 2 * cap; ++g) {
                // Group consecutive k with the same upper bound on d.
                for (int high = g / 2; high > 0; ) {
                    int d = cap / (2 * g - high);
                    if (d == 0) break;
                    int low = Math.max(1, 2 * g - cap / d);
                    if (mu[d] != 0)
                        total += mu[d] * floorSum(high - low + 1, g, t, g * (t / 2 + 1) - high * t);
                    high = low - 1;
                }
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000));
    }
}
