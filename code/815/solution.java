class Solver {
    static double solve(int n) {
        int width = n+1, plane = width*width;
        double[] dp = new double[plane*width];
        double mean = 0;
        for (int target = 1; target <= n; ++target) {
            // a unseen values, b singles, c pairs, d triples.
            for (int a = 0; a <= n; ++a) {
                for (int b = 0; b <= n-a; ++b) {
                    for (int c = 0; c <= n-a-b; ++c) {
                        for (int d = 0; d <= n-a-b-c; ++d) {
                            int i = b*plane+c*width+d, active = b+c+d;
                            if (active >= target) dp[i] = 1;
                            else if (active+a < target) dp[i] = 0;
                            else {
                                double v = 4*a*dp[i+plane];
                                if (b > 0) v += 3*b*dp[i-plane+width];
                                if (c > 0) v += 2*c*dp[i-width+1];
                                if (d > 0) v += d*dp[i-1];
                                dp[i] = v/(4*a+3*b+2*c+d);
                            }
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
