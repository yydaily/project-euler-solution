class Solver {
    static double solve(int n) {
        double diagonal = 1, total = 1;
        for (int s = 1; s < n; ++s) {
            diagonal = (2.0*(n-s)*diagonal + 2.0*n)/(2.0*n-s);
            total += diagonal/(s+1);
        }
        return total / n;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.10f%n", solve(20000));
    }
}
