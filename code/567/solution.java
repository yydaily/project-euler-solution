class Solver {
    static double harmonic(int n) {
        if (n < 100) {
            double h = 0;
            for (int i = 1; i <= n; ++i) h += 1.0/i;
            return h;
        }
        double x = 1.0/n;
        return Math.log(n) + 0.57721566490153286 + x/2 - x*x/12 + x*x*x*x/120;
    }

    static double solve(int m) {
        double end = 0, correction = 0;
        for (int i = Math.max(1, m-63); i <= m; ++i)
            end = end/2 + (2 - Math.scalb(1.0, -i))/i;
        for (int i = 1; i <= 64 && i <= m; ++i)
            correction += Math.scalb(1.0, -i)/i;
        return 4*harmonic(m) - 2*correction - end;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.8f%n", solve(123456789));
    }
}
