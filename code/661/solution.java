class Solver {
    static double expected(double a, double b, double p) {
        double x = (1-p)*a, y = (1-p)*b;
        double d = Math.sqrt(p*p+2*p*(x+y)+(x-y)*(x-y));
        return 2*a/(d*(p+(y-x)+d));
    }

    static double solve(int n) {
        double total = 0;
        for (int k = 3; k <= n; ++k) {
            double a = 1/Math.sqrt(k+3);
            total += expected(a, a+1.0/(k*k), 1.0/(k*k*k));
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.4f%n", solve(50));
    }
}
