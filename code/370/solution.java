import java.util.Arrays;

class Solver {
    static int[] freeCount;
    static byte[] mu;
    static int[] prefix;

    static long root(long n) {
        long r = (long) Math.sqrt(n);
        if (r*r > n) --r;
        if ((r+1)*(r+1) <= n) ++r;
        return r;
    }

    static long squarefree(long u) {
        if (u < freeCount.length) return freeCount[(int) u];
        // Count pairs d^2*j <= u directly for small d and by j for the rest.
        int cut = (int) Math.cbrt(u);
        long count = 0;
        for (int d = 1; d <= cut; ++d)
            if (mu[d] != 0) count += mu[d] * (u / ((long) d*d));
        long last = u / ((long) (cut + 1) * (cut + 1));
        for (long j = 1; j <= last; ++j)
            count += prefix[(int) root(u / j)] - prefix[cut];
        return count;
    }

    static long solve(long limit) {
        int split = (int) Math.min(16000, limit / 3);
        int cap = (int) Math.min(12000000, limit / 3);
        freeCount = new int[cap + 1];
        Arrays.fill(freeCount, 1);
        freeCount[0] = 0;
        for (int d = 2; d*d <= cap; ++d)
            for (int i = d*d; i <= cap; i += d*d) freeCount[i] = 0;
        for (int i = 1; i <= cap; ++i) freeCount[i] += freeCount[i-1];

        // For larger arguments count squarefree scales by Mobius inversion.
        int m = (int) root(limit / 3);
        mu = new byte[m + 1];
        Arrays.fill(mu, (byte) 1);
        boolean[] composite = new boolean[m + 1];
        for (int p = 2; p <= m; ++p) {
            if (composite[p]) continue;
            for (int i = p; i <= m; i += p) {
                mu[i] = (byte) -mu[i];
                if (i > p) composite[i] = true;
            }
            for (long i = (long) p*p; i <= m; i += (long) p*p) mu[(int) i] = 0;
        }

        prefix = new int[m + 1];
        for (int i = 1; i <= m; ++i) prefix[i] = prefix[i-1] + mu[i];

        // Sides are s*x^2, s*x*(x+h), s*(x+h)^2. Strict triangle inequality.
        int[] low = new int[(int) root(limit / 13) + 1];
        for (int h = 0; h < low.length; ++h)
            low[h] = (int) ((h + root(5L*h*h)) / 2 + 1);

        long total = 0;
        for (int s = 1; s <= split; ++s) {
            if (freeCount[s] == freeCount[s-1]) continue;
            long bound = limit / s;
            for (int h = 0; 13L*h*h <= bound; ++h) {
                long high = (root(12*bound - 3L*h*h) - 3L*h) / 6;
                total += Math.max(0, high - low[h] + 1);
            }
        }

        // Above the split, enumerate pairs and count all eligible scales at once.
        long bound = limit / (split + 1);
        for (int h = 0; 13L*h*h <= bound; ++h) {
            long high = (root(12*bound - 3L*h*h) - 3L*h) / 6;
            for (long x = low[h]; x <= high; ++x) {
                long q = 3*x*(x+h) + (long) h*h;
                total += squarefree(limit / q) - freeCount[split];
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(25000000000000L));
    }
}
