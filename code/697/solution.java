class Solver {
    static double probability(int n, double x) {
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
        return left/(left+right);
    }

    static double solve(int n) {
        double lo = n, hi = n+2*Math.sqrt(n);
        for (int i = 0; i < 50; ++i) {
            double mid = (lo+hi)/2;
            if (probability(n, mid) > 0.25) lo = mid;
            else hi = mid;
        }
        return (lo+hi)/(2*Math.log(10.0));
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.2f%n", solve(10000000));
    }
}
