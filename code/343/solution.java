class Solver {
    static long solve(int limit) {
        long[] best = new long[limit + 1], rest = new long[limit + 1];
        for (int p = 2; p <= limit + 1; ++p) {
            if (best[p - 1] != 0) continue;
            for (int j = p - 1; j <= limit; j += p) best[j] = p;
        }
        for (int i = 1; i <= limit; ++i) rest[i] = 1L * i * (i - 1) + 1;

        long total = 0;
        for (int i = 1; i <= limit; ++i) {
            long p = rest[i];
            total += Math.max(best[i], p) - 1;
            if (p == 1 || p > 2 * limit) continue;
            // Visit each later root once, including the double-root case p = 3.
            for (long start : new long[]{i + p, p + 1 - i}) {
                if (start <= i) continue;
                for (int j = (int) start; j <= limit; j += (int) p) {
                    best[j] = Math.max(best[j], p);
                    do {
                        rest[j] /= p;
                    } while (rest[j] % p == 0);
                }
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(2000000));
    }
}
