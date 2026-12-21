class Solver {
    static final long MOD = 1000000007;

    static long solve(long n) {
        // m[i][j] sums x^i * popcount(x)^j for 0 <= x < prefix.

        long[][] m = new long[3][3];
        long prefix = 0, ones = 0, mask = 1;
        while (mask <= (n+1)/2) mask *= 2;
        for (; mask > 0; mask /= 2) {
            long[][] next = new long[3][3];
            for (int i = 0; i < 3; ++i) {
                long[] even = new long[3], odd = new long[3];
                for (int j = 0; j < 3; ++j) {
                    even[j] = odd[j] = (1 << i) * m[i][j];
                    if (i == 1) odd[j] += m[0][j];
                    if (i == 2) odd[j] += 4*m[1][j] + m[0][j];
                }
                next[i][0] = (even[0] + odd[0]) % MOD;
                next[i][1] = (even[1] + odd[1] + odd[0]) % MOD;
                next[i][2] = (even[2] + odd[2] + 2*odd[1] + odd[0]) % MOD;
            }
            prefix = 2*prefix % MOD;
            if (((n+1) & mask) != 0) {
                long power = 1;
                for (int i = 0; i < 3; ++i) {
                    long term = power;
                    for (int j = 0; j < 3; ++j) {
                        next[i][j] = (next[i][j] + term) % MOD;
                        term = term * ones % MOD;
                    }
                    power = power * prefix % MOD;
                }
                ++prefix;
                ++ones;
            }
            m = next;
        }
        return m[2][2];
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000000000000L));
    }
}
