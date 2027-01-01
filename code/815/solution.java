class Solver {
    static double solve(int n) {
        int width = n+1, plane = width*width;
        double[] dp = new double[plane*width];
        double mean = 0;
        for (int target = 1; target <= n; ++target) {
            // a unseen values, b singles, c pairs, d triples.
            for (int a = 1; a <= n; ++a) {
                // Only states with active < target <= active+a need evaluation.
                int upper = Math.min(n-a, target-1);
                for (int b = 0; b <= upper; ++b) {
                    for (int c = 0; c <= upper-b; ++c) {
                        int first = Math.max(0, target-a-b-c);
                        for (int d = first; d <= upper-b-c; ++d) {
                            int i = b*plane+c*width+d;
                            boolean hit = b+c+d+1 == target;
                            double v = 4*a*(hit ? 1.0 : dp[i+plane]);
                            if (b > 0) v += 3*b*dp[i-plane+width];
                            if (c > 0) v += 2*c*dp[i-width+1];
                            if (d > first) v += d*dp[i-1];
                            dp[i] = v/(4*a+3*b+2*c+d);
                        }
                    }
                }
            }
            mean += dp[0];
        }
        return mean;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.8f%n", solve(60));
    }
}
