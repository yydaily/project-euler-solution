class Solver {
    static final int MOD = 998244353;

    static int solve(int n) {
        int answer = 0;
        for (int start = 0; start < 4; ++start) {
            int[][] dp = new int[4][n+1], next = new int[4][n+1];
            dp[start][0] = 1;
            for (int col = 0; col < 2*n; ++col) {
                for (int[] row : next) java.util.Arrays.fill(row, 0);
                for (int mask = 0; mask < 4; ++mask) {
                    for (int left = 0; left < 4; ++left) {
                        for (int right = 0; right < 4; ++right) {
                            if ((left & right) != 0) continue;
                            int match = mask & left;
                            int gain = (match & 1) + (match >> 1);
                            if ((left | right) == 0) ++gain;
                            for (int k = gain; k <= n; ++k) {
                                int sum = next[right][k] + dp[mask][k-gain];
                                next[right][k] = sum >= MOD ? sum-MOD : sum;
                            }
                        }
                    }
                }
                int[][] tmp = dp;
                dp = next;
                next = tmp;
            }
            int end = (start >> 1) | ((start & 1) << 1);
            answer = (answer+dp[end][n])%MOD;
        }
        return answer;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000));
    }
}
