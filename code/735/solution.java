class Solver {
    static long triples(long x) {
        long total = 0, b = 1;
        for (; b * b * b <= x; ++b) {
            long q = x / b, s = (long) Math.sqrt(q);
            for (long a = b; a <= s; ++a)
                total += ((q / a + 1) / 2) * (a >= 2 * b ? 2 : 1);
            long cut = Math.max(s, 2 * b - 1);
            for (long t = 1; t <= s; t += 2) {
                long top = q / t;
                total += top - s + (top > cut ? top - cut : 0);
            }
        }
        // For larger b, the odd factor t must be small.
        for (long t = 1; t <= x / (b * b); t += 2) {
            long q = x / t, s = (long) Math.sqrt(q);
            for (long j = b; j <= s; ++j) {
                long top = q / j;
                total += top - j + 1 + (top >= 2 * j ? top - 2 * j + 1 : 0);
            }
        }
        return total;
    }

    static long solve(long n) {
        int r = (int) Math.sqrt(n);
        int[] mu = new int[r + 1];
        java.util.Arrays.fill(mu, 1);
        for (int p = 3; p <= r; p += 2) {
            if (mu[p] != 1) continue;
            for (int j = p; j <= r; j += 2 * p) mu[j] *= -p;
            long square = (long) p * p;
            for (long j = square; j <= r; j += 2 * square) mu[(int) j] = 0;
        }
        long total = 0;
        for (long k = 1; k <= r; k += 2) {
            if (mu[(int) k] == 0) continue;
            long term = triples(n / (k * k));
            total += mu[(int) k] > 0 ? term : -term;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000000L));
    }
}
