class Solver {
    static double[] weights(int n, double x) {
        // Poisson weights relative to the term at n-1.
        double left = 1, right = 0, weight = 1;
        for (int k = n-1; k > 0 && weight >= 1e-18; --k) {
            weight *= k/x;
            left += weight;
        }
        weight = 1;
        for (int k = n; weight >= 1e-18; ++k) {
            weight *= x/k;
            right += weight;
        }
        return new double[]{left, right};
    }

    static double probability(int n, double x) {
        double[] w = weights(n, x);
        return w[0]/(w[0]+w[1]);
    }

    static double solve(int n) {
        double x = n;
        for (int i = 0; i < 12; ++i) {
            double[] w = weights(n, x);
            // The derivative is -1/(left+right).
            double step = (3*w[0]-w[1])/4;
            x += step;
            if (Math.abs(step) < 1e-9) break;
        }
        return x/Math.log(10.0);
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.2f%n", solve(10000000));
    }
}
