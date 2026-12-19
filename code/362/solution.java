import java.util.Arrays;

class Solver {
    static long solve(long limit) {
        int root = (int) Math.sqrt(limit);
        int[] mu = new int[root + 1];
        boolean[] composite = new boolean[root + 1];
        Arrays.fill(mu, 1);
        for (int p = 2; p <= root; ++p) {
            if (composite[p]) continue;
            for (int i = p; i <= root; i += p) {
                mu[i] *= -1;
                if (i > p) composite[i] = true;
            }
            for (long i = (long) p * p; i <= root; i += (long) p * p) mu[(int) i] = 0;
        }

        // Store the distinct floor quotients in increasing order.
        int end = root + (int) (limit / (root + 1)) + 1;
        long[] x = new long[end], dp = new long[end];
        for (int i = 1; i < end; ++i) {
            x[i] = i <= root ? i : limit / (end - i);
            for (int d = 1; (long) d * d <= x[i]; ++d)
                if (mu[d] != 0) dp[i] += mu[d] * (x[i] / ((long) d * d));
        }

        // Increasing x allows the smallest factor f to be used repeatedly.
        for (int f = root; f >= 2; --f) {
            if (mu[f] == 0) continue;
            int start = Arrays.binarySearch(x, (long) f * f);
            if (start < 0) start = -start - 1;
            for (int i = start; i < end; ++i) {
                long y = x[i] / f;
                int j = y <= root ? (int) y : end - (int) (limit / y);
                dp[i] += dp[j] - dp[f - 1];
            }
        }
        return dp[end - 1] - 1;
    }

    public static void main(String[] args) {
        System.out.println(solve(10_000_000_000L));
    }
}
