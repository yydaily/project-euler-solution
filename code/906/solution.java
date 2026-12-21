class Solver {
    static double solve(int n) {
        double total = 0;
        for (int a = 0; a < n; ++a) {
            double disjoint = 1, row = 0;
            for (int b = 0; b < n-a; ++b) {
                row += disjoint / (a+b+1);
                if (disjoint < 1e-22 || b+1 == n-a) break;
                disjoint *= (double)(n-1-a-b) / (n-1-b);
            }
            total += row;
        }
        return total / n;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.10f%n", solve(20000));
    }
}
