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

        int high = (int) (limit / (root + 1));
        int end = root + high + 1;
        long[] dp = new long[end];
        // Small x use a prefix count. Index end-i represents floor(limit/i).
        for (int x = 1; x <= root; ++x)
            dp[x] = dp[x - 1] + (mu[x] != 0 ? 1 : 0);
        for (int d = 1; d <= root; ++d) {
            if (mu[d] == 0) continue;
            long bound = limit / ((long) d * d);
            for (int i = 1; i <= high && i <= bound; ++i)
                dp[end - i] += mu[d] * (bound / i);
        }

        // Increasing x allows the smallest factor f to be used repeatedly.
        for (int f = root; f >= 2; --f) {
            if (mu[f] == 0) continue;
            long square = (long) f * f, skip = dp[f - 1];
            for (long x = square; x <= root; ++x)
                dp[(int) x] += dp[(int) (x / f)] - skip;
            long bound = limit / f;
            int split = high / f;
            for (int i = (int) Math.min(high, limit / square); i >= 1; --i) {
                int j = i <= split ? end - i * f : (int) (bound / i);
                dp[end - i] += dp[j] - skip;
            }
        }
        return dp[end - 1] - 1;
    }

    public static void main(String[] args) {
        System.out.println(solve(10_000_000_000L));
    }
}
