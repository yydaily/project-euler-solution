class Solver {
    static final long MOD = 1234567891;

    static long inverse(long x) {
        if (x == 1) return 1;
        return MOD - MOD / x * inverse(MOD % x) % MOD;
    }

    static long solve(int n, int days) {
        long[][] run = new long[n+1][n+1];
        long[][] dp = new long[n+1][n+1];
        long[] poly = new long[n+1];
        poly[0] = 1;
        for (int k = 1; k <= n; ++k) {
            // poly contains the coefficients of (2+y)^(k-1).
            for (int i = k; i <= n; ++i) {
                run[i][k] = poly[i-k];
                if (i > k) run[i][k] += poly[i-k-1];
                run[i][k] %= MOD;
            }
            run[k][k] = (run[k][k] - k + MOD) % MOD;
            for (int j = k; j > 0; --j) {
                poly[j] = (2 * poly[j] + poly[j-1]) % MOD;
            }
            poly[0] = 2 * poly[0] % MOD;
        }

        dp[0][0] = 1;
        for (int i = 1; i <= n; ++i) {
            for (int k = 0; k <= i; ++k) dp[i][k] = dp[i-1][k];
            for (int len = 2; len <= i; ++len) {
                int before = Math.max(0, i-len-1);
                for (int k = (len+1)/2; k <= len; ++k) {
                    for (int j = 0; j <= before; ++j) {
                        dp[i][k+j] = (dp[i][k+j] + run[len][k] * dp[before][j]) % MOD;
                    }
                }
            }
        }
        long answer = 0;
        long choose = 1;
        for (int k = 0; k <= n; ++k) {
            answer = (answer + dp[n][k] * choose) % MOD;
            choose = choose * (days/2-k) % MOD * inverse(k+1) % MOD;
        }
        return answer;
    }

    public static void main(String[] args) {
        System.out.println(solve(123, 4567891));
    }
}
