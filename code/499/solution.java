class Solver {
    static double balance(double t) {
        // Scaled difference, with expm1 preserving small terms.
        double value = -Math.expm1(-15*t)/t;
        double u = t;
        for (int i = 0; i < 100; i++) {
            value += Math.expm1(-u)/(2*u);
            u *= 2;
        }
        return value;
    }

    static double solve() {
        double lo = 1e-9, hi = 4e-9;
        for (int i = 0; i < 40; i++) {
            double mid = (lo+hi)/2;
            if (balance(mid) < 0) lo = mid;
            else hi = mid;
        }
        // Widen the bracket and check the signs away from rounding noise.
        lo -= 1e-18;
        hi += 1e-18;
        if (!(balance(lo) < -1e-11 && balance(hi) > 1e-11))
            throw new ArithmeticException("uncertain root bracket");
        double lower = -Math.expm1(-lo*(1e9-14));
        double upper = -Math.expm1(-hi*(1e9-1));
        if (Math.round(lower*1e7) != Math.round(upper*1e7))
            throw new ArithmeticException("ruin bounds too wide");
        return lower;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.7f%n", solve());
    }
}
