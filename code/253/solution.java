class Solver {
    public static void main(String[] args) {
        // Each run is an ordered block of already placed pieces.
        double[][] dp = new double[41][41];
        dp[0][0] = 1;
        for (int i = 0; i < 40; ++i) {
            double[][] next = new double[41][41];
            for (int r = 0; r <= i; ++r) {
                for (int m = r; m <= i; ++m) {
                    double w = dp[r][m];
                    next[r + 1][Math.max(m, r + 1)] += (r + 1) * w;
                    next[r][m] += 2 * r * w;
                    if (r > 1) next[r - 1][m] += (r - 1) * w;
                }
            }
            dp = next;
        }
        double sum = 0, count = 0;
        for (int m = 1; m <= 40; ++m) {
            sum += m * dp[1][m];
            count += dp[1][m];
        }
        System.out.printf(java.util.Locale.ROOT, "%.6f%n", sum / count);
    }
}
