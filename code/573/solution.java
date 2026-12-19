class Solver {
    static double solve(int n) {
        double term = 1, total = 1;
        for (int j = 1; j < n; ++j) {
            term *= (n-j)/(double)n;
            total += term;
            if (n*term < 1e-12) break;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.4f%n", solve(1000000));
    }
}
