class Solver {
    public static void main(String[] args) {
        final int n = 30, size = 4 * n;
        int[] x = new int[size];
        int[] y = new int[size];
        for (int i = 0; i < n; ++i) {
            x[i] = i;
            x[n + i] = n;
            y[n + i] = i;
            x[2 * n + i] = n - i;
            y[2 * n + i] = n;
            y[3 * n + i] = n - i;
        }

        long[][] dp = new long[size][size];
        for (int i = 0; i + 1 < size; ++i) dp[i][i + 1] = 1;
        for (int gap = 2; gap < size; ++gap) {
            for (int i = 0; i + gap < size; ++i) {
                int j = i + gap;
                for (int k = i + 1; k < j; ++k) {
                    // Exclude degenerate triangles on one side of the square.
                    if ((x[k] - x[i]) * (y[j] - y[i]) != (y[k] - y[i]) * (x[j] - x[i])) {
                        dp[i][j] += dp[i][k] * dp[k][j];
                    }
                }
                dp[i][j] %= 100000000;
            }
        }
        System.out.println(dp[0][size - 1]);
    }
}
