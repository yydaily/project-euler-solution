class Solver {
    static int solve(int n) {
        final int mod = 1000000007, mean = 2*(n-1);
        int[][] dp = new int[n+1][n*mean+1];
        dp[0][0] = 1;
        for (int v = 0; v <= 2*mean; ++v) {
            for (int k = 1; k <= n; ++k) {
                int low = Math.max(2*k*(k-1), v+2*(k-1)*(k-2));
                int high = Math.min(Math.min(k*v, k*mean),
                                    Math.min(v+(k-1)*mean, n*mean-(n-k)*v));
                for (int s = low; s <= high; ++s) {
                    int count = dp[k][s]+dp[k-1][s-v];
                    dp[k][s] = count >= mod ? count-mod : count;
                }
            }
        }
        return dp[n][n*mean];
    }

    public static void main(String[] args) {
        System.out.println(solve(100));
    }
}
