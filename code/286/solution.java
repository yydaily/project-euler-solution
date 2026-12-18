class Solver {
    static double probability(double q) {
        double[] dp = new double[21];
        dp[0] = 1;
        for (int x = 1; x <= 50; ++x) {
            double miss = (double) x / q;
            for (int hits = Math.min(x, 20); hits > 0; --hits)
                dp[hits] = dp[hits] * miss + dp[hits - 1] * (1 - miss);
            dp[0] *= miss;
        }
        return dp[20];
    }

    static double solve() {
        double low = 50, high = 100;
        for (int i = 0; i < 55; ++i) {
            double mid = (low + high) / 2;
            if (probability(mid) > 0.02)
                low = mid;
            else
                high = mid;
        }
        return (low + high) / 2;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.10f%n", solve());
    }
}
