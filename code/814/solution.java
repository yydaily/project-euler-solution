class Solver {
    static final int MOD = 998244353;

    static int solve(int n) {
        long answer = 0;
        for (int start = 0; start < 4; ++start) {
            if (start == 2) continue; // Same contribution as start 1.
            long[][] dp = new long[n+3][4];
            dp[2][start] = 1;
            for (int col = 0; col < 2*n; ++col) {
                // Row k represents k-2 pairs, with two zero rows for padding.
                for (int k = n+2; k >= 2; --k) {
                    long a = dp[k][0], b = dp[k][1], c = dp[k][2], d = dp[k][3];
                    long x = dp[k-1][0], y = dp[k-1][1], z = dp[k-1][2], w = dp[k-1][3];
                    long sum = a+b+c+d;
                    dp[k][0] = (3*a+b+c+x+3*(y+z+w)+dp[k-2][3]) % MOD;
                    dp[k][1] = (sum+a+b+z+w) % MOD;
                    dp[k][2] = (sum+a+c+y+w) % MOD;
                    dp[k][3] = sum % MOD;
                }
            }
            answer += start == 1 ? 2*dp[n+2][2] : dp[n+2][start];
        }
        return (int)(answer % MOD);
    }

    public static void main(String[] args) {
        System.out.println(solve(1000));
    }
}
