class Solver {
    static final long mod = 1000000007;

    static long half(long x) {
        return (x + (x % 2) * mod) / 2;
    }

    static long solve(int m, int w) {
        int r = w - 3, size = 1;
        while (size <= r) size *= 2;
        long ties = 0, both = 0;
        for (int mask = 0; mask < size; ++mask) {
            int[] poly = new int[2*r + 1];
            for (int d = -r; d <= r; ++d) {
                for (int g = 0; g <= r - Math.abs(d); ++g) {
                    int count = (w - 1 - g - Math.abs(d)) / 2;
                    poly[d+r] += (Integer.bitCount(mask & g) & 1) != 0 ? -count : count;
                }
            }
            long[] dp = {1};
            long[] left = dp;
            for (int t = 0; t < (m+1)/2; ++t) {
                if (t == m/2) left = dp;
                long[] next = new long[2*r*(t+1) + 1];
                for (int j = 0; j <= 2*r; ++j) {
                    if (poly[j] == 0) continue;
                    for (int i = 0; i <= 2*r*t; ++i) next[i+j] += dp[i] * poly[j];
                }
                for (int i = 0; i <= 2*r*(t+1); ++i) next[i] = (next[i] % mod + mod) % mod;
                dp = next;
            }
            // Align the two symmetric powers at their centers.
            long[] small = m%2 == 1 ? left : dp;
            long center = 0;
            for (int i = 0; i < small.length; ++i)
                center = (center + small[i]*dp[i+(m%2)*r]) % mod;
            if (mask == 0) ties = center;
            both = (both + center) % mod;
        }
        // Average over all xor characters.
        for (int n = size; n > 1; n /= 2) both = half(both);
        long count = w*(w-1)*(w-2)/6, total = 1;
        for (int i = 0; i < m; ++i) total = total * count % mod;
        return (half((total + ties) % mod) + mod - both) % mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(8, 64));
    }
}
