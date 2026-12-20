class Solver {
    static int solve(int n) {
        int[] pos = new int[n + 1], start = new int[n + 1], tail = new int[n];
        java.util.Arrays.fill(pos, -1);
        int value = 1;
        for (int i = 0; i < n; ++i) {
            value = 3 * value % (n + 1);
            if (value == 0 || pos[value] >= 0)
                throw new IllegalArgumentException("Card labels must be a permutation");
            pos[value] = i;
        }
        // Row i stores intervals [i, j] starting at index start[i].
        for (int i = 2; i <= n; ++i) start[i] = start[i-1] + n - i + 2;
        int[] dp = new int[n * (n + 1) / 2];
        for (int j = 2; j <= n; ++j) {
            for (int i = j - 1; i >= 1; --i) {
                tail[i] = dp[start[i+1] + j-i-1] + Math.abs(pos[i] - pos[j]);
                int best = tail[i];
                for (int k = i + 1; k < j; ++k)
                    best = Math.min(best, dp[start[i] + k-i] + tail[k]);
                dp[start[i] + j-i] = best;
            }
        }
        return dp[n-1];
    }

    public static void main(String[] args) {
        System.out.println(solve(976));
    }
}
